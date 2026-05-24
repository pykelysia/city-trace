package service

import (
	"context"
	"time"

	"city-trace/internal/domain/models"
	ai "city-trace/internal/service/ai"
)

// AIService AI 服务模块接口
type AIService interface {
	// AnalyzeImage 异步分析图片，返回任务 ID
	AnalyzeImage(ctx context.Context, userID, momentID string) (*AITaskResult, error)
	// AnalyzeAudio 异步分析音频，返回任务 ID
	AnalyzeAudio(ctx context.Context, userID, momentID string) (*AITaskResult, error)
	// GenerateNote 同步生成游记（需等待 AI 响应）
	GenerateNote(ctx context.Context, userID, journeyID, style, prompt string) (*models.GenerateNoteResponse, error)
	// GetModels 查询 AI 可用模型列表
	GetModels(ctx context.Context) (*ModelListResponse, error)
	// GetStatus 查询 AI 服务状态
	GetStatus(ctx context.Context) (*StatusResponse, error)
	// CreateTask 创建任意 AI 分析任务
	CreateTask(ctx context.Context, userID string, req *CreateTaskRequest) (*AITaskResult, error)
	// GetTaskStatus 查询任务状态
	GetTaskStatus(ctx context.Context, userID, taskID string) (*AITaskDetail, error)
	// ListTasks 列出用户的任务列表（分页）
	ListTasks(ctx context.Context, userID string, page, size int) (*TaskListResponse, error)
	// GetTaskStats 获取用户的任务统计
	GetTaskStats(ctx context.Context, userID string) (*TaskStatsResponse, error)
	// SummarizeTrip 同步生成行程摘要（将 Moments 压缩为高密度摘要）
	SummarizeTrip(ctx context.Context, userID, journeyID string) (*TripSummarizeResponse, error)
	// AnalyzeProfile 同步生成行程档案评价（基于多次行程摘要）
	AnalyzeProfile(ctx context.Context, userID string) (*ProfileAnalyzeResponse, error)
	// GenerateNoteStream 流式生成游记，返回 chunk channel 供 SSE 推送
	GenerateNoteStream(ctx context.Context, userID, journeyID, style, prompt string) (<-chan *ai.StoryStreamChunk, error)
}

// --- DTOs ---

// CreateTaskRequest 创建 AI 任务请求
type CreateTaskRequest struct {
	JourneyID string `json:"journeyId"`
	MomentID  string `json:"momentId"`
	TaskType  string `json:"taskType" binding:"required,oneof=image_analysis audio_analysis story_generation"`
}

// AITaskResult 创建任务的响应
type AITaskResult struct {
	TaskID    string              `json:"taskId"`
	TaskType  models.AITaskType   `json:"taskType"`
	Status    models.AITaskStatus `json:"status"`
	CreatedAt time.Time           `json:"createdAt"`
}

// AITaskDetail 任务详情
type AITaskDetail struct {
	TaskID      string                 `json:"taskId"`
	UserID      string                 `json:"userId"`
	JourneyID   *string                `json:"journeyId,omitempty"`
	MomentID    *string                `json:"momentId,omitempty"`
	TaskType    models.AITaskType      `json:"taskType"`
	Status      models.AITaskStatus    `json:"status"`
	Result      map[string]interface{} `json:"result,omitempty"`
	ErrorMsg    *string                `json:"errorMsg,omitempty"`
	RetryCount  int                    `json:"retryCount"`
	CreatedAt   time.Time              `json:"createdAt"`
	UpdatedAt   time.Time              `json:"updatedAt"`
	CompletedAt *time.Time             `json:"completedAt,omitempty"`
}

// TaskListResponse 任务列表分页响应
type TaskListResponse struct {
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	List  []AITaskDetail `json:"list"`
}

// TaskStatsResponse 任务统计
type TaskStatsResponse struct {
	TotalTasks   int64            `json:"totalTasks"`
	ByType       map[string]int64 `json:"byType"`
	ByStatus     map[string]int64 `json:"byStatus"`
	AvgProcessMs int64            `json:"avgProcessMs"`
}

// ModelListResponse AI 模型列表
type ModelListResponse struct {
	Models []ModelInfo `json:"models"`
}

// ModelInfo 模型信息
type ModelInfo struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IsAvailable bool   `json:"isAvailable"`
}

// StatusResponse AI 服务状态
type StatusResponse struct {
	Status     string `json:"status"` // available / degraded / unavailable
	Version    string `json:"version"`
	Uptime     string `json:"uptime"`
	QueueDepth int    `json:"queueDepth"`
}

// TripSummarizeResponse 行程摘要响应
type TripSummarizeResponse struct {
	Summary string `json:"summary"`
}

// ProfileAnalyzeResponse 行程档案评价响应
type ProfileAnalyzeResponse struct {
	Evaluation string   `json:"evaluation"`
	Tags       []string `json:"tags"`
}
