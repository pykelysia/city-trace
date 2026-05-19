package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// StoryRepository 游记数据访问层
type StoryRepository struct {
	db *database.DB
}

// NewStoryRepository 创建游记仓库
func NewStoryRepository(db *database.DB) *StoryRepository {
	return &StoryRepository{db: db}
}

// CreateStory 创建游记
func (r *StoryRepository) CreateStory(ctx context.Context, story *models.GeneratedStory) error {
	query := `
		INSERT INTO generated_stories (
			journey_id, ai_task_id, title, body, hashtags, image_suggestions,
			style, language, word_count, reading_time_minutes, quality_score, is_published,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		) RETURNING id`

	err := r.db.QueryRowContext(ctx, query,
		story.JourneyID, story.AITaskID, story.Title, story.Body,
		pq.Array(story.Hashtags), story.ImageSuggestions,
		story.Style, story.Language, story.WordCount, story.ReadingTimeMin,
		story.QualityScore, story.IsPublished,
		story.CreatedAt, story.UpdatedAt,
	).Scan(&story.ID)
	if err != nil {
		return fmt.Errorf("create story: %w", err)
	}
	return nil
}

// GetStoryByID 根据ID获取游记
func (r *StoryRepository) GetStoryByID(ctx context.Context, storyID string) (*models.GeneratedStory, error) {
	query := `
		SELECT id, journey_id, ai_task_id, title, body, hashtags, image_suggestions,
		       style, language, word_count, reading_time_minutes, quality_score,
		       is_published, created_at, updated_at
		FROM generated_stories
		WHERE id = $1`

	var story models.GeneratedStory
	err := r.db.GetContext(ctx, &story, query, storyID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("story not found: %s", storyID)
		}
		return nil, fmt.Errorf("get story by id: %w", err)
	}
	return &story, nil
}

// GetStoriesByJourneyID 根据行程ID获取游记列表
func (r *StoryRepository) GetStoriesByJourneyID(ctx context.Context, journeyID string, limit, offset int) ([]*models.GeneratedStory, error) {
	query := `
		SELECT id, journey_id, ai_task_id, title, body, hashtags, image_suggestions,
		       style, language, word_count, reading_time_minutes, quality_score,
		       is_published, created_at, updated_at
		FROM generated_stories
		WHERE journey_id = $1
		ORDER BY created_at DESC`

	args := []interface{}{journeyID}
	argIdx := 2

	if limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, limit)
		argIdx++
	}
	if offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, offset)
	}

	var stories []*models.GeneratedStory
	err := r.db.SelectContext(ctx, &stories, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get stories by journey: %w", err)
	}
	return stories, nil
}

// GetStoriesByUserID 根据用户ID获取游记列表（分页）
func (r *StoryRepository) GetStoriesByUserID(ctx context.Context, userID string, page, size int) ([]*models.GeneratedStory, int, error) {
	whereClause := "WHERE j.user_id = $1"
	args := []interface{}{userID}

	// 获取总数
	countQuery := `
		SELECT COUNT(*)
		FROM generated_stories s
		JOIN journeys j ON s.journey_id = j.id
		` + whereClause

	var total int
	err := r.db.GetContext(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("count stories: %w", err)
	}

	// 获取分页数据
	offset := (page - 1) * size
	dataQuery := `
		SELECT s.id, s.journey_id, s.ai_task_id, s.title, s.body, s.hashtags, s.image_suggestions,
		       s.style, s.language, s.word_count, s.reading_time_minutes, s.quality_score,
		       s.is_published, s.created_at, s.updated_at
		FROM generated_stories s
		JOIN journeys j ON s.journey_id = j.id
		` + whereClause + `
		ORDER BY s.created_at DESC
		LIMIT $2 OFFSET $3`

	args = append(args, size, offset)

	var stories []*models.GeneratedStory
	err = r.db.SelectContext(ctx, &stories, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("get stories by user: %w", err)
	}

	return stories, total, nil
}

// UpdateStory 更新游记
func (r *StoryRepository) UpdateStory(ctx context.Context, story *models.GeneratedStory) error {
	query := `
		UPDATE generated_stories
		SET title = $1, body = $2, hashtags = $3, image_suggestions = $4,
		    style = $5, language = $6, word_count = $7, reading_time_minutes = $8,
		    quality_score = $9, is_published = $10, updated_at = CURRENT_TIMESTAMP
		WHERE id = $11`

	result, err := r.db.ExecContext(ctx, query,
		story.Title, story.Body, pq.Array(story.Hashtags), story.ImageSuggestions,
		story.Style, story.Language, story.WordCount, story.ReadingTimeMin,
		story.QualityScore, story.IsPublished, story.ID)
	if err != nil {
		return fmt.Errorf("update story: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("story not found: %s", story.ID)
	}

	return nil
}

// DeleteStory 删除游记
func (r *StoryRepository) DeleteStory(ctx context.Context, storyID string) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM generated_stories WHERE id = $1", storyID)
	if err != nil {
		return fmt.Errorf("delete story: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("story not found: %s", storyID)
	}

	return nil
}

// GetStoryStatistics 获取用户的游记统计信息
func (r *StoryRepository) GetStoryStatistics(ctx context.Context, userID string) (map[string]int, error) {
	query := `
		SELECT
			COUNT(*) as total_stories,
			COUNT(DISTINCT journey_id) as total_journeys,
			COALESCE(AVG(LENGTH(body)), 0) as avg_length
		FROM generated_stories s
		JOIN journeys j ON s.journey_id = j.id
		WHERE j.user_id = $1`

	var stats struct {
		TotalStories  int     `db:"total_stories"`
		TotalJourneys int     `db:"total_journeys"`
		AvgLength     float64 `db:"avg_length"`
	}

	err := r.db.GetContext(ctx, &stats, query, userID)
	if err != nil {
		return nil, fmt.Errorf("get story statistics: %w", err)
	}

	return map[string]int{
		"total_stories":  stats.TotalStories,
		"total_journeys": stats.TotalJourneys,
		"avg_length":     int(stats.AvgLength),
	}, nil
}

// PublishStory 发布游记（设置 is_published = true）
func (r *StoryRepository) PublishStory(ctx context.Context, storyID string) error {
	query := `UPDATE generated_stories SET is_published = true, updated_at = CURRENT_TIMESTAMP WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, storyID)
	if err != nil {
		return fmt.Errorf("publish story: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("story not found: %s", storyID)
	}

	return nil
}
