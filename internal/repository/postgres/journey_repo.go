package postgres

import (
	"context"
	"fmt"
	"strings"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
	"city-trace/pkg/pagination"
)

// JourneyRepository 行程数据访问层
type JourneyRepository struct {
	db *database.DB
}

func NewJourneyRepository(db *database.DB) *JourneyRepository {
	return &JourneyRepository{db: db}
}

// Create 创建行程
func (r *JourneyRepository) Create(ctx context.Context, j *models.Journey) error {
	query := `INSERT INTO journeys (id, user_id, folder_id, title, description, cover_url, status, start_time)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	          RETURNING created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		j.ID, j.UserID, j.FolderID, j.Title, j.Description, j.CoverURL,
		j.Status, j.StartTime,
	).Scan(&j.CreatedAt, &j.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create journey: %w", err)
	}
	return nil
}

// GetByID 按 ID 查询行程
func (r *JourneyRepository) GetByID(ctx context.Context, id string) (*models.Journey, error) {
	var j models.Journey
	err := r.db.GetContext(ctx, &j, `SELECT id, user_id, folder_id, title, description, cover_url, status,
	       start_time, end_time,
	       ST_AsText(route_line) AS route_line,
	       ai_summary, created_at, updated_at
	       FROM journeys WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get journey by id: %w", err)
	}
	return &j, nil
}

// CountList 统计行程总数（按用户 + 可选筛选条件）
func (r *JourneyRepository) CountList(ctx context.Context, userID string, folderID, keyword *string) (int64, error) {
	where := []string{"user_id = $1"}
	args := []interface{}{userID}
	idx := 2

	if folderID != nil && *folderID != "" {
		where = append(where, fmt.Sprintf("folder_id = $%d", idx))
		args = append(args, *folderID)
		idx++
	} else if folderID != nil {
		where = append(where, "folder_id IS NULL")
	}

	if keyword != nil && *keyword != "" {
		where = append(where, fmt.Sprintf("title ILIKE $%d", idx))
		args = append(args, "%"+*keyword+"%")
		idx++
	}

	query := "SELECT COUNT(*) FROM journeys WHERE " + strings.Join(where, " AND ")
	var total int64
	err := r.db.GetContext(ctx, &total, query, args...)
	if err != nil {
		return 0, fmt.Errorf("count journeys: %w", err)
	}
	return total, nil
}

// GetList 行程列表（分页 + 筛选 + 排序）
func (r *JourneyRepository) GetList(ctx context.Context, userID string, page, size int, folderID, keyword *string, timeAscend bool) ([]models.Journey, error) {
	where := []string{"user_id = $1"}
	args := []interface{}{userID}
	idx := 2

	if folderID != nil && *folderID != "" {
		where = append(where, fmt.Sprintf("folder_id = $%d", idx))
		args = append(args, *folderID)
		idx++
	} else if folderID != nil {
		where = append(where, "folder_id IS NULL")
	}

	if keyword != nil && *keyword != "" {
		where = append(where, fmt.Sprintf("title ILIKE $%d", idx))
		args = append(args, "%"+*keyword+"%")
		idx++
	}

	order := "DESC"
	if timeAscend {
		order = "ASC"
	}

	p := pagination.NewPaginator(page, size, 0)
	args = append(args, p.GetLimit(), p.GetOffset())

	query := fmt.Sprintf(`SELECT id, user_id, folder_id, title, description, cover_url, status,
	       start_time, end_time, created_at, updated_at
	       FROM journeys WHERE %s ORDER BY start_time %s LIMIT $%d OFFSET $%d`,
		strings.Join(where, " AND "), order, idx, idx+1)

	var journeys []models.Journey
	err := r.db.SelectContext(ctx, &journeys, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list journeys: %w", err)
	}
	return journeys, nil
}

// Update 更新行程标题和描述
func (r *JourneyRepository) Update(ctx context.Context, j *models.Journey) error {
	query := `UPDATE journeys SET title = $1, description = $2, updated_at = CURRENT_TIMESTAMP
	          WHERE id = $3
	          RETURNING updated_at`
	err := r.db.QueryRowContext(ctx, query, j.Title, j.Description, j.ID).Scan(&j.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update journey: %w", err)
	}
	return nil
}

// End 结束行程（设置结束时间和状态）
func (r *JourneyRepository) End(ctx context.Context, id string, endTime interface{}) error {
	query := `UPDATE journeys SET status = 'ended', end_time = $1, updated_at = CURRENT_TIMESTAMP
	          WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, endTime, id)
	if err != nil {
		return fmt.Errorf("end journey: %w", err)
	}
	return nil
}

// Delete 删除行程
func (r *JourneyRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM journeys WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete journey: %w", err)
	}
	return nil
}

// HasOngoingJourney 检查用户是否有进行中的行程
func (r *JourneyRepository) HasOngoingJourney(ctx context.Context, userID string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		"SELECT EXISTS(SELECT 1 FROM journeys WHERE user_id = $1 AND status = 'ongoing')", userID)
	if err != nil {
		return false, fmt.Errorf("check ongoing journey: %w", err)
	}
	return exists, nil
}

// GetActiveByUserID 获取用户进行中的行程
func (r *JourneyRepository) GetActiveByUserID(ctx context.Context, userID string) (*models.Journey, error) {
	var j models.Journey
	err := r.db.GetContext(ctx, &j, `SELECT id, user_id, folder_id, title, description, cover_url, status,
	       start_time, end_time,
	       ST_AsText(route_line) AS route_line,
	       ai_summary, created_at, updated_at
	       FROM journeys WHERE user_id = $1 AND status = 'ongoing' ORDER BY created_at DESC LIMIT 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("get active journey: %w", err)
	}
	return &j, nil
}

// GetMomentIDsByJourneyID 获取行程关联的瞬间 ID 列表
func (r *JourneyRepository) GetMomentIDsByJourneyID(ctx context.Context, journeyID string) ([]string, error) {
	var ids []string
	err := r.db.SelectContext(ctx, &ids,
		"SELECT id FROM moments WHERE journey_id = $1 ORDER BY created_at ASC", journeyID)
	if err != nil {
		return nil, fmt.Errorf("get moment ids: %w", err)
	}
	return ids, nil
}
