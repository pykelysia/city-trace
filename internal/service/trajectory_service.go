package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/postgres"
	"city-trace/internal/service/journey"
	"city-trace/pkg/response"
)

// trajectoryService 实现 TrajectoryService 接口
type trajectoryService struct {
	logger         *monitoring.Logger
	trajectoryRepo *postgres.TrajectoryRepository
	journeyRepo    *postgres.JourneyRepository
}

// NewTrajectoryService 创建轨迹服务实例
func NewTrajectoryService(logger *monitoring.Logger, trajectoryRepo *postgres.TrajectoryRepository, journeyRepo *postgres.JourneyRepository) TrajectoryService {
	return &trajectoryService{
		trajectoryRepo: trajectoryRepo,
		journeyRepo:    journeyRepo,
	}
}

// Create 创建新轨迹
func (s *trajectoryService) Create(ctx context.Context, userID string, req *models.CreateTrajectoryRequest) (*models.Trajectory, error) {
	now := time.Now()
	id := fmt.Sprintf("tr_%d_%d", now.UnixMilli(), rand.Intn(1000))

	var deviceInfo *json.RawMessage
	if req.DeviceInfo != nil {
		raw, err := json.Marshal(req.DeviceInfo)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid deviceInfo format.", Err: err}
		}
		di := json.RawMessage(raw)
		deviceInfo = &di
	}

	trajectory := &models.Trajectory{
		ID:           id,
		UserID:       userID,
		JourneyID:    req.JourneyID,
		Title:        req.Title,
		Description:  req.Description,
		StartTime:    now,
		Status:       models.TrajectoryRaw,
		SportType:    models.SportType(req.SportType),
		IsBackground: req.IsBackground,
		DeviceInfo:   deviceInfo,
	}

	if req.Title == "" {
		trajectory.Title = "未命名轨迹"
	}
	if req.SportType == "" {
		trajectory.SportType = models.SportTypeWalking
	}

	if err := s.trajectoryRepo.Create(ctx, trajectory); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return trajectory, nil
}

// GetByID 按 ID 获取轨迹详情
func (s *trajectoryService) GetByID(ctx context.Context, userID, trajectoryID string) (*models.TrajectoryDetail, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}

	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	points, err := s.trajectoryRepo.GetPoints(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	detail := &models.TrajectoryDetail{
		Trajectory: *trajectory,
		Points:     points,
	}
	return detail, nil
}

// GetList 获取用户轨迹列表（分页）
func (s *trajectoryService) GetList(ctx context.Context, userID string, page, size int) (*models.TrajectoryListResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	total, err := s.trajectoryRepo.CountList(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	trajectories, err := s.trajectoryRepo.GetList(ctx, userID, page, size)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return &models.TrajectoryListResponse{
		Total: total,
		Page:  page,
		Size:  size,
		List:  trajectories,
	}, nil
}

// ListByJourneyID 按行程 ID 获取轨迹列表（分页）
func (s *trajectoryService) ListByJourneyID(ctx context.Context, userID, journeyID string, page, size int) (*models.TrajectoryListResponse, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	page, size = validatePageParams(page, size)

	total, err := s.trajectoryRepo.CountListByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	trajectories, err := s.trajectoryRepo.GetListByJourneyID(ctx, journeyID, page, size)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	if trajectories == nil {
		trajectories = []models.Trajectory{}
	}

	return &models.TrajectoryListResponse{
		Total: total,
		Page:  page,
		Size:  size,
		List:  trajectories,
	}, nil
}

// Update 更新轨迹
func (s *trajectoryService) Update(ctx context.Context, userID, trajectoryID string, req *models.CreateTrajectoryRequest) (*models.Trajectory, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}

	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if req.Title != "" {
		trajectory.Title = req.Title
	}
	if req.Description != nil {
		trajectory.Description = req.Description
	}
	if req.SportType != "" {
		trajectory.SportType = models.SportType(req.SportType)
	}
	trajectory.IsBackground = req.IsBackground

	if err := s.trajectoryRepo.Update(ctx, trajectory); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return trajectory, nil
}

