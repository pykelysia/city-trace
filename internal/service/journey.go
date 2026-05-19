package service

import (
	"context"

	"city-trace/internal/domain/models"
)

// JourneyService 行程管理模块服务接口
type JourneyService interface {
	Create(ctx context.Context, userID string, req *CreateJourneyRequest) (*models.JourneyInfo, error)
	GetByID(ctx context.Context, userID, journeyID string) (*models.JourneyDetail, error)
	GetActive(ctx context.Context, userID string) (*models.JourneyDetail, error)
	GetDetail(ctx context.Context, userID, journeyID string) (*models.JourneyDetail, error)
	GetList(ctx context.Context, userID string, req *JourneyListRequest) (*models.JourneyListResponse, error)
	Update(ctx context.Context, userID, journeyID string, req *UpdateJourneyRequest) (*models.JourneyInfo, error)
	End(ctx context.Context, userID, journeyID, description string) (*models.EndJourneyResponse, error)
	Delete(ctx context.Context, userID, journeyID string) error
}

// CreateJourneyRequest 创建行程请求体
type CreateJourneyRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Cover       *string `json:"cover"`
}

// JourneyListRequest 行程列表查询参数
type JourneyListRequest struct {
	Page       int
	Size       int
	FolderID   *string
	Keyword    *string
	TimeAscend bool
}

// UpdateJourneyRequest 更新行程请求体
type UpdateJourneyRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}
