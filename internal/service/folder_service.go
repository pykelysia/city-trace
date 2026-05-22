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

// folderService 实现 FolderService 接口
type folderService struct {
	logger      *monitoring.Logger
	folderRepo  *postgres.FolderRepository
	journeyRepo *postgres.JourneyRepository
}

// NewFolderService 创建文件夹服务实例
func NewFolderService(logger *monitoring.Logger, folderRepo *postgres.FolderRepository, journeyRepo *postgres.JourneyRepository) FolderService {
	return &folderService{
		folderRepo:  folderRepo,
		journeyRepo: journeyRepo,
	}
}

// Create 创建文件夹
func (s *folderService) Create(ctx context.Context, userID string, req *CreateFolderRequest) (*models.FolderInfo, error) {
	if req.Name == "" {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Folder name is required."}
	}
	if req.Name == models.DefaultFolderName {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Folder name is reserved."}
	}

	// 检查同名文件夹
	existing, err := s.folderRepo.GetByUserAndName(ctx, userID, req.Name)
	if err == nil && existing != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Folder name already exists."}
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	now := time.Now()
	id := fmt.Sprintf("f_%d_%d", now.UnixMilli(), rand.Intn(1000))

	folder := &models.Folder{
		ID:          id,
		UserID:      userID,
		Name:        req.Name,
		Description: req.Description,
	}

	if err := s.folderRepo.Create(ctx, folder); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	info := folder.ToInfo()
	return &info, nil
}

// GetList 获取全部文件夹（含行程计数）
func (s *folderService) GetList(ctx context.Context, userID string) (*models.FolderListResponse, error) {
	folders, err := s.folderRepo.GetListByUser(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	// 过滤掉默认文件夹，对用户不可见
	filtered := make([]models.Folder, 0, len(folders))
	for _, f := range folders {
		if f.Name != models.DefaultFolderName {
			filtered = append(filtered, f)
		}
	}

	items := make([]models.FolderListItem, len(filtered))
	for i, f := range filtered {
		count, err := s.folderRepo.CountJourneysByFolder(ctx, f.ID)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
		}
		items[i] = models.FolderListItem{
			FolderID:     f.ID,
			Name:         f.Name,
			JourneyCount: count,
		}
	}

	return &models.FolderListResponse{Folders: items}, nil
}

// GetDetail 获取文件夹详情（含分页行程列表）
func (s *folderService) GetDetail(ctx context.Context, userID, folderID string, page, size int) (*models.FolderDetail, error) {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrFolderNotFound, Message: "Folder not found."}
	}

	if folder.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	total, err := s.journeyRepo.CountList(ctx, userID, &folderID, nil)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	p, siz := validatePageParams(page, size)
	journeys, err := s.journeyRepo.GetList(ctx, userID, p, siz, &folderID, nil, false)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	infoList := make([]models.JourneyInfo, len(journeys))
	for i, j := range journeys {
		infoList[i] = j.ToInfo()
	}

	return &models.FolderDetail{
		Total:       int(total),
		Page:        p,
		Size:        siz,
		FolderID:    folder.ID,
		Title:       folder.Name,
		Description: folder.Description,
		CreateTime:  folder.CreatedAt,
		Journeys:    infoList,
	}, nil
}

// Update 更新文件夹
func (s *folderService) Update(ctx context.Context, userID, folderID string, req *UpdateFolderRequest) (*models.FolderInfo, error) {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrFolderNotFound, Message: "Folder not found."}
	}

	if folder.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if req.Name != "" {
		folder.Name = req.Name
	}
	folder.Description = req.Description

	if err := s.folderRepo.Update(ctx, folder); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	info := folder.ToInfo()
	return &info, nil
}

// Delete 删除文件夹
func (s *folderService) Delete(ctx context.Context, userID, folderID string) error {
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return &ServiceError{Code: response.ErrFolderNotFound, Message: "Folder not found."}
	}

	if folder.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if folder.Name == models.DefaultFolderName {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Default folder cannot be deleted."}
	}

	if err := s.folderRepo.Delete(ctx, folderID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return nil
}

// MoveJourneyIn 将行程移入文件夹
func (s *folderService) MoveJourneyIn(ctx context.Context, userID, folderID, journeyID string) error {
	// 校验文件夹归属
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return &ServiceError{Code: response.ErrFolderNotFound, Message: "Folder not found."}
	}
	if folder.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 校验行程归属
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.folderRepo.MoveJourneyIn(ctx, folderID, journeyID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return nil
}

// MoveJourneyOut 将行程移出文件夹
func (s *folderService) MoveJourneyOut(ctx context.Context, userID, folderID, journeyID string) error {
	// 校验文件夹归属
	folder, err := s.folderRepo.GetByID(ctx, folderID)
	if err != nil {
		return &ServiceError{Code: response.ErrFolderNotFound, Message: "Folder not found."}
	}
	if folder.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 校验行程归属
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	if err := s.folderRepo.MoveJourneyOut(ctx, journeyID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}
	return nil
}