// Delete 删除轨迹及其关联点
func (s *trajectoryService) Delete(ctx context.Context, userID, trajectoryID string) error {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}

	if trajectory.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.trajectoryRepo.Delete(ctx, trajectoryID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return nil
}

// BatchUpload 批量上传轨迹点
func (s *trajectoryService) BatchUpload(ctx context.Context, userID, trajectoryID string, req *models.BatchUploadRequest) error {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	now := time.Now()
	points := make([]models.TrajectoryPoint, len(req.Points))
	for i, p := range req.Points {
		points[i] = models.TrajectoryPoint{
			ID:           fmt.Sprintf("tp_%d_%d", now.UnixMilli(), i),
			TrajectoryID: trajectoryID,
			Latitude:     p.Latitude,
			Longitude:    p.Longitude,
			Altitude:     p.Altitude,
			Speed:        p.Speed,
			Accuracy:     p.Accuracy,
			Bearing:      p.Bearing,
			Timestamp:    p.Timestamp,
			UploadedAt:   now,
			CreatedAt:    now,
		}
	}

	if err := s.trajectoryRepo.BatchInsertPoints(ctx, trajectoryID, points); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Failed to batch insert points.", Err: err}
	}

	return nil
}

// AddPoint 添加单个轨迹点
func (s *trajectoryService) AddPoint(ctx context.Context, userID, trajectoryID string, point *models.BatchUploadPoint) error {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	now := time.Now()
	p := models.TrajectoryPoint{
		ID:           fmt.Sprintf("tp_%d_%d", now.UnixMilli(), rand.Intn(1000)),
		TrajectoryID: trajectoryID,
		Latitude:     point.Latitude,
		Longitude:    point.Longitude,
		Altitude:     point.Altitude,
		Speed:        point.Speed,
		Accuracy:     point.Accuracy,
		Bearing:      point.Bearing,
		Timestamp:    point.Timestamp,
		UploadedAt:   now,
		CreatedAt:    now,
	}

	if err := s.trajectoryRepo.BatchCreatePoints(ctx, []models.TrajectoryPoint{p}); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return nil
}

