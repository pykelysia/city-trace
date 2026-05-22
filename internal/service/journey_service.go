package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/postgres"
	"city-trace/pkg/response"
)

// journeyService 实现 JourneyService 接口
type journeyService struct {
	logger         *monitoring.Logger
	journeyRepo    *postgres.JourneyRepository
	folderRepo     *postgres.FolderRepository
	trajectoryRepo *postgres.TrajectoryRepository
}

// NewJourneyService 创建行程服务实例
func NewJourneyService(logger *monitoring.Logger, journeyRepo *postgres.JourneyRepository, folderRepo *postgres.FolderRepository, trajectoryRepo *postgres.TrajectoryRepository) JourneyService {
	return &journeyService{journeyRepo: journeyRepo, folderRepo: folderRepo, trajectoryRepo: trajectoryRepo}
}

// Create 创建新行程
func (s *journeyService) Create(ctx context.Context, userID string, req *CreateJourneyRequest) (*models.JourneyInfo, error) {
	// 检查是否已有进行中的行程
	ongoing, err := s.journeyRepo.HasOngoingJourney(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	if ongoing {
		return nil, &ServiceError{Code: response.ErrJourneyOngoing, Message: "You already have an ongoing journey."}
	}

	title := defaultValue(req.Title, "未命名行程")
	cover := defaultCover(req.Cover)
	now := time.Now()
	id := fmt.Sprintf("j_%d_%d", now.UnixMilli(), rand.Intn(1000))

	journey := &models.Journey{
		ID:          id,
		UserID:      userID,
		Title:       title,
		Description: req.Description,
		CoverURL:    cover,
		Status:      models.JourneyStatusOngoing,
		StartTime:   &now,
	}

	if err := s.journeyRepo.Create(ctx, journey); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	// 新行程自动归属到用户的默认文件夹
	_ = s.assignDefaultFolder(ctx, userID, journey.ID)

	info := journey.ToInfo()
	return &info, nil
}

// assignDefaultFolder 将行程归入用户的默认文件夹，失败时不阻断主流程
func (s *journeyService) assignDefaultFolder(ctx context.Context, userID, journeyID string) error {
	folder, err := s.folderRepo.GetByUserAndName(ctx, userID, models.DefaultFolderName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// 用户没有默认文件夹（首次迁移或异常），自动创建一个
			now := time.Now()
			folder = &models.Folder{
				ID:     fmt.Sprintf("f_%d_%d", now.UnixMilli(), rand.Intn(1000)),
				UserID: userID,
				Name:   models.DefaultFolderName,
			}
			if createErr := s.folderRepo.Create(ctx, folder); createErr != nil {
				return createErr
			}
		} else {
			return err
		}
	}
	return s.folderRepo.MoveJourneyIn(ctx, folder.ID, journeyID)
}

// GetByID 获取行程详情
func (s *journeyService) GetByID(ctx context.Context, userID, journeyID string) (*models.JourneyDetail, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}

	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	momentIDs, err := s.journeyRepo.GetMomentIDsByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	detail := &models.JourneyDetail{
		JourneyInfo: journey.ToInfo(),
		Moments:     momentIDs,
	}
	return detail, nil
}

// GetActive 获取用户当前进行中的行程
func (s *journeyService) GetActive(ctx context.Context, userID string) (*models.JourneyDetail, error) {
	journey, err := s.journeyRepo.GetActiveByUserID(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "No active journey found."}
	}

	momentIDs, err := s.journeyRepo.GetMomentIDsByJourneyID(ctx, journey.ID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	trajectories, err := s.trajectoryRepo.GetListByJourneyID(ctx, journey.ID, 1, 50)
	if err != nil {
		trajectories = nil
	}

	trajIDs := make([]string, 0, len(trajectories))
	for _, t := range trajectories {
		trajIDs = append(trajIDs, t.ID)
	}

	detail := &models.JourneyDetail{
		JourneyInfo:  journey.ToInfo(),
		Moments:      momentIDs,
		Trajectories: trajIDs,
	}
	return detail, nil
}

// GetDetail 获取行程完整详情（含瞬间和轨迹）
func (s *journeyService) GetDetail(ctx context.Context, userID, journeyID string) (*models.JourneyDetail, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}

	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	momentIDs, err := s.journeyRepo.GetMomentIDsByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	trajectories, err := s.trajectoryRepo.GetListByJourneyID(ctx, journeyID, 1, 50)
	if err != nil {
		trajectories = nil
	}

	trajIDs := make([]string, 0, len(trajectories))
	for _, t := range trajectories {
		trajIDs = append(trajIDs, t.ID)
	}

	detail := &models.JourneyDetail{
		JourneyInfo:  journey.ToInfo(),
		Moments:      momentIDs,
		Trajectories: trajIDs,
	}
	return detail, nil
}
func (s *journeyService) GetList(ctx context.Context, userID string, req *JourneyListRequest) (*models.JourneyListResponse, error) {
	page, size := validatePageParams(req.Page, req.Size)

	total, err := s.journeyRepo.CountList(ctx, userID, req.FolderID, req.Keyword)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	journeys, err := s.journeyRepo.GetList(ctx, userID, page, size, req.FolderID, req.Keyword, req.TimeAscend)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	list := make([]models.JourneyInfo, len(journeys))
	for i, j := range journeys {
		list[i] = j.ToInfo()
	}

	return &models.JourneyListResponse{
		Total: total,
		Page:  page,
		Size:  size,
		List:  list,
	}, nil
}

// Update 更新行程（仅允许修改 title 和 description）
func (s *journeyService) Update(ctx context.Context, userID, journeyID string, req *UpdateJourneyRequest) (*models.JourneyInfo, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}

	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if req.Title != nil {
		journey.Title = *req.Title
	}
	if req.Description != nil {
		journey.Description = req.Description
	}

	if err := s.journeyRepo.Update(ctx, journey); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	info := journey.ToInfo()
	return &info, nil
}

// End 结束行程
func (s *journeyService) End(ctx context.Context, userID, journeyID, description string) (*models.EndJourneyResponse, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}

	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if journey.Status == models.JourneyStatusEnded {
		return nil, &ServiceError{Code: response.ErrJourneyEnded, Message: "Journey has already ended."}
	}

	now := time.Now()
	if err := s.journeyRepo.End(ctx, journeyID, now); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	// 如果提供了结束描述，更新 description
	if description != "" {
		journey.Description = &description
		if err := s.journeyRepo.Update(ctx, journey); err != nil {
			return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
		}
	}

	return &models.EndJourneyResponse{
		JourneyID: journeyID,
		Status:    models.JourneyStatusEnded,
		StartTime: journey.StartTime,
		EndTime:   now,
	}, nil
}

// Delete 删除行程
func (s *journeyService) Delete(ctx context.Context, userID, journeyID string) error {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}

	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.journeyRepo.Delete(ctx, journeyID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return nil
}

// defaultCoverURL 默认封面图片地址
var defaultCoverURL = "https://citytrace.oss-cn-beijing.aliyuncs.com/defaults/cover/default.png"

// defaultValue 返回字符串指针的值，若为 nil 则返回默认值
func defaultValue(s *string, def string) string {
	if s == nil {
		return def
	}
	return *s
}

// defaultCover 返回封面 URL，若未提供则使用默认封面
func defaultCover(cover *string) *string {
	if cover == nil || *cover == "" {
		return &defaultCoverURL
	}
	return cover
}

// validatePageParams 校验并规范化分页参数
func validatePageParams(page, size int) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
