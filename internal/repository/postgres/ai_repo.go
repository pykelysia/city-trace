package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
	"city-trace/pkg/pagination"
)

// AIRepository AI 任务与游记数据访问层
type AIRepository struct {
	db *database.DB
}

func NewAIRepository(db *database.DB) *AIRepository {
	return &AIRepository{db: db}
}

// --- ai_tasks ---

// CreateTask 创建 AI 任务记录
func (r *AIRepository) CreateTask(ctx context.Context, task *models.AITask) error {
	query := `INSERT INTO ai_tasks (id, user_id, journey_id, moment_id, task_type, status, request, retry_count)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	          RETURNING created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		task.ID, task.UserID, task.JourneyID, task.MomentID,
		task.TaskType, task.Status, task.Request, task.RetryCount,
	).Scan(&task.CreatedAt, &task.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create ai task: %w", err)
	}
	return nil
}

// GetTaskByID 查询单个任务
func (r *AIRepository) GetTaskByID(ctx context.Context, id string) (*models.AITask, error) {
	var task models.AITask
	err := r.db.GetContext(ctx, &task, "SELECT * FROM ai_tasks WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get ai task: %w", err)
	}
	return &task, nil
}

// UpdateTaskStatus 更新任务状态和结果
func (r *AIRepository) UpdateTaskStatus(ctx context.Context, id string, status models.AITaskStatus, result json.RawMessage, errMsg *string) error {
	query := `UPDATE ai_tasks SET
	              status = $1, result = $2, error_message = $3,
	              completed_at = CASE WHEN $1 = 'completed' OR $1 = 'failed' THEN CURRENT_TIMESTAMP ELSE NULL END,
	              updated_at = CURRENT_TIMESTAMP
	          WHERE id = $4`
	_, err := r.db.ExecContext(ctx, query, status, result, errMsg, id)
	if err != nil {
		return fmt.Errorf("update task status: %w", err)
	}
	return nil
}

// IncrementTaskRetry 增加重试次数
func (r *AIRepository) IncrementTaskRetry(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE ai_tasks SET retry_count = retry_count + 1, updated_at = CURRENT_TIMESTAMP WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("increment task retry: %w", err)
	}
	return nil
}

// ListTasksByUser 查询用户的任务列表（分页）
func (r *AIRepository) ListTasksByUser(ctx context.Context, userID string, page, size int) ([]models.AITask, int64, error) {
	// 计数
	var total int64
	err := r.db.GetContext(ctx, &total,
		"SELECT COUNT(*) FROM ai_tasks WHERE user_id = $1", userID)
	if err != nil {
		return nil, 0, fmt.Errorf("count ai tasks: %w", err)
	}

	if total == 0 {
		return []models.AITask{}, 0, nil
	}

	// 分页查询
	p := pagination.NewPaginator(page, size, 0)
	args := []interface{}{userID, p.GetLimit(), p.GetOffset()}

	query := `SELECT id, user_id, journey_id, moment_id, task_type, status,
	          request, result, error_message, retry_count,
	          created_at, updated_at, completed_at
	          FROM ai_tasks WHERE user_id = $1
	          ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	var tasks []models.AITask
	err = r.db.SelectContext(ctx, &tasks, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list ai tasks: %w", err)
	}

	return tasks, total, nil
}

// GetTaskStats 获取用户的任务统计
func (r *AIRepository) GetTaskStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// 按类型统计
	typeRows, err := r.db.QueryContext(ctx,
		"SELECT task_type, COUNT(*) FROM ai_tasks WHERE user_id = $1 GROUP BY task_type", userID)
	if err != nil {
		return nil, fmt.Errorf("stats by type: %w", err)
	}
	defer typeRows.Close()

	byType := make(map[string]int64)
	for typeRows.Next() {
		var t string
		var c int64
		if err := typeRows.Scan(&t, &c); err != nil {
			continue
		}
		byType[t] = c
	}
	stats["byType"] = byType

	// 按状态统计
	statusRows, err := r.db.QueryContext(ctx,
		"SELECT status, COUNT(*) FROM ai_tasks WHERE user_id = $1 GROUP BY status", userID)
	if err != nil {
		return nil, fmt.Errorf("stats by status: %w", err)
	}
	defer statusRows.Close()

	byStatus := make(map[string]int64)
	for statusRows.Next() {
		var s string
		var c int64
		if err := statusRows.Scan(&s, &c); err != nil {
			continue
		}
		byStatus[s] = c
	}
	stats["byStatus"] = byStatus

	// 总数
	var total int64
	r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM ai_tasks WHERE user_id = $1", userID)
	stats["totalTasks"] = total

	return stats, nil
}

