package service

import (
	"context"
	"time"

	"city-trace/internal/domain/models"
)

// TrajectoryService 轨迹管理模块服务接口
type TrajectoryService interface {
	// Create 创建新轨迹
	Create(ctx context.Context, userID string, req *models.CreateTrajectoryRequest) (*models.Trajectory, error)
	// GetByID 按 ID 获取轨迹详情
	GetByID(ctx context.Context, userID, trajectoryID string) (*models.TrajectoryDetail, error)
	// GetList 获取用户轨迹列表（分页）
	GetList(ctx context.Context, userID string, page, size int) (*models.TrajectoryListResponse, error)
	// ListByJourneyID 按行程 ID 获取轨迹列表（分页）
	ListByJourneyID(ctx context.Context, userID, journeyID string, page, size int) (*models.TrajectoryListResponse, error)
	// Update 更新轨迹
	Update(ctx context.Context, userID, trajectoryID string, req *models.CreateTrajectoryRequest) (*models.Trajectory, error)
	// Delete 删除轨迹及其关联点
	Delete(ctx context.Context, userID, trajectoryID string) error
	// BatchUpload 批量上传轨迹点
	BatchUpload(ctx context.Context, userID, trajectoryID string, req *models.BatchUploadRequest) error
	// AddPoint 添加单个轨迹点
	AddPoint(ctx context.Context, userID, trajectoryID string, point *models.BatchUploadPoint) error
	// GetPoints 获取轨迹的所有轨迹点
	GetPoints(ctx context.Context, userID, trajectoryID string) ([]models.TrajectoryPoint, error)
	// GetPointsByTimeRange 按时间范围获取轨迹点
	GetPointsByTimeRange(ctx context.Context, userID, trajectoryID string, start, end time.Time) ([]models.TrajectoryPoint, error)
	// GetStats 获取轨迹统计信息
	GetStats(ctx context.Context, userID, trajectoryID string) (*models.TrajectoryStats, error)
	// StartRecording 开始轨迹录制
	StartRecording(ctx context.Context, userID string, req *models.CreateTrajectoryRequest) (*models.Trajectory, error)
	// StopRecording 停止轨迹录制
	StopRecording(ctx context.Context, userID, trajectoryID string) (*models.Trajectory, error)
	// GetActiveRecording 获取用户当前活跃的录制
	GetActiveRecording(ctx context.Context, userID string) (*models.Trajectory, error)
	// ProcessTrajectory 处理轨迹（滤波、简化、异常检测）
	ProcessTrajectory(ctx context.Context, userID, trajectoryID string) (*models.Trajectory, error)
}
