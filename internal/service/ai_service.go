package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/lib/pq"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/postgres"
	ai "city-trace/internal/service/ai"
	pb "city-trace/proto/generated"
	"city-trace/pkg/response"
)

// aiService 实现 AIService 接口
type aiService struct {
	logger      *monitoring.Logger
	aiRepo      *postgres.AIRepository
	journeyRepo *postgres.JourneyRepository
	momentRepo  *postgres.MomentRepository
	backend     ai.AIBackendClient
	taskQueue   *ai.TaskQueue
}

// NewAIService 创建 AI 服务实例
func NewAIService(
	logger *monitoring.Logger,
	aiRepo *postgres.AIRepository,
	journeyRepo *postgres.JourneyRepository,
	momentRepo *postgres.MomentRepository,
	backend ai.AIBackendClient,
	taskQueue *ai.TaskQueue,
) AIService {
	return &aiService{
		aiRepo:      aiRepo,
		journeyRepo: journeyRepo,
		momentRepo:  momentRepo,
		backend:     backend,
		taskQueue:   taskQueue,
	}
}

// AnalyzeImage 异步分析图片
func (s *aiService) AnalyzeImage(ctx context.Context, userID, momentID string) (*AITaskResult, error) {
	return s.createAnalysisTask(ctx, userID, momentID, models.AITaskImageAnalysis)
}

// AnalyzeAudio 异步分析音频
func (s *aiService) AnalyzeAudio(ctx context.Context, userID, momentID string) (*AITaskResult, error) {
	return s.createAnalysisTask(ctx, userID, momentID, models.AITaskAudioAnalysis)
}

// createAnalysisTask 创建并分发分析任务
func (s *aiService) createAnalysisTask(ctx context.Context, userID, momentID string, taskType models.AITaskType) (*AITaskResult, error) {
	// 校验瞬间存在且属于当前用户
	moment, err := s.momentRepo.GetByID(ctx, momentID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrMomentNotFound, Message: "Moment not found."}
	}

	journey, err := s.journeyRepo.GetByID(ctx, moment.JourneyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 校验类型匹配
	if taskType == models.AITaskImageAnalysis && moment.Type != models.MomentTypeImage {
		return nil, &ServiceError{Code: response.ErrTypeError, Message: "Moment is not an image type."}
	}
	if taskType == models.AITaskAudioAnalysis && moment.Type != models.MomentTypeAudio {
		return nil, &ServiceError{Code: response.ErrTypeError, Message: "Moment is not an audio type."}
	}

	// 构建请求 JSON
	reqJSON, _ := json.Marshal(map[string]string{
		"momentId": momentID,
		"type":     string(moment.Type),
	})

	// 创建数据库任务记录
	now := time.Now()
	taskID := fmt.Sprintf("ai_%d_%d", now.UnixMilli(), rand.Intn(1000))
	task := &models.AITask{
		ID:         taskID,
		UserID:     userID,
		MomentID:   &momentID,
		JourneyID:  &moment.JourneyID,
		TaskType:   taskType,
		Status:     models.AITaskPending,
		Request:    reqJSON,
		CreatedAt:  now,
	}

	if err := s.aiRepo.CreateTask(ctx, task); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	// 入队异步处理
	queueMsg := &ai.TaskMessage{
		TaskID:       taskID,
		UserID:       userID,
		MomentID:     momentID,
		JourneyID:    moment.JourneyID,
		TaskType:     taskType,
		MediaURL:     moment.MediaURLString(),
		LocationName: moment.PoiNameString(),
		CreatedAt:    now,
	}

	if err := s.taskQueue.Enqueue(ctx, queueMsg); err != nil {
		// 入队失败不阻断主流程，任务可通过重试恢复
		return &AITaskResult{
			TaskID:    taskID,
			TaskType:  taskType,
			Status:    models.AITaskPending,
			CreatedAt: now,
		}, nil
	}

	return &AITaskResult{
		TaskID:    taskID,
		TaskType:  taskType,
		Status:    models.AITaskPending,
		CreatedAt: now,
	}, nil
}

