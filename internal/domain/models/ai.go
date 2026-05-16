package models

import "time"

// AITaskType AI 任务类型
type AITaskType string

const (
	AITaskAnalyzeImage AITaskType = "analyze_image"
	AITaskAnalyzeAudio AITaskType = "analyze_audio"
	AITaskGenerateNote AITaskType = "generate_note"
)

// AITaskStatus AI 任务处理状态
type AITaskStatus string

const (
	AITaskPending    AITaskStatus = "pending"
	AITaskProcessing AITaskStatus = "processing"
	AITaskCompleted  AITaskStatus = "completed"
	AITaskFailed     AITaskStatus = "failed"
)

// AITask AI 异步任务记录
type AITask struct {
	ID          string       `json:"id" db:"id"`
	UserID      string       `json:"userId" db:"user_id"`
	TaskType    AITaskType   `json:"taskType" db:"task_type"`
	Status      AITaskStatus `json:"status" db:"status"`
	Request     string       `json:"request" db:"request"`
	Result      *string      `json:"result,omitempty" db:"result"`
	ErrorMsg    *string      `json:"errorMsg,omitempty" db:"error_msg"`
	CreatedAt   time.Time    `json:"createdAt" db:"created_at"`
	CompletedAt *time.Time   `json:"completedAt,omitempty" db:"completed_at"`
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
