package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// StoryMomentRepository 游记-瞬间关联数据访问层
type StoryMomentRepository struct {
	db *database.DB
}

func NewStoryMomentRepository(db *database.DB) *StoryMomentRepository {
	return &StoryMomentRepository{db: db}
}

// Create 创建游记-瞬间关联
func (r *StoryMomentRepository) Create(ctx context.Context, sm *models.StoryMoment) error {
	query := `INSERT INTO story_moments (id, story_id, moment_id, position, is_featured, usage_type)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          RETURNING created_at`
	err := r.db.QueryRowContext(ctx, query,
		sm.ID, sm.StoryID, sm.MomentID, sm.Position, sm.IsFeatured, sm.UsageType,
	).Scan(&sm.CreatedAt)
	if err != nil {
		return fmt.Errorf("create story moment: %w", err)
	}
	return nil
}

// GetByStoryID 获取游记关联的所有瞬间
func (r *StoryMomentRepository) GetByStoryID(ctx context.Context, storyID string) ([]models.StoryMoment, error) {
	var moments []models.StoryMoment
	err := r.db.SelectContext(ctx, &moments,
		`SELECT * FROM story_moments WHERE story_id = $1 ORDER BY position ASC`, storyID)
	if err != nil {
		return nil, fmt.Errorf("get story moments: %w", err)
	}
	return moments, nil
}

// GetByMomentID 获取瞬间关联的所有游记
func (r *StoryMomentRepository) GetByMomentID(ctx context.Context, momentID string) ([]models.StoryMoment, error) {
	var moments []models.StoryMoment
	err := r.db.SelectContext(ctx, &moments,
		"SELECT * FROM story_moments WHERE moment_id = $1 ORDER BY created_at DESC", momentID)
	if err != nil {
		return nil, fmt.Errorf("get moment stories: %w", err)
	}
	return moments, nil
}

// Delete 删除游记-瞬间关联
func (r *StoryMomentRepository) Delete(ctx context.Context, storyID, momentID string) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM story_moments WHERE story_id = $1 AND moment_id = $2",
		storyID, momentID)
	if err != nil {
		return fmt.Errorf("delete story moment: %w", err)
	}
	return nil
}

// DeleteByStoryID 删除游记的所有关联
func (r *StoryMomentRepository) DeleteByStoryID(ctx context.Context, storyID string) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM story_moments WHERE story_id = $1", storyID)
	if err != nil {
		return fmt.Errorf("delete story moments: %w", err)
	}
	return nil
}

// UpdatePosition 更新瞬间在游记中的位置
func (r *StoryMomentRepository) UpdatePosition(ctx context.Context, storyID, momentID string, position int) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE story_moments SET position = $1 WHERE story_id = $2 AND moment_id = $3",
		position, storyID, momentID)
	if err != nil {
		return fmt.Errorf("update story moment position: %w", err)
	}
	return nil
}

// ---------------------------------------------------------------------------
// Methods ported from CityTrace_Backend (naming aligned with spec)
// ---------------------------------------------------------------------------

