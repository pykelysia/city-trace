package service

import (
	"context"
	"mime/multipart"

	"city-trace/internal/domain/models"
)

// StorageService 文件存储模块服务接口
type StorageService interface {
	Upload(ctx context.Context, userID string, fileHeader *multipart.FileHeader, fileType string) (*models.FileRecord, error)
	Delete(ctx context.Context, userID, fileID string) error
	GetInfo(ctx context.Context, userID, fileID string) (*models.FileRecord, error)
	GetURL(ctx context.Context, userID, fileID string) (string, error)
	ListFiles(ctx context.Context, userID, fileType string, page, size int) (*FileListResponse, error)
}

// FileListResponse 文件列表响应
type FileListResponse struct {
	Total int64                `json:"total"`
	Page  int                  `json:"page"`
	Size  int                  `json:"size"`
	List  []*models.FileRecord `json:"list"`
}
