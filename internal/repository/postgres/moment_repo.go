package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// MomentRepository 瞬间数据访问层
type MomentRepository struct {
	db *database.DB
}

func NewMomentRepository(db *database.DB) *MomentRepository {
	return &MomentRepository{db: db}
}

// Create 创建瞬间
func (r *MomentRepository) Create(ctx context.Context, m *models.Moment) error {
	query := `INSERT INTO moments (id, journey_id, type, title, recorded_at, poi_name, latitude, longitude, content_text, media_url, ai_analysis)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	          RETURNING created_at`
	err := r.db.QueryRowContext(ctx, query,
		m.ID, m.JourneyID, m.Type, m.Title, m.RecordedAt,
		m.PoiName, m.Latitude, m.Longitude,
		m.ContentText, m.MediaURL, m.AIAnalysis,
	).Scan(&m.CreatedAt)
	if err != nil {
		return fmt.Errorf("create moment: %w", err)
	}
	return nil
}

// GetByID 按 ID 查询瞬间
func (r *MomentRepository) GetByID(ctx context.Context, id string) (*models.Moment, error) {
	var m models.Moment
	err := r.db.GetContext(ctx, &m, "SELECT * FROM moments WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get moment by id: %w", err)
	}
	return &m, nil
}

// GetByJourneyID 按行程 ID 获取瞬间列表
func (r *MomentRepository) GetByJourneyID(ctx context.Context, journeyID string) ([]models.Moment, error) {
	var moments []models.Moment
	err := r.db.SelectContext(ctx, &moments,
		"SELECT * FROM moments WHERE journey_id = $1 ORDER BY created_at ASC", journeyID)
	if err != nil {
		return nil, fmt.Errorf("get moments by journey id: %w", err)
	}
	return moments, nil
}

// Update 更新瞬间字段
func (r *MomentRepository) Update(ctx context.Context, m *models.Moment) error {
	query := `UPDATE moments SET
	              title = $1, poi_name = $2, content_text = $3,
	              media_url = $4, ai_analysis = $5
	          WHERE id = $6`
	_, err := r.db.ExecContext(ctx, query,
		m.Title, m.PoiName, m.ContentText,
		m.MediaURL, m.AIAnalysis, m.ID)
	if err != nil {
		return fmt.Errorf("update moment: %w", err)
	}
	return nil
}

// Delete 删除瞬间
func (r *MomentRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM moments WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete moment: %w", err)
	}
	return nil
}

// CountByJourneyID 统计行程的瞬间数量
func (r *MomentRepository) CountByJourneyID(ctx context.Context, journeyID string) (int64, error) {
	var count int64
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM moments WHERE journey_id = $1", journeyID)
	if err != nil {
		return 0, fmt.Errorf("count moments: %w", err)
	}
	return count, nil
}
