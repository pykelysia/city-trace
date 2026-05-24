package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/lib/pq"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
	"city-trace/pkg/pagination"
)

// PostRepository 社区帖子数据访问层
type PostRepository struct {
	db *database.DB
}

func NewPostRepository(db *database.DB) *PostRepository {
	return &PostRepository{db: db}
}

// Create 创建帖子
func (r *PostRepository) Create(ctx context.Context, p *models.Post) error {
	query := `
		INSERT INTO posts (id, user_id, journey_id, title, caption, images, city, tags, route_line,
		                   moment_count, duration_minutes, mileage_km, highlight_moments, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
		        CASE WHEN $9 = '' OR $9 IS NULL THEN NULL ELSE ST_GeomFromText($9, 4326) END,
		        $10, $11, $12, $13, $14)
		RETURNING created_at, updated_at`

	var tags []string
	if p.Tags != nil {
		tags = p.Tags
	}

	err := r.db.QueryRowContext(ctx, query,
		p.ID, p.UserID, p.JourneyID, p.Title, p.Caption,
		p.Images, p.City, pq.Array(tags), p.RouteLine,
		p.MomentCount, p.DurationMinutes, p.MileageKm,
		p.HighlightMoments, p.Status,
	).Scan(&p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create post: %w", err)
	}
	return nil
}

// GetByID 按 ID 查询帖子
func (r *PostRepository) GetByID(ctx context.Context, id string) (*models.Post, error) {
	var p models.Post
	err := r.db.GetContext(ctx, &p, `SELECT id, user_id, journey_id, title, caption, images, city, tags,
	       ST_AsText(route_line) AS route_line,
	       moment_count, duration_minutes, mileage_km, highlight_moments,
	       views_count, likes_count, status, created_at, updated_at
	       FROM posts WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get post by id: %w", err)
	}
	return &p, nil
}

// GetList 帖子列表（分页 + 筛选）
func (r *PostRepository) GetList(ctx context.Context, userID, city *string, tags []string, page, size int) ([]models.Post, int64, error) {
	where := []string{"status = 'published'"}
	args := []interface{}{}
	idx := 1

	if userID != nil && *userID != "" {
		where = append(where, fmt.Sprintf("user_id = $%d", idx))
		args = append(args, *userID)
		idx++
	}

	if city != nil && *city != "" {
		where = append(where, fmt.Sprintf("city = $%d", idx))
		args = append(args, *city)
		idx++
	}

	if len(tags) > 0 {
		where = append(where, fmt.Sprintf("tags @> $%d", idx))
		args = append(args, pq.Array(tags))
		idx++
	}

	// count
	var total int64
	countQuery := "SELECT COUNT(*) FROM posts WHERE " + strings.Join(where, " AND ")
	err := r.db.GetContext(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("count posts: %w", err)
	}

	if total == 0 {
		return []models.Post{}, 0, nil
	}

	// data
	p := pagination.NewPaginator(page, size, 0)
	args = append(args, p.GetLimit(), p.GetOffset())

	dataQuery := fmt.Sprintf(`SELECT id, user_id, journey_id, title, caption, images, city, tags,
	       ST_AsText(route_line) AS route_line,
	       moment_count, duration_minutes, mileage_km, highlight_moments,
	       views_count, likes_count, status, created_at, updated_at
	       FROM posts WHERE %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d`,
		strings.Join(where, " AND "), idx, idx+1)

	var posts []models.Post
	err = r.db.SelectContext(ctx, &posts, dataQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("list posts: %w", err)
	}

	return posts, total, nil
}

// Update 更新帖子（标题、描述、城市、标签）
func (r *PostRepository) Update(ctx context.Context, p *models.Post) error {
	query := `
		UPDATE posts SET title = $1, caption = $2, city = $3, tags = $4, updated_at = CURRENT_TIMESTAMP
		WHERE id = $5 AND user_id = $6
		RETURNING updated_at`

	var tags []string
	if p.Tags != nil {
		tags = p.Tags
	}

	result, err := r.db.ExecContext(ctx, query,
		p.Title, p.Caption, p.City, pq.Array(tags), p.ID, p.UserID)
	if err != nil {
		return fmt.Errorf("update post: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("post not found: %s", p.ID)
	}

	// re-read updated_at
	_ = r.db.GetContext(ctx, &p.UpdatedAt,
		"SELECT updated_at FROM posts WHERE id = $1", p.ID)

	return nil
}

// Delete 删除帖子（软删除 — 设置 status 为 deleted）
func (r *PostRepository) Delete(ctx context.Context, id, userID string) error {
	result, err := r.db.ExecContext(ctx,
		"UPDATE posts SET status = 'deleted', updated_at = CURRENT_TIMESTAMP WHERE id = $1 AND user_id = $2",
		id, userID)
	if err != nil {
		return fmt.Errorf("delete post: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("post not found: %s", id)
	}

	return nil
}

// IncrementViews 增加浏览次数
func (r *PostRepository) IncrementViews(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE posts SET views_count = views_count + 1 WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("increment views: %w", err)
	}
	return nil
}

// IncrementLikes 增加点赞数
func (r *PostRepository) IncrementLikes(ctx context.Context, id string, delta int) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE posts SET likes_count = likes_count + $1 WHERE id = $2", delta, id)
	if err != nil {
		return fmt.Errorf("increment likes: %w", err)
	}
	return nil
}

// UpdateHighlight 更新帖子快照数据
func (r *PostRepository) UpdateHighlight(ctx context.Context, id string, highlightMoments json.RawMessage, momentCount, durationMinutes int, mileageKm float64) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE posts SET highlight_moments = $1, moment_count = $2,
		 duration_minutes = $3, mileage_km = $4, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $5`,
		highlightMoments, momentCount, durationMinutes, mileageKm, id)
	if err != nil {
		return fmt.Errorf("update post highlight: %w", err)
	}
	return nil
}
