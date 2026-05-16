package service

import (
	"context"

	"city-trace/internal/domain/models"
)

// FolderService 文件夹管理模块服务接口
type FolderService interface {
	Create(ctx context.Context, userID string, req *CreateFolderRequest) (*models.FolderInfo, error)
	GetList(ctx context.Context, userID string) (*models.FolderListResponse, error)
	GetDetail(ctx context.Context, userID, folderID string, page, size int) (*models.FolderDetail, error)
	Update(ctx context.Context, userID, folderID string, req *UpdateFolderRequest) (*models.FolderInfo, error)
	Delete(ctx context.Context, userID, folderID string) error
	MoveJourneyIn(ctx context.Context, userID, folderID, journeyID string) error
	MoveJourneyOut(ctx context.Context, userID, folderID, journeyID string) error
}

// CreateFolderRequest 创建文件夹请求体
type CreateFolderRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

// UpdateFolderRequest 更新文件夹请求体
type UpdateFolderRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}
