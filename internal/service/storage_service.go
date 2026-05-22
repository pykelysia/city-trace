package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/infrastructure/storage"
	"city-trace/internal/repository/redis"
	"city-trace/pkg/config"

	"math/rand"
)

// AllowedImageExts 允许的图片扩展名
var AllowedImageExts = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".tiff": true, ".tif": true,
	".svg": true, ".avif": true, ".heic": true, ".ico": true,
}

// AllowedAudioExts 允许的音频扩展名
var AllowedAudioExts = map[string]bool{
	".mp3": true, ".m4a": true, ".wav": true, ".ogg": true,
	".webm": true, ".flac": true, ".aac": true,
}

// AllowedDocumentExts 允许的文档扩展名
var AllowedDocumentExts = map[string]bool{
	".pdf": true, ".txt": true, ".doc": true, ".docx": true,
}

// storageService 实现 StorageService 接口
type storageService struct {
	logger    *monitoring.Logger
	fileCache *redis.FileCache
	storage   storage.StorageClient
	cfg       *config.StorageConfig
}

// NewStorageService 创建文件存储服务
func NewStorageService(logger *monitoring.Logger, fileCache *redis.FileCache, storageClient storage.StorageClient, cfg *config.StorageConfig) StorageService {
	return &storageService{
		fileCache: fileCache,
		storage:   storageClient,
		cfg:       cfg,
	}
}

// allowedExts 按文件类型返回允许的扩展名集合
func allowedExts(fileType string) map[string]bool {
	switch fileType {
	case "image":
		return AllowedImageExts
	case "audio":
		return AllowedAudioExts
	case "document":
		return AllowedDocumentExts
	default:
		return AllowedImageExts
	}
}

// generateFileID 生成文件 ID: f_{timestamp}_{random}
func generateFileID() string {
	now := time.Now()
	return fmt.Sprintf("f_%d_%d", now.UnixMilli(), rand.Intn(10000))
}

// generateStoragePath 生成存储路径: files/{userID}/{type}/{year}/{month}/{day}/{fileID}{ext}
func generateStoragePath(userID, fileType, fileID, ext string) string {
	now := time.Now()
	return fmt.Sprintf("files/%s/%s/%04d/%02d/%02d/%s%s",
		userID, fileType, now.Year(), now.Month(), now.Day(), fileID, ext)
}

// generatePublicURL 生成公开访问 URL
func (s *storageService) generatePublicURL(storageKey string) string {
	switch s.cfg.Type {
	case "local":
		return fmt.Sprintf("/files/%s", storageKey)
	default:
		return storageKey
	}
}

// validateFile 校验文件大小和扩展名
func (s *storageService) validateFile(fileHeader *multipart.FileHeader, fileType string) (string, error) {
	maxSize := int64(s.cfg.MaxFileSizeMB) * 1024 * 1024
	if fileHeader.Size > maxSize {
		return "", &ServiceError{
			Code:    1002,
			Message: fmt.Sprintf("File too large. Max size: %dMB.", s.cfg.MaxFileSizeMB),
		}
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	if !allowedExts(fileType)[ext] {
		return "", &ServiceError{
			Code:    1002,
			Message: fmt.Sprintf("Unsupported file format for type: %s.", fileType),
		}
	}

	return ext, nil
}

// Upload 上传文件，元数据仅缓存
func (s *storageService) Upload(ctx context.Context, userID string, fileHeader *multipart.FileHeader, fileType string) (*models.FileRecord, error) {
	if fileType == "" {
		fileType = "image"
	}

	ext, err := s.validateFile(fileHeader, fileType)
	if err != nil {
		return nil, err
	}

	fileID := generateFileID()
	key := generateStoragePath(userID, fileType, fileID, ext)

	if err := s.storage.Upload(ctx, key, fileHeader); err != nil {
		return nil, &ServiceError{Code: 3006, Message: "File upload failed.", Err: err}
	}

	record := &models.FileRecord{
		ID:       fileID,
		UserID:   userID,
		FileType: fileType,
		URL:      s.generatePublicURL(key),
		Size:     fileHeader.Size,
		MimeType: ext,
		CreatedAt: time.Now(),
	}

	if err := s.fileCache.Set(ctx, record); err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	return record, nil
}

// Delete 从存储和缓存中删除文件
func (s *storageService) Delete(ctx context.Context, userID, fileID string) error {
	record, err := s.fileCache.Get(ctx, fileID)
	if err != nil {
		return &ServiceError{Code: 3006, Message: "File not found."}
	}
	if record.UserID != userID {
		return &ServiceError{Code: 2006, Message: "Permission denied."}
	}

	if err := s.storage.Delete(ctx, record.URL); err != nil {
		return &ServiceError{Code: 3006, Message: "File delete failed.", Err: err}
	}

	if err := s.fileCache.Delete(ctx, userID, fileID); err != nil {
		return &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	return nil
}

// GetInfo 从缓存获取文件信息
func (s *storageService) GetInfo(ctx context.Context, userID, fileID string) (*models.FileRecord, error) {
	record, err := s.fileCache.Get(ctx, fileID)
	if err != nil {
		return nil, &ServiceError{Code: 3006, Message: "File not found."}
	}
	if record.UserID != userID {
		return nil, &ServiceError{Code: 2006, Message: "Permission denied."}
	}
	return record, nil
}

// GetURL 获取文件访问 URL
func (s *storageService) GetURL(ctx context.Context, userID, fileID string) (string, error) {
	record, err := s.GetInfo(ctx, userID, fileID)
	if err != nil {
		return "", err
	}
	return record.URL, nil
}

// ListFiles 从缓存获取用户文件列表（分页）
func (s *storageService) ListFiles(ctx context.Context, userID, fileType string, page, size int) (*FileListResponse, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 10
	}

	fileIDs, err := s.fileCache.GetUserFileIDs(ctx, userID)
	if err != nil {
		fileIDs = []string{}
	}

	var records []*models.FileRecord
	for _, fid := range fileIDs {
		record, err := s.fileCache.Get(ctx, fid)
		if err != nil {
			continue
		}
		if fileType != "" && record.FileType != fileType {
			continue
		}
		records = append(records, record)
	}

	total := len(records)
	offset := (page - 1) * size
	if offset >= total {
		return &FileListResponse{
			Total: int64(total),
			Page:  page,
			Size:  size,
			List:  []*models.FileRecord{},
		}, nil
	}

	end := offset + size
	if end > total {
		end = total
	}

	return &FileListResponse{
		Total: int64(total),
		Page:  page,
		Size:  size,
		List:  records[offset:end],
	}, nil
}