// CreateStoryMoment 创建游记-瞬间关联
func (r *StoryMomentRepository) CreateStoryMoment(ctx context.Context, sm *models.StoryMoment) error {
	query := `
		INSERT INTO story_moments (id, story_id, moment_id, position, is_featured, usage_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, query,
		sm.ID, sm.StoryID, sm.MomentID, sm.Position, sm.IsFeatured, sm.UsageType, sm.CreatedAt)
	if err != nil {
		return fmt.Errorf("create story moment: %w", err)
	}
	return nil
}

// BatchCreateStoryMoments 批量创建游记-瞬间关联
func (r *StoryMomentRepository) BatchCreateStoryMoments(ctx context.Context, sms []*models.StoryMoment) error {
	if len(sms) == 0 {
		return nil
	}

	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	query := `
		INSERT INTO story_moments (id, story_id, moment_id, position, is_featured, usage_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	stmt, err := tx.PreparexContext(ctx, query)
	if err != nil {
		return fmt.Errorf("prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, sm := range sms {
		_, err := stmt.ExecContext(ctx,
			sm.ID, sm.StoryID, sm.MomentID, sm.Position, sm.IsFeatured, sm.UsageType, sm.CreatedAt)
		if err != nil {
			return fmt.Errorf("batch insert story moment: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// GetStoryMoments 获取游记关联的瞬间列表（含瞬间详情）
func (r *StoryMomentRepository) GetStoryMoments(ctx context.Context, storyID string) ([]*models.Moment, error) {
	query := `
		SELECT m.id, m.journey_id, m.type, m.recorded_at, m.poi_name,
		       ST_X(m.location) AS latitude, ST_Y(m.location) AS longitude,
		       m.content_text, m.media_url, m.ai_analysis, m.created_at
		FROM moments m
		INNER JOIN story_moments sm ON m.id = sm.moment_id
		WHERE sm.story_id = $1
		ORDER BY sm.position ASC`

	var moments []*models.Moment
	err := r.db.SelectContext(ctx, &moments, query, storyID)
	if err != nil {
		return nil, fmt.Errorf("get story moments: %w", err)
	}
	return moments, nil
}

// GetFeaturedMoments 获取游记的特色瞬间
func (r *StoryMomentRepository) GetFeaturedMoments(ctx context.Context, storyID string) ([]*models.Moment, error) {
	query := `
		SELECT m.id, m.journey_id, m.type, m.recorded_at, m.poi_name,
		       ST_X(m.location) AS latitude, ST_Y(m.location) AS longitude,
		       m.content_text, m.media_url, m.ai_analysis, m.created_at
		FROM moments m
		INNER JOIN story_moments sm ON m.id = sm.moment_id
		WHERE sm.story_id = $1 AND sm.is_featured = TRUE
		ORDER BY sm.position ASC`

	var moments []*models.Moment
	err := r.db.SelectContext(ctx, &moments, query, storyID)
	if err != nil {
		return nil, fmt.Errorf("get featured moments: %w", err)
	}
	return moments, nil
}

// GetStoriesByMoment 获取关联到指定瞬间的所有游记
func (r *StoryMomentRepository) GetStoriesByMoment(ctx context.Context, momentID string) ([]*models.GeneratedStory, error) {
	query := `
		SELECT s.id, s.journey_id, s.ai_task_id, s.title, s.body, s.hashtags, s.image_suggestions,
		       s.style, s.language, s.word_count, s.reading_time_minutes, s.quality_score,
		       s.is_published, s.created_at, s.updated_at
		FROM generated_stories s
		INNER JOIN story_moments sm ON s.id = sm.story_id
		WHERE sm.moment_id = $1
		ORDER BY s.created_at DESC`

	var stories []*models.GeneratedStory
	err := r.db.SelectContext(ctx, &stories, query, momentID)
	if err != nil {
		return nil, fmt.Errorf("get stories by moment: %w", err)
	}
	return stories, nil
}

// DeleteStoryMoment 删除单个游记-瞬间关联
func (r *StoryMomentRepository) DeleteStoryMoment(ctx context.Context, storyID, momentID string) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM story_moments WHERE story_id = $1 AND moment_id = $2", storyID, momentID)
	if err != nil {
		return fmt.Errorf("delete story moment: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("story moment not found")
	}
	return nil
}

// DeleteStoryMoments 删除游记的所有瞬间关联
func (r *StoryMomentRepository) DeleteStoryMoments(ctx context.Context, storyID string) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM story_moments WHERE story_id = $1", storyID)
	if err != nil {
		return fmt.Errorf("delete story moments: %w", err)
	}

	_, err = result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	return nil
}

// CountStoryMoments 统计游记关联的瞬间数量
func (r *StoryMomentRepository) CountStoryMoments(ctx context.Context, storyID string) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM story_moments WHERE story_id = $1", storyID)
	if err != nil {
		return 0, fmt.Errorf("count story moments: %w", err)
	}
	return count, nil
}
