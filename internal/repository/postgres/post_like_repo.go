package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// PostLikeRepository 帖子点赞数据访问层
type PostLikeRepository struct {
	db *database.DB
}

func NewPostLikeRepository(db *database.DB) *PostLikeRepository {
	return &PostLikeRepository{db: db}
}

// Create 创建点赞
func (r *PostLikeRepository) Create(ctx context.Context, pl *models.PostLike) error {
	query := `INSERT INTO post_likes (id, post_id, user_id)
	          VALUES ($1, $2, $3)
	          RETURNING created_at`
	err := r.db.QueryRowContext(ctx, query,
		pl.ID, pl.PostID, pl.UserID,
	).Scan(&pl.CreatedAt)
	if err != nil {
		return fmt.Errorf("create post like: %w", err)
	}
	return nil
}

// Delete 取消点赞
func (r *PostLikeRepository) Delete(ctx context.Context, postID, userID string) error {
	result, err := r.db.ExecContext(ctx,
		"DELETE FROM post_likes WHERE post_id = $1 AND user_id = $2",
		postID, userID)
	if err != nil {
		return fmt.Errorf("delete post like: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("post like not found")
	}
	return nil
}

// GetByPostAndUser 检查用户是否已点赞
func (r *PostLikeRepository) GetByPostAndUser(ctx context.Context, postID, userID string) (*models.PostLike, error) {
	var pl models.PostLike
	err := r.db.GetContext(ctx, &pl,
		"SELECT id, post_id, user_id, created_at FROM post_likes WHERE post_id = $1 AND user_id = $2",
		postID, userID)
	if err != nil {
		return nil, fmt.Errorf("get post like: %w", err)
	}
	return &pl, nil
}

// CountByPost 统计帖子点赞数
func (r *PostLikeRepository) CountByPost(ctx context.Context, postID string) (int64, error) {
	var count int64
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM post_likes WHERE post_id = $1", postID)
	if err != nil {
		return 0, fmt.Errorf("count post likes: %w", err)
	}
	return count, nil
}
