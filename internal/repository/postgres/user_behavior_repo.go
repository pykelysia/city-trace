package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/domain/value_objects"
	"city-trace/internal/infrastructure/database"
	"city-trace/pkg/idgen"
)

// UserBehaviorConfig 用户行为配置
type UserBehaviorConfig struct {
	Scoring struct {
		BaseScore         float64       `json:"base_score"`
		ExtendedScore     float64       `json:"extended_score"`
		DurationThreshold time.Duration `json:"duration_threshold"`
	} `json:"scoring"`
	QueryLimits struct {
		UserHistoryLimit     int `json:"user_history_limit"`
		PopularHotspotsLimit int `json:"popular_hotspots_limit"`
		MaxQueryLimit        int `json:"max_query_limit"`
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
		config.Scoring.BaseScore = 1.0
		config.Scoring.ExtendedScore = 1.5
		config.Scoring.DurationThreshold = 30 * time.Second
		config.QueryLimits.UserHistoryLimit = 50
		config.QueryLimits.PopularHotspotsLimit = 20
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

// RecordVisit 记录用户访问热点行为
func (r *UserBehaviorRepository) RecordVisit(ctx context.Context, id, userID, hotspotID string, location *value_objects.Coordinates, duration time.Duration) error {
	data := map[string]interface{}{
		"location": map[string]float64{
			"lat": location.Lat,
			"lng": location.Lng,
		},
		"duration_seconds": duration.Seconds(),
		"visit_type":       "detail_view",
	}
	dataBytes, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal behavior data: %w", err)
	}

	query := `
		INSERT INTO user_behaviors (id, user_id, action_type, target_type, target_id, data, score, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	score := r.config.Scoring.BaseScore
	if duration > r.config.Scoring.DurationThreshold {
		score = r.config.Scoring.ExtendedScore
	}

	now := time.Now()
	_, err = r.db.ExecContext(ctx, query,
		id, userID, "visit", "hotspot", hotspotID,
		string(dataBytes), score, now, now)
	return err
}

// RecordVisitSimple 记录简单用户行为（无位置和时长信息）
func (r *UserBehaviorRepository) RecordVisitSimple(ctx context.Context, userID, targetType, targetID string) error {
	id := idgen.NewID("ub")
	now := time.Now()
	query := `
		INSERT INTO user_behaviors (id, user_id, action_type, target_type, target_id, data, score, timestamp, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`
	_, err := r.db.ExecContext(ctx, query,
		id, userID, "visit", targetType, targetID, "{}", r.config.Scoring.BaseScore, now, now)
	return err
}

// GetUserHistory 获取用户热点访问历史
func (r *UserBehaviorRepository) GetUserHistory(ctx context.Context, userID string, limit int) ([]*models.UserHotspotVisit, error) {
	if limit <= 0 || limit > r.config.QueryLimits.MaxQueryLimit {
		limit = r.config.QueryLimits.UserHistoryLimit
	}

	query := `
		SELECT
			target_id as hotspot_id,
			MAX(timestamp) as last_visit,
			COUNT(*) as visit_count,
			SUM(score) as total_score,
			COALESCE(AVG(CAST(data->>'duration_seconds' AS float)), 0) as avg_duration_seconds
		FROM user_behaviors
		WHERE user_id = $1
			AND action_type = 'visit'
			AND target_type = 'hotspot'
			AND timestamp > $2
		GROUP BY target_id
		ORDER BY last_visit DESC
		LIMIT $3`

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	rows, err := r.db.QueryContext(ctx, query, userID, sixMonthsAgo, limit)
	if err != nil {
		return nil, fmt.Errorf("get user hotspot history: %w", err)
	}
	defer rows.Close()

	var visits []*models.UserHotspotVisit
	for rows.Next() {
		visit := &models.UserHotspotVisit{}
		err := rows.Scan(&visit.HotspotID, &visit.LastVisit, &visit.VisitCount, &visit.TotalScore, &visit.AvgDurationSeconds)
		if err != nil {
			return nil, fmt.Errorf("scan user hotspot visit: %w", err)
		}
		visits = append(visits, visit)
	}

	return visits, nil
}

// GetPopularHotspots 获取热门热点
func (r *UserBehaviorRepository) GetPopularHotspots(ctx context.Context, since time.Time, limit int) ([]string, error) {
	if limit <= 0 || limit > r.config.QueryLimits.MaxQueryLimit {
		limit = r.config.QueryLimits.PopularHotspotsLimit
	}

	query := `
		SELECT target_id
		FROM user_behaviors
		WHERE target_type = 'hotspot'
			AND action_type = 'visit'
			AND timestamp > $1
		GROUP BY target_id
		ORDER BY SUM(score) DESC
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, since, limit)
	if err != nil {
		return nil, fmt.Errorf("get popular hotspots: %w", err)
	}
	defer rows.Close()

	var hotspotIDs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan hotspot id: %w", err)
		}
		hotspotIDs = append(hotspotIDs, id)
	}

	return hotspotIDs, nil
}

