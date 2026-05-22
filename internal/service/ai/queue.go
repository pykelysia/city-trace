package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/pkg/config"
)

// --- Redis Key 常量 ---

const (
	// QueueKey AI 任务队列（Redis List）：LPUSH 入队，BLPop 出队
	QueueKey = "ai:task:queue"
	// StatusKeyPrefix 任务状态 Hash 前缀：ai:task:status:{taskID}
	StatusKeyPrefix = "ai:task:status:"
	// ResultKeyPrefix 任务结果 Key 前缀：ai:task:result:{taskID}
	ResultKeyPrefix = "ai:task:result:"
)

// TaskMessage 队列消息体
type TaskMessage struct {
	TaskID       string            `json:"taskId"`
	UserID       string            `json:"userId"`
	MomentID     string            `json:"momentId,omitempty"`
	JourneyID    string            `json:"journeyId,omitempty"`
	MediaURL     string            `json:"mediaUrl,omitempty"`     // 媒体文件 URL（对齐 proto ImageRequest.image_url / AudioRequest.audio_url）
	LocationName string            `json:"locationName,omitempty"` // POI 名称（对齐 proto ImageRequest.location_name）
	TaskType     models.AITaskType `json:"taskType"`
	CreatedAt    time.Time         `json:"createdAt"`
	Retry        int               `json:"retry"`
}

// TaskQueue AI 异步任务队列
// 使用 Redis List 实现 FIFO 队列，后台 goroutine 消费。
type TaskQueue struct {
	logger   *monitoring.Logger
	redis    *redis.Client
	cfg      *config.AIQueueConfig
	consumer AIBackendClient
	stopCh   chan struct{}
}

// NewTaskQueue 创建任务队列并启动后台消费者
func NewTaskQueue(logger *monitoring.Logger, redisClient *redis.Client, cfg *config.AIQueueConfig, consumer AIBackendClient) *TaskQueue {
	return &TaskQueue{
		logger:   logger,
		redis:    redisClient,
		cfg:      cfg,
		consumer: consumer,
		stopCh:   make(chan struct{}),
	}
}

// Enqueue 将任务压入队列
func (q *TaskQueue) Enqueue(ctx context.Context, msg *TaskMessage) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal task message: %w", err)
	}

	if err := q.redis.LPush(ctx, QueueKey, data).Err(); err != nil {
		return fmt.Errorf("lpush task queue: %w", err)
	}

	return nil
}

// StartConsumer 启动后台消费者 goroutine（阻塞）
func (q *TaskQueue) StartConsumer() {
	go func() {
		q.logger.Info(context.Background(), "AI Queue consumer started")

		for {
			select {
			case <-q.stopCh:
				q.logger.Info(context.Background(), "AI Queue consumer stopped")
				return
			default:
				q.processNext()
			}
		}
	}()
}

// StopConsumer 停止后台消费者
func (q *TaskQueue) StopConsumer() {
	close(q.stopCh)
}

// processNext 从队列取出一个任务并处理
func (q *TaskQueue) processNext() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := q.redis.BRPop(ctx, 5*time.Second, QueueKey).Result()
	if err != nil {
		if err == redis.Nil {
			return // 超时无数据，正常
		}
		q.logger.Error(context.Background(), "AI Queue BRPop error", "error", err)
		time.Sleep(time.Second)
		return
	}

	if len(result) < 2 {
		return
	}

	var msg TaskMessage
	if err := json.Unmarshal([]byte(result[1]), &msg); err != nil {
		q.logger.Error(context.Background(), "AI Queue unmarshal task", "error", err)
		return
	}

	q.logger.Info(context.Background(), "AI Queue processing task", "task_id", msg.TaskID, "type", msg.TaskType, "retry", msg.Retry)
	q.processTask(ctx, &msg)
}

// processTask 处理单个 AI 任务，失败时根据重试策略决定是否重新入队
func (q *TaskQueue) processTask(ctx context.Context, msg *TaskMessage) {
	// 更新状态为 processing
	q.setTaskStatus(msg.TaskID, "processing")

	var processErr error
	switch msg.TaskType {
	case models.AITaskImageAnalysis:
		processErr = q.processImageAnalysis(ctx, msg)
	case models.AITaskAudioAnalysis:
		processErr = q.processAudioAnalysis(ctx, msg)
	default:
		q.logger.Error(context.Background(), "AI Queue unknown task type", "type", msg.TaskType)
		q.failTask(msg.TaskID, "unknown task type")
		return
	}

	if processErr != nil {
		q.logger.Error(context.Background(), "AI Queue task failed", "task_id", msg.TaskID, "error", processErr)

		if msg.Retry < 3 {
			// 指数退避重试
			msg.Retry++
			delay := time.Duration(msg.Retry*msg.Retry*2) * time.Second
			time.Sleep(delay)

			if err := q.Enqueue(context.Background(), msg); err != nil {
				q.logger.Error(context.Background(), "AI Queue re-enqueue task failed", "task_id", msg.TaskID, "error", err)
			}
			q.setTaskStatus(msg.TaskID, "pending")
		} else {
			q.failTask(msg.TaskID, processErr.Error())
		}
		return
	}

	q.setTaskStatus(msg.TaskID, "completed")
}

// processImageAnalysis 处理图片分析
func (q *TaskQueue) processImageAnalysis(ctx context.Context, msg *TaskMessage) error {
	resp, err := q.consumer.ProcessImage(ctx, &ProcessImageRequest{
		ImageURL:     msg.MediaURL,
		LocationName: msg.LocationName,
	})
	if err != nil {
		return fmt.Errorf("process image: %w", err)
	}

	result := map[string]interface{}{
		"description":  resp.Description,
		"refinedTags":  resp.RefinedTags,
		"ocrContent":   resp.OCRContent,
	}

	data, _ := json.Marshal(result)
	if err := q.redis.Set(ctx, ResultKeyPrefix+msg.TaskID, data, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("save result: %w", err)
	}

	return nil
}

// processAudioAnalysis 处理音频分析
func (q *TaskQueue) processAudioAnalysis(ctx context.Context, msg *TaskMessage) error {
	resp, err := q.consumer.ProcessAudio(ctx, &ProcessAudioRequest{
		AudioURL: msg.MediaURL,
	})
	if err != nil {
		return fmt.Errorf("process audio: %w", err)
	}

	result := map[string]interface{}{
		"transcript": resp.Transcript,
		"sentiment":  resp.Sentiment,
		"keywords":   resp.Keywords,
	}

	data, _ := json.Marshal(result)
	if err := q.redis.Set(ctx, ResultKeyPrefix+msg.TaskID, data, 24*time.Hour).Err(); err != nil {
		return fmt.Errorf("save result: %w", err)
	}

	return nil
}

// setTaskStatus 设置任务状态（Redis Hash，24h TTL）
func (q *TaskQueue) setTaskStatus(taskID, status string) {
	q.redis.HSet(context.Background(), StatusKeyPrefix+taskID, "status", status)
	q.redis.Expire(context.Background(), StatusKeyPrefix+taskID, 24*time.Hour)
}

// failTask 标记任务失败并保存错误信息
func (q *TaskQueue) failTask(taskID, errMsg string) {
	q.redis.HSet(context.Background(), StatusKeyPrefix+taskID, map[string]interface{}{
		"status":  "failed",
		"error":   errMsg,
	})
	q.redis.Expire(context.Background(), StatusKeyPrefix+taskID, 24*time.Hour)
}
