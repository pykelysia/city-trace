package storage

import (
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"city-trace/pkg/config"
)

// LocalClient 本地文件系统存储实现，开发环境使用
type LocalClient struct {
	basePath string
	cfg      *config.StorageConfig
}

// NewLocalClient 创建本地存储，自动创建 uploads/{bucket} 目录
func NewLocalClient(cfg *config.StorageConfig) (*LocalClient, error) {
	basePath := filepath.Join("uploads", cfg.Bucket)
	if err := os.MkdirAll(basePath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}
	return &LocalClient{basePath: basePath, cfg: cfg}, nil
}

// Upload 将 multipart 文件写入本地磁盘
func (c *LocalClient) Upload(ctx context.Context, key string, file *multipart.FileHeader) error {
	filePath := filepath.Join(c.basePath, key)
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}
	src, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer src.Close()

	dst, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}
	return nil
}

// Delete 删除本地文件（不存在时不报错）
func (c *LocalClient) Delete(ctx context.Context, key string) error {
	filePath := filepath.Join(c.basePath, key)
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete file: %w", err)
	}
	return nil
}

// GetSignedURL 返回本地文件的相对 URL（本地存储无需签名）
func (c *LocalClient) GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error) {
	return fmt.Sprintf("/files/%s", key), nil
}

// Exists 检查本地文件是否存在
func (c *LocalClient) Exists(ctx context.Context, key string) (bool, error) {
	filePath := filepath.Join(c.basePath, key)
	_, err := os.Stat(filePath)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("failed to check file existence: %w", err)
	}
	return true, nil
}