// GetHotspotScores 获取热点评分
func (r *UserBehaviorRepository) GetHotspotScores(ctx context.Context, hotspotIDs []string) ([]*models.HotspotScore, error) {
	if len(hotspotIDs) == 0 {
		return []*models.HotspotScore{}, nil
	}

	query := `
		SELECT target_id, SUM(score)
		FROM user_behaviors
		WHERE target_type = 'hotspot'
			AND action_type = 'visit'
			AND target_id = ANY($1)
			AND timestamp > $2
		GROUP BY target_id`

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	rows, err := r.db.QueryContext(ctx, query, hotspotIDs, sixMonthsAgo)
	if err != nil {
		return nil, fmt.Errorf("get hotspot scores: %w", err)
	}
	defer rows.Close()

	var scores []*models.HotspotScore
	for rows.Next() {
		score := &models.HotspotScore{}
		if err := rows.Scan(&score.HotspotID, &score.Score); err != nil {
			return nil, fmt.Errorf("scan hotspot score: %w", err)
		}
		scores = append(scores, score)
	}

	return scores, nil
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

// GetHotspotVisits 获取热点访问统计
func (r *UserBehaviorRepository) GetHotspotVisits(ctx context.Context, hotspotID string) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		`SELECT COUNT(*)
		 FROM user_behaviors
		 WHERE target_id = $1
		   AND target_type = 'hotspot'
		   AND action_type = 'visit'`, hotspotID)
	if err != nil {
		return 0, fmt.Errorf("get hotspot visits: %w", err)
	}
	return count, nil
}

// GetPopularHotspotIDs 获取热门热点 ID 列表
func (r *UserBehaviorRepository) GetPopularHotspotIDs(ctx context.Context, since time.Time, limit int) ([]string, error) {
	return r.GetPopularHotspots(ctx, since, limit)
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

// GetUserPreferences 获取用户偏好
func (r *UserBehaviorRepository) GetUserPreferences(ctx context.Context, userID string) (*models.UserPreferences, error) {
	query := `
		SELECT
			COALESCE(target_type, '') as preferred_category,
			COALESCE(AVG(score), 0) as avg_preferred_rating,
			COALESCE(COUNT(*)::float / 30, 0) as visit_frequency,
			COALESCE(COUNT(DISTINCT target_type)::float / 7, 0) as category_diversity
		FROM user_behaviors
		WHERE user_id = $1
			AND timestamp > $2
		GROUP BY target_type
		ORDER BY COUNT(*) DESC
		LIMIT 1`

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	prefs := &models.UserPreferences{}
	err := r.db.GetContext(ctx, prefs, query, userID, sixMonthsAgo)
	if err != nil {
		return nil, fmt.Errorf("get user preferences: %w", err)
	}

	return prefs, nil
}
