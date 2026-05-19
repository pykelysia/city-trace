// Package storage 文件存储抽象层
// 提供 StorageClient 接口，支持本地文件系统和云存储 (OSS/MinIO) 的灵活切换。
package storage

import (
	"context"
	"mime/multipart"
	"strings"
	"time"

	"city-trace/pkg/config"
)

// StorageClient 文件存储操作接口
type StorageClient interface {
	Upload(ctx context.Context, key string, file *multipart.FileHeader) error
	Delete(ctx context.Context, key string) error
	GetSignedURL(ctx context.Context, key string, expires time.Duration) (string, error)
	Exists(ctx context.Context, key string) (bool, error)
}

// NewStorageClient 工厂方法：根据配置中的 storage.type 创建对应存储后端
func NewStorageClient(cfg *config.StorageConfig) (StorageClient, error) {
	switch strings.ToLower(cfg.Type) {
	case "local":
		return NewLocalClient(cfg)
	case "oss":
		return NewOSSClient(cfg)
	case "minio", "s3":
		return NewMinIOClient(cfg)
	default:
		return NewLocalClient(cfg)
	}
}