// GetPoints 获取轨迹的所有轨迹点
func (s *trajectoryService) GetPoints(ctx context.Context, userID, trajectoryID string) ([]models.TrajectoryPoint, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	points, err := s.trajectoryRepo.GetPoints(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return points, nil
}

// GetPointsByTimeRange 按时间范围获取轨迹点
func (s *trajectoryService) GetPointsByTimeRange(ctx context.Context, userID, trajectoryID string, start, end time.Time) ([]models.TrajectoryPoint, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	points, err := s.trajectoryRepo.GetPointsByTimeRange(ctx, trajectoryID, start, end)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return points, nil
}

// GetStats 获取轨迹统计信息
func (s *trajectoryService) GetStats(ctx context.Context, userID, trajectoryID string) (*models.TrajectoryStats, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	stats, err := s.trajectoryRepo.GetStats(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return stats, nil
}

// StartRecording 开始轨迹录制
func (s *trajectoryService) StartRecording(ctx context.Context, userID string, req *models.CreateTrajectoryRequest) (*models.Trajectory, error) {
	active, err := s.trajectoryRepo.GetActiveByUserID(ctx, userID)
	if err == nil && active != nil {
		return nil, &ServiceError{Code: 3009, Message: "You already have an active recording."}
	}
	return s.Create(ctx, userID, req)
}

// StopRecording 停止轨迹录制
func (s *trajectoryService) StopRecording(ctx context.Context, userID, trajectoryID string) (*models.Trajectory, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if trajectory.Status == models.TrajectoryCompleted {
		return nil, &ServiceError{Code: 3010, Message: "Recording has already been stopped."}
	}

	now := time.Now()
	trajectory.EndTime = &now
	trajectory.Status = models.TrajectoryCompleted

	points, err := s.trajectoryRepo.GetPoints(ctx, trajectoryID)
	if err == nil && len(points) >= 2 {
		duration := points[len(points)-1].Timestamp.Sub(points[0].Timestamp)
		durationMinutes := int(duration.Minutes())
		trajectory.DurationMinutes = &durationMinutes

		totalDistance := calculateTotalDistanceKM(points)
		trajectory.DistanceKm = &totalDistance
	}

	if err := s.trajectoryRepo.Update(ctx, trajectory); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return trajectory, nil
}

// GetActiveRecording 获取用户当前活跃的录制
func (s *trajectoryService) GetActiveRecording(ctx context.Context, userID string) (*models.Trajectory, error) {
	trajectory, err := s.trajectoryRepo.GetActiveByUserID(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrTrajectoryNotFound, Message: "No active recording found."}
	}
	return trajectory, nil
}

// ProcessTrajectory 处理轨迹（滤波、简化、异常检测）
func (s *trajectoryService) ProcessTrajectory(ctx context.Context, userID, trajectoryID string) (*models.Trajectory, error) {
	trajectory, err := s.trajectoryRepo.GetByID(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Trajectory not found."}
	}
	if trajectory.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	points, err := s.trajectoryRepo.GetPoints(ctx, trajectoryID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	if len(points) < 2 {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "At least 2 points required."}
	}

	_ = s.trajectoryRepo.UpdateStatus(ctx, trajectoryID, models.TrajectoryProcessing)

	processor := journey.NewTrajectoryProcessor(journey.NewGeoCalculator(nil), nil)
	processed, err := processor.Process(points)
	if err != nil {
		_ = s.trajectoryRepo.UpdateStatus(ctx, trajectoryID, models.TrajectoryFailed)
		return nil, &ServiceError{Code: response.ErrInternal, Message: "Failed to process trajectory.", Err: err}
	}

	if err := s.trajectoryRepo.DeletePoints(ctx, trajectoryID); err != nil {
		_ = s.trajectoryRepo.UpdateStatus(ctx, trajectoryID, models.TrajectoryFailed)
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	if len(processed) > 0 {
		if err := s.trajectoryRepo.BatchInsertPoints(ctx, trajectoryID, processed); err != nil {
			_ = s.trajectoryRepo.UpdateStatus(ctx, trajectoryID, models.TrajectoryFailed)
			return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
		}
	}

	now := time.Now()
	trajectory.EndTime = &now
	trajectory.Status = models.TrajectoryProcessed

	if len(processed) >= 2 {
		duration := processed[len(processed)-1].Timestamp.Sub(processed[0].Timestamp)
		durationMinutes := int(duration.Minutes())
		trajectory.DurationMinutes = &durationMinutes

		totalDistance := calculateTotalDistanceKM(processed)
		trajectory.DistanceKm = &totalDistance
	}

	if err := s.trajectoryRepo.Update(ctx, trajectory); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return trajectory, nil
}

// calculateTotalDistanceKM 计算轨迹点总距离（km）
func calculateTotalDistanceKM(points []models.TrajectoryPoint) float64 {
	if len(points) < 2 {
		return 0
	}
	total := 0.0
	for i := 1; i < len(points); i++ {
		total += haversineDistance(
			points[i-1].Latitude, points[i-1].Longitude,
			points[i].Latitude, points[i].Longitude,
		)
	}
	return total / 1000.0
}

// haversineDistance 计算两点间距离（米）
func haversineDistance(lat1, lon1, lat2, lon2 float64) float64 {
	const R = 6371000.0
	dLat := (lat2 - lat1) * math.Pi / 180
	dLon := (lon2 - lon1) * math.Pi / 180
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
			math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return R * c
}
