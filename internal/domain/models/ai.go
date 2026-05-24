package models

import (
	"encoding/json"
	"time"
)

// AITaskType AI 任务类型，对齐 init.sql CHECK 约束
type AITaskType string

const (
	AITaskImageAnalysis   AITaskType = "image_analysis"
	AITaskAudioAnalysis   AITaskType = "audio_analysis"
	AITaskStoryGeneration AITaskType = "story_generation"
)

// AITaskStatus AI 任务处理状态
type AITaskStatus string

const (
	AITaskPending    AITaskStatus = "pending"
	AITaskProcessing AITaskStatus = "processing"
	AITaskCompleted  AITaskStatus = "completed"
	AITaskFailed     AITaskStatus = "failed"
)

// AITask AI 异步任务记录，对齐 init.sql ai_tasks 表
type AITask struct {
	ID          string           `json:"id" db:"id"`
	UserID      string           `json:"userId" db:"user_id"`
	JourneyID   *string          `json:"journeyId,omitempty" db:"journey_id"`
	MomentID    *string          `json:"momentId,omitempty" db:"moment_id"`
	TaskType    AITaskType       `json:"taskType" db:"task_type"`
	Status      AITaskStatus     `json:"status" db:"status"`
	Request     json.RawMessage  `json:"request" db:"request"`
	Result      *json.RawMessage `json:"result,omitempty" db:"result"`
	ErrorMsg    *string          `json:"errorMsg,omitempty" db:"error_message"`
	RetryCount  int              `json:"retryCount" db:"retry_count"`
	CreatedAt   time.Time        `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time        `json:"updatedAt" db:"updated_at"`
	CompletedAt *time.Time       `json:"completedAt,omitempty" db:"completed_at"`
}

// GenerateNoteRequest POST /ai/generate/note 请求
type GenerateNoteRequest struct {
	JourneyID string `json:"journeyId" binding:"required"`
	Style     string `json:"style" binding:"required"` // command / moments / diary / poetry / custom
	Prompt    string `json:"prompt"`
}

// GenerateNoteResponse AI 游记生成响应
type GenerateNoteResponse struct {
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

// AnalyzeResponse AI 图片/音频分析响应
type AnalyzeResponse struct {
	MediaDescription string   `json:"mediaDescription"`
	Tags             []string `json:"tags"`
}