// GenerateNote 同步生成游记（等待 AI 响应）
func (s *aiService) GenerateNote(ctx context.Context, userID, journeyID, style, prompt string) (*models.GenerateNoteResponse, error) {
	// 校验行程存在且属于当前用户
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	// 校验 style
	validStyles := map[string]bool{"command": true, "moments": true, "diary": true, "poetry": true, "custom": true}
	if !validStyles[style] {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid style. Must be one of: command, moments, diary, poetry, custom."}
	}

	// 获取行程的所有瞬间
	moments, err := s.momentRepo.GetByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	// 转换为 AI 请求格式（对齐 proto Moment 消息）
	storyMoments := make([]ai.StoryMoment, 0, len(moments))
	for _, m := range moments {
		imageDesc := ""
		if m.AIAnalysis != nil {
			if d, ok := m.AIAnalysis["description"].(string); ok {
				imageDesc = d
			}
		}

		storyMoments = append(storyMoments, ai.StoryMoment{
			Type:         string(m.Type),
			Timestamp:    m.RecordedAt.Format(time.RFC3339),
			LocationName: m.PoiNameString(),
			ContentText:  m.ContentTextString(),
			ImageURL:     m.MediaURLString(),
			ImageDesc:    imageDesc,
		})
	}

	// 调用 AI 后端
	aiResp, err := s.backend.GenerateStory(ctx, &ai.GenerateStoryRequest{
		Moments:      storyMoments,
		Style:        style,
		CustomPrompt: prompt,
	})
	if err != nil {
		return nil, &ServiceError{Code: response.ErrAIUnavailable, Message: "AI service unavailable.", Err: err}
	}

	// 清理和去重标签
	cleanTags := cleanAndDedup(aiResp.Hashtags)

	// 保存游记到数据库
	now := time.Now()
	bodyLen := len([]rune(aiResp.Body))
	storyID := fmt.Sprintf("story_%d_%d", now.UnixMilli(), rand.Intn(1000))

	story := &models.Story{
		ID:                 storyID,
		JourneyID:          journeyID,
		Title:              aiResp.Title,
		Body:               aiResp.Body,
		Hashtags:           pq.StringArray(cleanTags),
		Style:              style,
		Language:           "zh-CN",
		WordCount:          bodyLen,
		ReadingTimeMinutes: max(1, bodyLen/300),
		IsPublished:        true,
		CreatedAt:          now,
		UpdatedAt:          now,
	}

	if err := s.aiRepo.CreateStory(ctx, story); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	// 异步更新行程的 ai_summary（不阻断主流程）
	go func() {
		summaryCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.aiRepo.UpdateJourneyAISummary(summaryCtx, journeyID, map[string]interface{}{
			"storyId":    storyID,
			"title":      aiResp.Title,
			"summary":    truncateString(aiResp.Body, 200),
			"generatedAt": now,
		})
	}()

	return &models.GenerateNoteResponse{
		Title: aiResp.Title,
		Body:  aiResp.Body,
		Tags:  cleanTags,
	}, nil
}

// GenerateNoteStream 流式生成游记，返回 chunk channel
func (s *aiService) GenerateNoteStream(ctx context.Context, userID, journeyID, style, prompt string) (<-chan *ai.StoryStreamChunk, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	validStyles := map[string]bool{"command": true, "moments": true, "diary": true, "poetry": true, "custom": true}
	if !validStyles[style] {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid style."}
	}

	moments, err := s.momentRepo.GetByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	storyMoments := make([]ai.StoryMoment, 0, len(moments))
	for _, m := range moments {
		imageDesc := ""
		if m.AIAnalysis != nil {
			if d, ok := m.AIAnalysis["description"].(string); ok {
				imageDesc = d
			}
		}
		storyMoments = append(storyMoments, ai.StoryMoment{
			Type:         string(m.Type),
			Timestamp:    m.RecordedAt.Format(time.RFC3339),
			LocationName: m.PoiNameString(),
			ContentText:  m.ContentTextString(),
			ImageURL:     m.MediaURLString(),
			ImageDesc:    imageDesc,
		})
	}

	streamCh, err := s.backend.GenerateStoryStream(ctx, &ai.GenerateStoryRequest{
		Moments:      storyMoments,
		Style:        style,
		CustomPrompt: prompt,
	})
	if err != nil {
		return nil, &ServiceError{Code: response.ErrAIUnavailable, Message: "AI service unavailable.", Err: err}
	}

	// 包装 channel：在后台监听 COMPLETE chunk 并持久化
	out := make(chan *ai.StoryStreamChunk, 8)
	go func() {
		defer close(out)
		var title, body string
		var hashtags []string
		for chunk := range streamCh {
			if chunk.Err != nil {
				out <- chunk
				return
			}
			switch chunk.Type {
			case pb.StoryChunkType_METADATA:
				title = chunk.Title
				hashtags = chunk.Hashtags
			case pb.StoryChunkType_COMPLETE:
				body = chunk.Body
				hashtags = chunk.Hashtags
			}
			out <- chunk
		}

		// 流结束后异步持久化
		if title != "" && body != "" {
			now := time.Now()
			bodyLen := len([]rune(body))
			storyID := fmt.Sprintf("story_%d_%d", now.UnixMilli(), rand.Intn(1000))
			story := &models.Story{
				ID:                 storyID,
				JourneyID:          journeyID,
				Title:              title,
				Body:               body,
				Hashtags:           pq.StringArray(cleanAndDedup(hashtags)),
				Style:              style,
				Language:           "zh-CN",
				WordCount:          bodyLen,
				ReadingTimeMinutes: max(1, bodyLen/300),
				IsPublished:        true,
				CreatedAt:          now,
				UpdatedAt:          now,
			}
			if err := s.aiRepo.CreateStory(context.Background(), story); err != nil {
				s.logger.WithContext(ctx).Error(ctx, "Failed to save story", "story_id", storyID, "error", err)
			}
		}
	}()
	return out, nil
}

