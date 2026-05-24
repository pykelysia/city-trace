package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"city-trace/internal/infrastructure/database"
)

// UserBehaviorConfig 用户行为配置
type UserBehaviorConfig struct {
	QueryLimits struct {
		UserHistoryLimit int `json:"user_history_limit"`
		MaxQueryLimit    int `json:"max_query_limit"`
	} `json:"query_limits"`
}

// UserBehaviorRepository 用户行为仓库
type UserBehaviorRepository struct {
	db     *database.DB
	config *UserBehaviorConfig
}

// NewUserBehaviorRepository 创建用户行为仓库
func NewUserBehaviorRepository(db *database.DB, config *UserBehaviorConfig) *UserBehaviorRepository {
	if config == nil {
		config = &UserBehaviorConfig{}
		config.QueryLimits.UserHistoryLimit = 50
		config.QueryLimits.MaxQueryLimit = 100
	}
	return &UserBehaviorRepository{db: db, config: config}
}

// UserBehavior 用户行为记录
type UserBehavior struct {
	ID         string          `db:"id"`
	UserID     string          `db:"user_id"`
	ActionType string          `db:"action_type"`
	TargetType string          `db:"target_type"`
	TargetID   string          `db:"target_id"`
	Data       json.RawMessage `db:"data"`
	Score      float64         `db:"score"`
	Timestamp  time.Time       `db:"timestamp"`
	CreatedAt  time.Time       `db:"created_at"`
}

// UserVisit 用户访问记录（简化版，仅基础查询字段）
type UserVisit struct {
	TargetID   string    `db:"target_id"`
	TargetType string    `db:"target_type"`
	Score      float64   `db:"score"`
	Timestamp  time.Time `db:"timestamp"`
}

// GetUserVisits 获取用户访问记录
func (r *UserBehaviorRepository) GetUserVisits(ctx context.Context, userID string, limit int) ([]*UserVisit, error) {
	if limit <= 0 || limit > r.config.QueryLimits.MaxQueryLimit {
		limit = r.config.QueryLimits.UserHistoryLimit
	}

	query := `
		SELECT target_id, target_type, score, timestamp
		FROM user_behaviors
		WHERE user_id = $1
		ORDER BY timestamp DESC
		LIMIT $2`

	var visits []*UserVisit
	err := r.db.SelectContext(ctx, &visits, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("get user visits: %w", err)
	}

	return visits, nil
}

// UpdateScore 更新行为评分
func (r *UserBehaviorRepository) UpdateScore(ctx context.Context, behaviorID string, score float64) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE user_behaviors SET score = $1 WHERE id = $2", score, behaviorID)
	if err != nil {
		return fmt.Errorf("update behavior score: %w", err)
	}
	return nil
}
