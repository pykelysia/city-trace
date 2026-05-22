package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/postgres"
	"city-trace/pkg/response"
)

// storyService 实现 StoryService 接口
type storyService struct {
	logger          *monitoring.Logger
	storyRepo       *postgres.StoryRepository
	storyMomentRepo *postgres.StoryMomentRepository
	journeyRepo     *postgres.JourneyRepository
	momentRepo      *postgres.MomentRepository
}

// NewStoryService 创建游记服务实例
func NewStoryService(
	logger *monitoring.Logger,
	storyRepo *postgres.StoryRepository,
	storyMomentRepo *postgres.StoryMomentRepository,
	journeyRepo *postgres.JourneyRepository,
	momentRepo *postgres.MomentRepository,
) StoryService {
	return &storyService{
		storyRepo:       storyRepo,
		storyMomentRepo: storyMomentRepo,
		journeyRepo:     journeyRepo,
		momentRepo:      momentRepo,
	}
}

// GetUserStories 获取当前用户的游记列表
func (s *storyService) GetUserStories(ctx context.Context, userID string, page, size int) (*models.StoryListResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}

	stories, total, err := s.storyRepo.GetStoriesByUserID(ctx, userID, page, size)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	hasMore := (page * size) < total

	return &models.StoryListResponse{
		Stories: fromPtrSlice(stories),
		Total:   total,
		Page:    page,
		Size:    size,
		HasMore: hasMore,
	}, nil
}

// GetStoryDetail 获取游记详情（含关联瞬间）
func (s *storyService) GetStoryDetail(ctx context.Context, userID, storyID string) (*models.StoryDetail, error) {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	// 权限校验：根据行程归属判断
	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 获取关联瞬间
	moments, err := s.storyMomentRepo.GetStoryMoments(ctx, storyID)
	if err != nil {
		// moments 是可选数据，查询失败不阻断主流程
		moments = nil
	}

	detailMoments := make([]models.Moment, 0, len(moments))
	for _, m := range moments {
		if m != nil {
			detailMoments = append(detailMoments, *m)
		}
	}

	return &models.StoryDetail{
		GeneratedStory: *story,
		Moments:        detailMoments,
	}, nil
}

// PublishStory 发布游记
func (s *storyService) PublishStory(ctx context.Context, userID, storyID string) (*models.GeneratedStory, error) {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	// 权限校验
	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.storyRepo.PublishStory(ctx, storyID); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	story.IsPublished = true
	return story, nil
}

// DeleteStory 删除游记
func (s *storyService) DeleteStory(ctx context.Context, userID, storyID string) error {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	// 权限校验
	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 先删除关联的 story_moments
	_ = s.storyMomentRepo.DeleteStoryMoments(ctx, storyID)

	// 再删除游记本身
	if err := s.storyRepo.DeleteStory(ctx, storyID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return nil
}

// GetStoryStatistics 获取游记统计信息
func (s *storyService) GetStoryStatistics(ctx context.Context, userID string) (*models.StoryStatistics, error) {
	stats, err := s.storyRepo.GetStoryStatistics(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	totalStories, _ := stats["total_stories"]
	totalJourneys, _ := stats["total_journeys"]
	avgLength, _ := stats["avg_length"]

	return &models.StoryStatistics{
		TotalStories:  totalStories,
		TotalJourneys: totalJourneys,
		AvgLength:     avgLength,
	}, nil
}

// GetStoryByJourney 获取行程的游记列表
func (s *storyService) GetStoryByJourney(ctx context.Context, userID, journeyID string) ([]*models.GeneratedStory, error) {
	// 权限校验：验证行程属于当前用户
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	stories, err := s.storyRepo.GetStoriesByJourneyID(ctx, journeyID, 100, 0)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return stories, nil
}

// fromPtrSlice 将 []*GeneratedStory 转换为 []GeneratedStory
func fromPtrSlice(ptrs []*models.GeneratedStory) []models.GeneratedStory {
	result := make([]models.GeneratedStory, 0, len(ptrs))
	for _, p := range ptrs {
		if p != nil {
			result = append(result, *p)
		}
	}
	return result
}

// ---------------------------------------------------------------------------
// CreateStory / UpdateStory
// ---------------------------------------------------------------------------

// CreateStory 创建游记
func (s *storyService) CreateStory(ctx context.Context, userID, journeyID, title, body, style, language string) (*models.GeneratedStory, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	now := time.Now()
	id := fmt.Sprintf("s_%d_%d", now.UnixMilli(), rand.Intn(1000))
	if style == "" {
		style = "narrative"
	}
	if language == "" {
		language = "zh-CN"
	}

	story := &models.GeneratedStory{
		ID:         id,
		JourneyID:  journeyID,
		Title:      title,
		Body:       body,
		Style:      style,
		Language:   language,
		WordCount:  len(body),
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	if err := s.storyRepo.CreateStory(ctx, story); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return story, nil
}

// UpdateStory 更新游记
func (s *storyService) UpdateStory(ctx context.Context, userID, storyID string, title, body, style, language *string) (*models.GeneratedStory, error) {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if title != nil {
		story.Title = *title
	}
	if body != nil {
		story.Body = *body
		story.WordCount = len(*body)
	}
	if style != nil {
		story.Style = *style
	}
	if language != nil {
		story.Language = *language
	}

	if err := s.storyRepo.UpdateStory(ctx, story); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return story, nil
}

// ---------------------------------------------------------------------------
// LinkMoment / UnlinkMoment / GetStoryMoments / UpdateMomentOrder
// ---------------------------------------------------------------------------

// LinkMoment 关联瞬间到游记
func (s *storyService) LinkMoment(ctx context.Context, userID, storyID, momentID string, position int, usageType models.MomentUsageType) error {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 验证瞬间存在
	if _, err := s.momentRepo.GetByID(ctx, momentID); err != nil {
		return &ServiceError{Code: response.ErrMomentNotFound, Message: "Moment not found."}
	}

	if usageType == "" {
		usageType = models.MomentUsageContent
	}

	sm := &models.StoryMoment{
		StoryID:   storyID,
		MomentID:  momentID,
		Position:  position,
		UsageType: usageType,
	}
	if err := s.storyMomentRepo.Create(ctx, sm); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return nil
}

// UnlinkMoment 取消关联瞬间
func (s *storyService) UnlinkMoment(ctx context.Context, userID, storyID, momentID string) error {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.storyMomentRepo.Delete(ctx, storyID, momentID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return nil
}

// GetStoryMoments 获取游记关联的所有瞬间关联记录
func (s *storyService) GetStoryMoments(ctx context.Context, userID, storyID string) ([]models.StoryMoment, error) {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	moments, err := s.storyMomentRepo.GetByStoryID(ctx, storyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return moments, nil
}

// UpdateMomentOrder 批量更新瞬间排序
func (s *storyService) UpdateMomentOrder(ctx context.Context, userID, storyID string, momentOrders map[string]int) error {
	story, err := s.storyRepo.GetStoryByID(ctx, storyID)
	if err != nil {
		return &ServiceError{Code: response.ErrStoryNotFound, Message: "Story not found."}
	}

	journey, err := s.journeyRepo.GetByID(ctx, story.JourneyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	for momentID, position := range momentOrders {
		if err := s.storyMomentRepo.UpdatePosition(ctx, storyID, momentID, position); err != nil {
			return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
		}
	}
	return nil
}
