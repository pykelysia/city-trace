package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"city-trace/pkg/config"
)

// MinIOClient MinIO/S3兼容存储客户端
type MinIOClient struct {
	client *minio.Client
	cfg    *config.StorageConfig
}

// NewMinIOClient 创建MinIO/S3存储客户端
func NewMinIOClient(cfg *config.StorageConfig) (*MinIOClient, error) {
	if cfg.AccessKey == "" || cfg.SecretKey == "" {
		return nil, fmt.Errorf("MinIO/S3 access_key and secret_key are required")
	}

	if cfg.Endpoint == "" {
		return nil, fmt.Errorf("MinIO/S3 endpoint is required")
	}

	if cfg.Bucket == "" {
		return nil, fmt.Errorf("MinIO/S3 bucket is required")
	}

	var creds *credentials.Credentials
	if cfg.AccessKey == "minioadmin" && cfg.SecretKey == "minioadmin" {
		creds = credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")
	} else {
		creds = credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")
	}

	endpoint := cfg.Endpoint
	useSSL := cfg.UseSSL

	if strings.HasPrefix(endpoint, "http://") {
		endpoint = strings.TrimPrefix(endpoint, "http://")
		useSSL = false
	} else if strings.HasPrefix(endpoint, "https://") {
		endpoint = strings.TrimPrefix(endpoint, "https://")
		useSSL = true
	}

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  creds,
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	exists, err := client.BucketExists(context.Background(), cfg.Bucket)
	if err != nil {
		return nil, fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = client.MakeBucket(context.Background(), cfg.Bucket, minio.MakeBucketOptions{})
		if err != nil {
			return nil, fmt.Errorf("failed to create bucket: %w", err)
		}
	}

	return &MinIOClient{
		client: client,
		cfg:    cfg,
	}, nil
}

// Upload 上传文件到MinIO/S3
func (c *MinIOClient) Upload(ctx context.Context, key string, file *multipart.FileHeader) error {
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	fileSize := file.Size
	contentType := getContentType(file.Filename)

	uploadOpts := minio.PutObjectOptions{
		ContentType: contentType,
	}

	_, err = c.client.PutObject(ctx, c.cfg.Bucket, key, src, fileSize, uploadOpts)
	if err != nil {
		return fmt.Errorf("failed to upload file to MinIO: %w", err)
	}

	return nil
}

// UploadBytes 上传字节数据到MinIO/S3
func (c *MinIOClient) UploadBytes(ctx context.Context, key string, data []byte, contentType string) error {
	uploadOpts := minio.PutObjectOptions{
		ContentType: contentType,
	}

	_, err := c.client.PutObject(ctx, c.cfg.Bucket, key, bytes.NewReader(data), int64(len(data)), uploadOpts)
	if err != nil {
		return fmt.Errorf("failed to upload bytes to MinIO: %w", err)
	}

	return nil
}

// UploadFromReader 从读取器上传文件到MinIO/S3
func (c *MinIOClient) UploadFromReader(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	uploadOpts := minio.PutObjectOptions{
		ContentType: contentType,
	}

	_, err := c.client.PutObject(ctx, c.cfg.Bucket, key, reader, size, uploadOpts)
	if err != nil {
		return fmt.Errorf("failed to upload from reader to MinIO: %w", err)
	}

	return nil
}

// Download 从MinIO/S3下载文件
func (c *MinIOClient) Download(ctx context.Context, key string) (io.ReadCloser, error) {
	obj, err := c.client.GetObject(ctx, c.cfg.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to download file from MinIO: %w", err)
	}

	return obj, nil
}

// Delete 从MinIO/S3删除文件
func (c *MinIOClient) Delete(ctx context.Context, key string) error {
	err := c.client.RemoveObject(ctx, c.cfg.Bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete file from MinIO: %w", err)
	}

	return nil
}

// GetSignedURL 获取MinIO/S3文件的签名URL
func (c *MinIOClient) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	reqParams := make(url.Values)
	presignedURL, err := c.client.PresignedGetObject(ctx, c.cfg.Bucket, key, expires, reqParams)
	if err != nil {
		return "", fmt.Errorf("failed to generate signed URL: %w", err)
	}

	return presignedURL.String(), nil
}

// Exists 检查MinIO/S3文件是否存在
func (c *MinIOClient) Exists(ctx context.Context, key string) (bool, error) {
	_, err := c.client.StatObject(ctx, c.cfg.Bucket, key, minio.StatObjectOptions{})
	if err != nil {
		minioErr := minio.ToErrorResponse(err)
		if minioErr.Code == "NoSuchKey" {
			return false, nil
		}
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}

	return true, nil
}

// GetFileInfo 获取文件信息
func (c *MinIOClient) GetFileInfo(ctx context.Context, key string) (*FileInfo, error) {
	objInfo, err := c.client.StatObject(ctx, c.cfg.Bucket, key, minio.StatObjectOptions{})
	if err != nil {
		return nil, fmt.Errorf("failed to get file info: %w", err)
	}

	return &FileInfo{
		Key:          key,
		Size:         objInfo.Size,
		LastModified: objInfo.LastModified,
		ContentType:  objInfo.ContentType,
		ETag:         objInfo.ETag,
	}, nil
}

// ListFiles 列出指定前缀的文件
func (c *MinIOClient) ListFiles(ctx context.Context, prefix string, maxKeys int) ([]*FileInfo, error) {
	if maxKeys <= 0 || maxKeys > 1000 {
		maxKeys = 100
	}

	opts := minio.ListObjectsOptions{
		Prefix:    prefix,
		Recursive: false,
		MaxKeys:   maxKeys,
	}

	var allFiles []*FileInfo

	for object := range c.client.ListObjects(ctx, c.cfg.Bucket, opts) {
		if object.Err != nil {
			return nil, fmt.Errorf("failed to list files: %w", object.Err)
		}

		fileInfo := &FileInfo{
			Key:          object.Key,
			Size:         object.Size,
			LastModified: object.LastModified,
			ContentType:  "",
			ETag:         object.ETag,
		}
		allFiles = append(allFiles, fileInfo)
	}

	return allFiles, nil
}

// Copy 复制文件
func (c *MinIOClient) Copy(ctx context.Context, srcKey, destKey string) error {
	srcOpts := minio.CopySrcOptions{
		Bucket: c.cfg.Bucket,
		Object: srcKey,
	}

	dstOpts := minio.CopyDestOptions{
		Bucket: c.cfg.Bucket,
		Object: destKey,
	}

	_, err := c.client.CopyObject(ctx, dstOpts, srcOpts)
	if err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

// Move 移动文件（复制后删除）
func (c *MinIOClient) Move(ctx context.Context, srcKey, destKey string) error {
	err := c.Copy(ctx, srcKey, destKey)
	if err != nil {
		return fmt.Errorf("failed to copy file during move: %w", err)
	}

	err = c.Delete(ctx, srcKey)
	if err != nil {
		return fmt.Errorf("failed to delete source file during move: %w", err)
	}

	return nil
}

// GetBucketName 获取bucket名称
func (c *MinIOClient) GetBucketName() string {
	return c.cfg.Bucket
}

// GetEndpoint 获取endpoint
func (c *MinIOClient) GetEndpoint() string {
	return c.cfg.Endpoint
}

// GetDomain 获取域名
func (c *MinIOClient) GetDomain() string {
	if c.cfg.Domain != "" {
		return c.cfg.Domain
	}
	return fmt.Sprintf("https://%s.%s", c.cfg.Bucket, c.cfg.Endpoint)
}