// SummarizeTrip 同步生成行程摘要
func (s *aiService) SummarizeTrip(ctx context.Context, userID, journeyID string) (*TripSummarizeResponse, error) {
	journey, err := s.journeyRepo.GetByID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrJourneyNotFound, Message: "Journey not found."}
	}
	if journey.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	moments, err := s.momentRepo.GetByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	storyMoments := make([]ai.StoryMoment, 0, len(moments))
	for _, m := range moments {
		imageDesc := ""
		if m.AIAnalysis != nil {
			if d, ok := m.AIAnalysis["description"].(string); ok {
				imageDesc = d
			}
		}
		storyMoments = append(storyMoments, ai.StoryMoment{
			Type:         string(m.Type),
			Timestamp:    m.RecordedAt.Format(time.RFC3339),
			LocationName: m.PoiNameString(),
			ContentText:  m.ContentTextString(),
			ImageURL:     m.MediaURLString(),
			ImageDesc:    imageDesc,
		})
	}

	aiResp, err := s.backend.SummarizeTrip(ctx, &ai.TripSummarizeRequest{
		Moments: storyMoments,
	})
	if err != nil {
		return nil, &ServiceError{Code: response.ErrAIUnavailable, Message: "AI service unavailable.", Err: err}
	}

	return &TripSummarizeResponse{
		Summary: aiResp.Summary,
	}, nil
}

// AnalyzeProfile 同步生成行程档案评价
func (s *aiService) AnalyzeProfile(ctx context.Context, userID string) (*ProfileAnalyzeResponse, error) {
	journeys, err := s.journeyRepo.GetList(ctx, userID, 1, 100, nil, nil, false)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	summaries := make([]string, 0)
	for _, j := range journeys {
		if j.AISummary != nil {
			if summary, ok := j.AISummary["summary"].(string); ok && summary != "" {
				summaries = append(summaries, summary)
			}
		}
	}

	aiResp, err := s.backend.AnalyzeProfile(ctx, &ai.ProfileRequest{
		TripSummaries: summaries,
	})
	if err != nil {
		return nil, &ServiceError{Code: response.ErrAIUnavailable, Message: "AI service unavailable.", Err: err}
	}

	return &ProfileAnalyzeResponse{
		Evaluation: aiResp.Evaluation,
		Tags:       cleanAndDedup(aiResp.Tags),
	}, nil
}

// GetModels 查询 AI 可用模型列表
func (s *aiService) GetModels(ctx context.Context) (*ModelListResponse, error) {
	models, err := s.backend.GetModels(ctx)
	if err != nil {
		return &ModelListResponse{Models: []ModelInfo{
			{ID: "default", Name: "Default Model", Description: "AI service unavailable.", IsAvailable: false},
		}}, nil
	}

	list := make([]ModelInfo, len(models))
	for i, m := range models {
		list[i] = ModelInfo{
			ID:          m.ID,
			Name:        m.Name,
			Description: m.Description,
			IsAvailable: m.IsAvailable,
		}
	}
	if list == nil {
		list = []ModelInfo{}
	}

	return &ModelListResponse{Models: list}, nil
}

// GetStatus 查询 AI 服务状态
func (s *aiService) GetStatus(ctx context.Context) (*StatusResponse, error) {
	backendStatus, err := s.backend.GetStatus(ctx)
	if err != nil {
		return &StatusResponse{
			Status:  "unavailable",
			Version: "unknown",
		}, nil
	}

	return &StatusResponse{
		Status:     backendStatus.Status,
		Version:    backendStatus.Version,
		Uptime:     backendStatus.Uptime,
		QueueDepth: backendStatus.QueueDepth,
	}, nil
}

