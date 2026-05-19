package service

import (
	"context"

	"city-trace/internal/domain/models"
)

// StoryService 游记模块服务接口
type StoryService interface {
	GetUserStories(ctx context.Context, userID string, page, size int) (*models.StoryListResponse, error)
	GetStoryDetail(ctx context.Context, userID, storyID string) (*models.StoryDetail, error)
	PublishStory(ctx context.Context, userID, storyID string) (*models.GeneratedStory, error)
	DeleteStory(ctx context.Context, userID, storyID string) error
	GetStoryStatistics(ctx context.Context, userID string) (*models.StoryStatistics, error)
	GetStoryByJourney(ctx context.Context, userID, journeyID string) ([]*models.GeneratedStory, error)

	// CreateStory 创建游记（游记生成）
	CreateStory(ctx context.Context, userID, journeyID, title, body, style, language string) (*models.GeneratedStory, error)
	// UpdateStory 更新游记内容
	UpdateStory(ctx context.Context, userID, storyID string, title, body, style, language *string) (*models.GeneratedStory, error)
	// LinkMoment 关联瞬间到游记
	LinkMoment(ctx context.Context, userID, storyID, momentID string, position int, usageType models.MomentUsageType) error
	// UnlinkMoment 取消关联瞬间
	UnlinkMoment(ctx context.Context, userID, storyID, momentID string) error
	// GetStoryMoments 获取游记关联的所有瞬间关联记录
	GetStoryMoments(ctx context.Context, userID, storyID string) ([]models.StoryMoment, error)
	// UpdateMomentOrder 批量更新瞬间排序
	UpdateMomentOrder(ctx context.Context, userID, storyID string, momentOrders map[string]int) error
}
