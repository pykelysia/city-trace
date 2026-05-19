package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"city-trace/pkg/config"
)

// OSSClient 阿里云OSS存储客户端
type OSSClient struct {
	client *oss.Client
	bucket *oss.Bucket
	cfg    *config.StorageConfig
}

// FileInfo 文件信息
type FileInfo struct {
	Key          string
	Size         int64
	LastModified time.Time
	ContentType  string
	ETag         string
}

// NewOSSClient 创建OSS存储客户端
func NewOSSClient(cfg *config.StorageConfig) (*OSSClient, error) {
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("OSS access_key and secret_key are required")
	}

	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("OSS endpoint is required")
	}

	if cfg.Bucket == "" {
		return nil, fmt.Errorf("OSS bucket is required")
	}

	// 创建OSS客户端
	client, err := oss.New(cfg.Endpoint, cfg.AccessKey, cfg.SecretKey)
	if err != nil {
		return nil, fmt.Errorf("failed to create OSS client: %w", err)
	}

	// 获取bucket
	bucket, err := client.Bucket(cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to get OSS bucket: %w", err)
	}

	return &OSSClient{
		client: client,
		bucket: bucket,
		cfg:    cfg,
	}, nil
}

// Upload 上传文件到OSS
func (c *OSSClient) Upload(ctx context.Context, key string, file *multipart.FileHeader) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	options := []oss.Option{
		oss.ContentType(getContentType(file.Filename)),
		oss.ContentDisposition(fmt.Sprintf("attachment; filename=\"%s\"", file.Filename)),
	}

	err = c.bucket.PutObject(key, src, options...)
	if err != nil {
		return fmt.Errorf("failed to upload file to OSS: %w", err)
	}

	// 上传成功后，设置对象ACL为公开读取
	err = c.bucket.SetObjectACL(key, oss.ACLPublicRead)
	if err != nil {
		fmt.Printf("Warning: [OSS] Failed to set ACL for %s: %v\n", key, err)
	}

	return nil
}

// UploadBytes 上传字节数据到OSS
func (c *OSSClient) UploadBytes(ctx context.Context, key string, data []byte, contentType string) error {
	options := []oss.Option{
		oss.ContentType(contentType),
	}

	err := c.bucket.PutObject(key, bytes.NewReader(data), options...)
	if err != nil {
		return fmt.Errorf("failed to upload bytes to OSS: %w", err)
	}

	err = c.bucket.SetObjectACL(key, oss.ACLPublicRead)
	if err != nil {
		fmt.Printf("Warning: [OSS] Failed to set ACL for %s: %v\n", key, err)
	}

	return nil
}

// UploadFromReader 从读取器上传文件到OSS
func (c *OSSClient) UploadFromReader(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	options := []oss.Option{
		oss.ContentType(contentType),
	}

	err := c.bucket.PutObject(key, reader, options...)
	if err != nil {
		return fmt.Errorf("failed to upload from reader to OSS: %w", err)
	}

	return nil
}

// Download 从OSS下载文件
func (c *OSSClient) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	body, err := c.bucket.GetObject(key)
	if err != nil {
		return nil, fmt.Errorf("failed to download file from OSS: %w", err)
	}

	return body, nil
}

// Delete 从OSS删除文件
func (c *OSSClient) Delete(ctx context.Context, key string) error {
	err := c.bucket.DeleteObject(key)
	if err != nil {
		return fmt.Errorf("failed to delete file from OSS: %w", err)
	}

	return nil
}

// GetSignedURL 获取OSS文件的签名URL
func (c *OSSClient) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	signedURL, err := c.bucket.SignURL(key, oss.HTTPGet, int64(expires.Seconds()))
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return signedURL, nil
}

// Exists 检查OSS文件是否存在
func (c *OSSClient) Exists(ctx context.Context, key string) (bool, error) {
	_, err := c.bucket.GetObjectMeta(key)
	if err != nil {
		if ossErr, ok := err.(oss.ServiceError); ok && ossErr.Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}

	return true, nil
}

// GetFileInfo 获取文件信息
func (c *OSSClient) GetFileInfo(ctx context.Context, key string) (*FileInfo, error) {
	meta, err := c.bucket.GetObjectMeta(key)
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	fileInfo := &FileInfo{
		Key:          key,
		Size:         0,
		LastModified: time.Now(),
		ContentType:  "",
		ETag:         "",
	}

	if contentLength := meta.Get("Content-Length"); contentLength != "" {
		if size, err := strconv.ParseInt(contentLength, 10, 64); err == nil {
			fileInfo.Size = size
		}
	}

	if lastModified := meta.Get("Last-Modified"); lastModified != "" {
		if t, err := time.Parse(time.RFC1123, lastModified); err == nil {
			fileInfo.LastModified = t
		}
	}

	if contentType := meta.Get("Content-Type"); contentType != "" {
		fileInfo.ContentType = contentType
	}

	if etag := meta.Get("ETag"); etag != "" {
		fileInfo.ETag = etag
	}

	return fileInfo, nil
}

// ListFiles 列出指定前缀的文件
func (c *OSSClient) ListFiles(ctx context.Context, prefix string, maxKeys int) ([]*FileInfo, error) {
	if maxKeys <= 0 || maxKeys > 1000 {
		maxKeys = 100
	}

	marker := ""
	var allFiles []*FileInfo

	for {
		lsRes, err := c.bucket.ListObjects(oss.Prefix(prefix), oss.Marker(marker), oss.MaxKeys(maxKeys))
		if err != nil {
			return nil, fmt.Errorf("failed to list files: %w", err)
		}

		for _, object := range lsRes.Objects {
			fileInfo := &FileInfo{
				Key:          object.Key,
				Size:         object.Size,
				LastModified: object.LastModified,
				ContentType:  "",
				ETag:         object.ETag,
			}
			allFiles = append(allFiles, fileInfo)
		}

		if lsRes.IsTruncated {
			marker = lsRes.NextMarker
		} else {
			break
		}

		if len(allFiles) >= 10000 {
			break
		}
	}

	return allFiles, nil
}

// Copy 复制文件
func (c *OSSClient) Copy(ctx context.Context, srcKey, destKey string) error {
	_, err := c.bucket.CopyObject(srcKey, destKey)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// Move 移动文件（复制后删除）
func (c *OSSClient) Move(ctx context.Context, srcKey, destKey string) error {
	_, err := c.bucket.CopyObject(srcKey, destKey)
	if err != nil {
		return fmt.Errorf("failed to copy file during move: %w", err)
	}

	err = c.bucket.DeleteObject(srcKey)
	if err != nil {
		return fmt.Errorf("failed to delete source file during move: %w", err)
	}

	return nil
}

// getContentType 根据文件扩展名获取内容类型
func getContentType(filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".gif":
		return "image/gif"
	case ".webp":
		return "image/webp"
	case ".mp4":
		return "video/mp4"
	case ".avi":
		return "video/x-msvideo"
	case ".pdf":
		return "application/pdf"
	case ".txt":
		return "text/plain"
	case ".json":
		return "application/json"
	default:
		return "application/octet-stream"
	}
}

// GetBucketName 获取bucket名称
func (c *OSSClient) GetBucketName() string {
	return c.cfg.Bucket
}

// GetEndpoint 获取endpoint
func (c *OSSClient) GetEndpoint() string {
	return c.cfg.Endpoint
}

// GetDomain 获取域名
func (c *OSSClient) GetDomain() string {
	if c.cfg.Domain != "" {
		return c.cfg.Domain
	}
	return fmt.Sprintf("https://%s.%s", c.cfg.Bucket, c.cfg.Endpoint)
}