// CreateTask 创建 AI 任务（供通用 task 创建端点使用）
func (s *aiService) CreateTask(ctx context.Context, userID string, req *CreateTaskRequest) (*AITaskResult, error) {
	var taskType models.AITaskType
	switch req.TaskType {
	case "image_analysis":
		taskType = models.AITaskImageAnalysis
	case "audio_analysis":
		taskType = models.AITaskAudioAnalysis
	case "story_generation":
		taskType = models.AITaskStoryGeneration
	default:
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid task type."}
	}

	if req.MomentID != "" {
		return s.createAnalysisTask(ctx, userID, req.MomentID, taskType)
	}

	// 没有 momentID 时直接创建任务记录
	reqJSON, _ := json.Marshal(req)
	now := time.Now()
	taskID := fmt.Sprintf("ai_%d_%d", now.UnixMilli(), rand.Intn(1000))
	var journeyID *string
	if req.JourneyID != "" {
		journeyID = &req.JourneyID
	}

	task := &models.AITask{
		ID:        taskID,
		UserID:    userID,
		JourneyID: journeyID,
		TaskType:  taskType,
		Status:    models.AITaskPending,
		Request:   reqJSON,
		CreatedAt: now,
	}

	if err := s.aiRepo.CreateTask(ctx, task); err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	return &AITaskResult{
		TaskID:    taskID,
		TaskType:  taskType,
		Status:    models.AITaskPending,
		CreatedAt: now,
	}, nil
}

// GetTaskStatus 查询任务详情
func (s *aiService) GetTaskStatus(ctx context.Context, userID, taskID string) (*AITaskDetail, error) {
	task, err := s.aiRepo.GetTaskByID(ctx, taskID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInternal, Message: "Task not found."}
	}
	if task.UserID != userID {
		return nil, &ServiceError{Code: response.ErrPermissionDenied, Message: "Permission denied."}
	}

	return taskToDetail(task), nil
}

// ListTasks 列出用户的任务列表
func (s *aiService) ListTasks(ctx context.Context, userID string, page, size int) (*TaskListResponse, error) {
	page, size = validatePageParams(page, size)

	tasks, total, err := s.aiRepo.ListTasksByUser(ctx, userID, page, size)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	list := make([]AITaskDetail, len(tasks))
	for i, t := range tasks {
		list[i] = *taskToDetail(&t)
	}
	if list == nil {
		list = []AITaskDetail{}
	}

	return &TaskListResponse{
		Total: total,
		Page:  page,
		Size:  size,
		List:  list,
	}, nil
}

// GetTaskStats 获取任务统计
func (s *aiService) GetTaskStats(ctx context.Context, userID string) (*TaskStatsResponse, error) {
	stats, err := s.aiRepo.GetTaskStats(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Database error.", Err: err}
	}

	resp := &TaskStatsResponse{}
	if total, ok := stats["totalTasks"].(int64); ok {
		resp.TotalTasks = total
	}
	if byType, ok := stats["byType"].(map[string]int64); ok {
		resp.ByType = byType
	} else {
		resp.ByType = map[string]int64{}
	}
	if byStatus, ok := stats["byStatus"].(map[string]int64); ok {
		resp.ByStatus = byStatus
	} else {
		resp.ByStatus = map[string]int64{}
	}

	return resp, nil
}

// --- 辅助函数 ---

// taskToDetail 将 AITask 模型转换为 AITaskDetail DTO
func taskToDetail(t *models.AITask) *AITaskDetail {
	d := &AITaskDetail{
		TaskID:     t.ID,
		UserID:     t.UserID,
		JourneyID:  t.JourneyID,
		MomentID:   t.MomentID,
		TaskType:   t.TaskType,
		Status:     t.Status,
		ErrorMsg:   t.ErrorMsg,
		RetryCount: t.RetryCount,
		CreatedAt:  t.CreatedAt,
		UpdatedAt:  t.UpdatedAt,
		CompletedAt: t.CompletedAt,
	}

	if t.Result != nil {
		var resultMap map[string]interface{}
		if err := json.Unmarshal([]byte(*t.Result), &resultMap); err == nil {
			d.Result = resultMap
		} else {
			d.Result = map[string]interface{}{}
		}
	}

	return d
}

// cleanAndDedup 清理和去重字符串切片
func cleanAndDedup(items []string) []string {
	seen := make(map[string]struct{}, len(items))
	result := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

// truncateString 截断字符串到指定长度
func truncateString(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}

