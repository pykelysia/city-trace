package service

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/postgres"
	"city-trace/pkg/response"
)

// momentService 实现 MomentService 接口
type momentService struct {
	logger          *monitoring.Logger
	momentRepo      *postgres.MomentRepository
	journeyRepo     *postgres.JourneyRepository
	storageService  StorageService
}

// NewMomentService 创建瞬间服务实例
func NewMomentService(
	logger *monitoring.Logger,
	momentRepo *postgres.MomentRepository,
	journeyRepo *postgres.JourneyRepository,
	storageService StorageService,
) MomentService {
	return &momentService{
		momentRepo:     momentRepo,
		journeyRepo:    journeyRepo,
		storageService: storageService,
	}
}

// Create 创建瞬间
func (s *momentService) Create(ctx context.Context, userID string, req *CreateMomentRequest) (*MomentDetail, error) {
	// 校验行程存在且属于当前用户
	journey, err := s.journeyRepo.GetByID(ctx, req.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}
	if journey.Status != models.JourneyStatusOngoing {
		return nil, &ServiceError{Code: response.ErrJourneyEnded, Message: "Journey has ended, cannot add moments."}
	}

	// 解析经纬度
	var latF, lonF *float64
	if req.Lat != "" {
		v, err := strconv.ParseFloat(req.Lat, 64)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid latitude."}
		}
		latF = &v
	}
	if req.Lon != "" {
		v, err := strconv.ParseFloat(req.Lon, 64)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid longitude."}
		}
		lonF = &v
	}

	// 处理媒体文件（image/audio 类型必须上传文件）
	var mediaURL *string
	momentType := req.Type
	if momentType == "image" || momentType == "audio" {
		if req.Media == nil {
			return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Media file is required for " + momentType + " type."}
		}
		fileRecord, err := s.storageService.Upload(ctx, userID, req.Media, momentType)
		if err != nil {
			return nil, err
		}
		mediaURL = &fileRecord.URL
	} else if req.Media != nil {
		// text/markpoint/location 类型可以不上传，但如果上传了就存储
		fileRecord, err := s.storageService.Upload(ctx, userID, req.Media, "image")
		if err != nil {
			return nil, err
		}
		mediaURL = &fileRecord.URL
	}

	// 构建 poi_name
	var poiName *string
	if req.Location != "" {
		poiName = &req.Location
	}

	// 构建 content_text
	var contentText *string
	if req.Context != "" {
		contentText = &req.Context
	}

	// 生成业务主键
	now := time.Now()
	id := fmt.Sprintf("m_%d_%d", now.UnixMilli(), rand.Intn(1000))

	// 构建 Title（可为空）
	var title *string
	if req.Title != "" {
		title = &req.Title
	}

	// 默认为 jsonb '{}'
	aiAnalysis := make(map[string]interface{})

	moment := &models.Moment{
		ID:          id,
		JourneyID:   req.JourneyID,
		Type:        models.MomentType(momentType),
		Title:       title,
		RecordedAt:  now,
		PoiName:     poiName,
		Latitude:    latF,
		Longitude:   lonF,
		ContentText: contentText,
		MediaURL:    mediaURL,
		AIAnalysis:  aiAnalysis,
	}

	if err := s.momentRepo.Create(ctx, moment); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return toMomentDetail(moment), nil
}

// GetListByJourney 获取行程的瞬间列表
func (s *momentService) GetListByJourney(ctx context.Context, userID, journeyID string, page, size int) (*MomentListResponse, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	total, err := s.momentRepo.CountByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	moments, err := s.momentRepo.GetByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	list := make([]*MomentDetail, 0, len(moments))
	for i := range moments {
		d := toMomentDetail(&moments[i])
		list = append(list, d)
	}

	return &MomentListResponse{
		Total: total,
		Page:  page,
		Size:  size,
		List:  list,
	}, nil
}

// GetPresignedURL 获取文件的预签名 URL
func (s *momentService) GetPresignedURL(ctx context.Context, userID, fileID string) (string, error) {
	url, err := s.storageService.GetURL(ctx, userID, fileID)
	if err != nil {
		return "", &ServiceError{Code: response.ErrFileUpload, Message: "File not found."}
	}
	return url, nil
}

// GetByID 获取瞬间详情
func (s *momentService) GetByID(ctx context.Context, userID, momentID string) (*MomentDetail, error) {
	moment, err := s.momentRepo.GetByID(ctx, momentID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrMomentNotFound, Message: "Moment not found."}
	}

	// 权限校验：通过行程归属判断
	journey, err := s.journeyRepo.GetByID(ctx, moment.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	return toMomentDetail(moment), nil
}

// Update 更新瞬间
func (s *momentService) Update(ctx context.Context, userID, momentID string, req *UpdateMomentRequest) (*MomentDetail, error) {
	moment, err := s.momentRepo.GetByID(ctx, momentID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrMomentNotFound, Message: "Moment not found."}
	}

	// 权限校验
	journey, err := s.journeyRepo.GetByID(ctx, moment.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 更新字段（仅当表单中有值）
	if req.Title != "" {
		moment.Title = &req.Title
	}
	if req.Location != "" {
		moment.PoiName = &req.Location
	}
	if req.Context != "" {
		moment.ContentText = &req.Context
	}
	if req.MediaDescription != "" || req.Tags != "" {
		if moment.AIAnalysis == nil {
			moment.AIAnalysis = make(map[string]interface{})
		}
		if req.MediaDescription != "" {
			moment.AIAnalysis["description"] = req.MediaDescription
		}
		if req.Tags != "" {
			tags := strings.Split(req.Tags, ",")
			for i, t := range tags {
				tags[i] = strings.TrimSpace(t)
			}
			moment.AIAnalysis["tags"] = tags
		}
	}

	// 如果上传了新媒体文件
	if req.Media != nil {
		fileType := "image"
		if moment.Type == models.MomentTypeAudio {
			fileType = "audio"
		}
		fileRecord, err := s.storageService.Upload(ctx, userID, req.Media, fileType)
		if err != nil {
			return nil, err
		}
		moment.MediaURL = &fileRecord.URL
	}

	if err := s.momentRepo.Update(ctx, moment); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return toMomentDetail(moment), nil
}

// Delete 删除瞬间
func (s *momentService) Delete(ctx context.Context, userID, momentID string) error {
	moment, err := s.momentRepo.GetByID(ctx, momentID)
	if err != nil {
		return &ServiceError{Code: response.ErrMomentNotFound, Message: "Moment not found."}
	}

	// 权限校验
	journey, err := s.journeyRepo.GetByID(ctx, moment.JourneyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.momentRepo.Delete(ctx, momentID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return nil
}