// --- generated_stories ---

// CreateStory 保存生成的游记
func (r *AIRepository) CreateStory(ctx context.Context, story *models.Story) error {
	imageSuggestions, _ := json.Marshal(story.ImageSuggestions)

	query := `INSERT INTO generated_stories
	          (id, journey_id, ai_task_id, title, body, hashtags, image_suggestions, style, language, word_count, reading_time_minutes, quality_score, is_published)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
	          RETURNING created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		story.ID, story.JourneyID, story.AITaskID, story.Title, story.Body,
		story.Hashtags, imageSuggestions, story.Style, story.Language,
		story.WordCount, story.ReadingTimeMinutes, story.QualityScore, story.IsPublished,
	).Scan(&story.CreatedAt, &story.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create story: %w", err)
	}
	return nil
}

// GetStoryByID 获取游记详情
func (r *AIRepository) GetStoryByID(ctx context.Context, id string) (*models.Story, error) {
	var story models.Story
	err := r.db.GetContext(ctx, &story, "SELECT * FROM generated_stories WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get story: %w", err)
	}
	return &story, nil
}

// ListStoriesByUser 查询用户游记列表（通过行程归属）
func (r *AIRepository) ListStoriesByUser(ctx context.Context, userID string, page, size int) ([]models.Story, int64, error) {
	// 计数
	var total int64
	err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM generated_stories s
		 JOIN journeys j ON s.journey_id = j.id
		 WHERE j.user_id = $1`, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("count stories: %w", err)
	}

	if total == 0 {
		return []models.Story{}, 0, nil
	}

	p := pagination.NewPaginator(page, size, 0)
	query := `SELECT s.id, s.journey_id, s.ai_task_id, s.title, s.body, s.hashtags,
	          s.image_suggestions, s.style, s.language, s.word_count, s.reading_time_minutes,
	          s.quality_score, s.is_published, s.created_at, s.updated_at
	          FROM generated_stories s
	          JOIN journeys j ON s.journey_id = j.id
	          WHERE j.user_id = $1
	          ORDER BY s.created_at DESC LIMIT $2 OFFSET $3`

	var stories []models.Story
	err = r.db.SelectContext(ctx, &stories, query, userID, p.GetLimit(), p.GetOffset())
	if err != nil {
		return nil, 0, fmt.Errorf("list stories: %w", err)
	}

	return stories, total, nil
}

// ListStoriesByJourneyID 查询行程的游记列表
func (r *AIRepository) ListStoriesByJourneyID(ctx context.Context, journeyID string) ([]models.Story, error) {
	var stories []models.Story
	err := r.db.SelectContext(ctx, &stories,
		`SELECT * FROM generated_stories WHERE journey_id = $1 ORDER BY created_at DESC`, journeyID)
	if err != nil {
		return nil, fmt.Errorf("list stories by journey: %w", err)
	}
	return stories, nil
}

// UpdateJourneyAISummary 更新行程的 ai_summary 字段
func (r *AIRepository) UpdateJourneyAISummary(ctx context.Context, journeyID string, summary map[string]interface{}) error {
	summaryJSON, err := json.Marshal(summary)
	if err != nil {
		return fmt.Errorf("marshal summary: %w", err)
	}

	_, err = r.db.ExecContext(ctx,
		`UPDATE journeys SET ai_summary = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2`,
		summaryJSON, journeyID)
	if err != nil {
		return fmt.Errorf("update journey ai summary: %w", err)
	}
	return nil
}

// GetPendingTasks 获取待处理的任务（用于后台消费者恢复）
func (r *AIRepository) GetPendingTasks(ctx context.Context, limit int) ([]models.AITask, error) {
	var tasks []models.AITask
	err := r.db.SelectContext(ctx, &tasks,
		`SELECT * FROM ai_tasks WHERE status IN ('pending', 'processing')
		 ORDER BY created_at ASC LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("get pending tasks: %w", err)
	}
	return tasks, nil
}

// GetUserTaskCountSince 获取用户在指定时间后的任务数
func (r *AIRepository) GetUserTaskCountSince(ctx context.Context, userID string, since time.Time) (int64, error) {
	var count int64
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM ai_tasks WHERE user_id = $1 AND created_at >= $2",
		userID, since)
	if err != nil {
		return 0, fmt.Errorf("count user tasks: %w", err)
	}
	return count, nil
}

