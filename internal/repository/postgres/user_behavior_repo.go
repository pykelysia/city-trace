package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/domain/value_objects"
	"city-trace/internal/infrastructure/database"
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
func (r *UserBehaviorRepository) RecordVisit(ctx context.Context, userID, hotspotID string, location *value_objects.Coordinates, duration time.Duration) error {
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
		VALUES (gen_random_uuid()::text, $1, $2, $3, $4, $5, $6, $7, $8)`

	score := r.config.Scoring.BaseScore
	if duration > r.config.Scoring.DurationThreshold {
		score = r.config.Scoring.ExtendedScore
	}

	now := time.Now()
	_, err = r.db.ExecContext(ctx, query,
		userID, "visit", "hotspot", hotspotID,
		string(dataBytes), score, now, now)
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
		var visit models.UserHotspotVisit
		if err := rows.Scan(
			&visit.HotspotID,
			&visit.LastVisit,
			&visit.VisitCount,
			&visit.TotalScore,
			&visit.AvgDurationSeconds,
		); err != nil {
			return nil, fmt.Errorf("scan visit record: %w", err)
		}
		visits = append(visits, &visit)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate visit records: %w", err)
	}

	return visits, nil
}

// GetPopularHotspots 获取热门热点
func (r *UserBehaviorRepository) GetPopularHotspots(ctx context.Context, limit int) ([]*models.HotspotPopularity, error) {
	if limit <= 0 || limit > r.config.QueryLimits.MaxQueryLimit {
		limit = r.config.QueryLimits.PopularHotspotsLimit
	}

	query := `
		SELECT
			target_id as hotspot_id,
			COUNT(DISTINCT user_id) as unique_visitors,
			SUM(score) as total_score,
			AVG(score) as avg_score,
			MAX(timestamp) as last_activity
		FROM user_behaviors
		WHERE action_type = 'visit'
			AND target_type = 'hotspot'
			AND timestamp > $1
		GROUP BY target_id
		HAVING COUNT(DISTINCT user_id) >= 3
		ORDER BY total_score DESC
		LIMIT $2`

	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	rows, err := r.db.QueryContext(ctx, query, thirtyDaysAgo, limit)
	if err != nil {
		return nil, fmt.Errorf("get popular hotspots: %w", err)
	}
	defer rows.Close()

	var hotspots []*models.HotspotPopularity
	for rows.Next() {
		var hotspot models.HotspotPopularity
		if err := rows.Scan(
			&hotspot.HotspotID,
			&hotspot.UniqueVisitors,
			&hotspot.TotalScore,
			&hotspot.AvgScore,
			&hotspot.LastActivity,
		); err != nil {
			return nil, fmt.Errorf("scan popularity record: %w", err)
		}
		hotspots = append(hotspots, &hotspot)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate popularity records: %w", err)
	}

	return hotspots, nil
}

// GetHotspotScores 获取用户对热点的评分数据（用于推荐计算）
func (r *UserBehaviorRepository) GetHotspotScores(ctx context.Context, userID string, hotspotIDs []string) ([]*models.HotspotScore, error) {
	if len(hotspotIDs) == 0 {
		return nil, nil
	}

	query := `
		SELECT
			target_id as hotspot_id,
			SUM(score) as score
		FROM user_behaviors
		WHERE user_id = $1
			AND action_type IN ('visit', 'browse')
			AND target_type = 'hotspot'
			AND target_id = ANY($2)
			AND timestamp > $3
		GROUP BY target_id`

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)
	rows, err := r.db.QueryContext(ctx, query, userID, hotspotIDs, sixMonthsAgo)
	if err != nil {
		return nil, fmt.Errorf("get hotspot scores: %w", err)
	}
	defer rows.Close()

	var scores []*models.HotspotScore
	for rows.Next() {
		var s models.HotspotScore
		if err := rows.Scan(&s.HotspotID, &s.Score); err != nil {
			return nil, fmt.Errorf("scan hotspot score: %w", err)
		}
		scores = append(scores, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hotspot scores: %w", err)
	}

	return scores, nil
}

// RecordVisitSimple 记录用户访问行为（简化版，无位置和时长）
func (r *UserBehaviorRepository) RecordVisitSimple(ctx context.Context, userID, targetType, targetID string) error {
	query := `
		INSERT INTO user_behaviors (id, user_id, action_type, target_type, target_id, score, timestamp, created_at)
		VALUES (gen_random_uuid()::text, $1, 'visit', $2, $3, 1.0, NOW(), NOW())`
	_, err := r.db.ExecContext(ctx, query, userID, targetType, targetID)
	if err != nil {
		return fmt.Errorf("record visit: %w", err)
	}
	return nil
}

// GetUserVisits 获取用户访问记录（简化版，仅基础字段）
func (r *UserBehaviorRepository) GetUserVisits(ctx context.Context, userID string, limit int) ([]UserVisit, error) {
	if limit <= 0 || limit > r.config.QueryLimits.MaxQueryLimit {
		limit = r.config.QueryLimits.UserHistoryLimit
	}

	query := `
		SELECT target_id, target_type, score, timestamp
		FROM user_behaviors
		WHERE user_id = $1 AND action_type = 'visit'
		ORDER BY timestamp DESC
		LIMIT $2`
	var visits []UserVisit
	err := r.db.SelectContext(ctx, &visits, query, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("get user visits: %w", err)
	}
	return visits, nil
}

// GetHotspotVisits 获取热点访问次数（指定时间范围内）
func (r *UserBehaviorRepository) GetHotspotVisits(ctx context.Context, hotspotID string, since time.Time) (int, error) {
	query := `
		SELECT COUNT(*)
		FROM user_behaviors
		WHERE target_id = $1 AND action_type = 'visit' AND target_type = 'hotspot' AND timestamp >= $2`
	var count int
	err := r.db.GetContext(ctx, &count, query, hotspotID, since)
	if err != nil {
		return 0, fmt.Errorf("get hotspot visits: %w", err)
	}
	return count, nil
}

// GetPopularHotspotIDs 获取热门热点 ID 列表（按访问次数降序）
func (r *UserBehaviorRepository) GetPopularHotspotIDs(ctx context.Context, since time.Time, limit int) ([]string, error) {
	if limit <= 0 || limit > r.config.QueryLimits.MaxQueryLimit {
		limit = r.config.QueryLimits.PopularHotspotsLimit
	}

	query := `
		SELECT target_id
		FROM user_behaviors
		WHERE action_type = 'visit' AND target_type = 'hotspot' AND timestamp >= $1
		GROUP BY target_id
		ORDER BY COUNT(*) DESC
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, since, limit)
	if err != nil {
		return nil, fmt.Errorf("get popular hotspot IDs: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan popular hotspot ID: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// UpdateScore 更新用户行为记录分数
func (r *UserBehaviorRepository) UpdateScore(ctx context.Context, behaviorID string, score float64) error {
	query := `UPDATE user_behaviors SET score = $1 WHERE id = $2`
	result, err := r.db.ExecContext(ctx, query, score, behaviorID)
	if err != nil {
		return fmt.Errorf("update behavior score: %w", err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected: %w", err)
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// GetUserPreferences 获取用户偏好
func (r *UserBehaviorRepository) GetUserPreferences(ctx context.Context, userID string) (*models.UserPreferences, error) {
	query := `
		WITH user_visits AS (
			SELECT
				ub.*,
				gh.category,
				gh.rating
			FROM user_behaviors ub
			JOIN geo_hotspots gh ON ub.target_id = gh.id::text
			WHERE ub.user_id = $1
				AND ub.action_type = 'visit'
				AND ub.target_type = 'hotspot'
				AND ub.timestamp > $2
		)
		SELECT
			(
				SELECT category
				FROM user_visits
				GROUP BY category
				ORDER BY SUM(score) DESC
				LIMIT 1
			) as preferred_category,
			AVG(uv.rating) as avg_preferred_rating,
			COUNT(*)::float / GREATEST(
				EXTRACT(EPOCH FROM (MAX(uv.timestamp) - MIN(uv.timestamp))) / 86400, 1
			) as visit_frequency_per_day,
			COUNT(DISTINCT uv.category)::float / GREATEST(COUNT(*), 1) as category_diversity
		FROM user_visits uv`

	sixMonthsAgo := time.Now().AddDate(0, -6, 0)

	var prefCategory sql.NullString
	var avgRating sql.NullFloat64
	var visitFreq sql.NullFloat64
	var catDiversity sql.NullFloat64

	err := r.db.QueryRowContext(ctx, query, userID, sixMonthsAgo).Scan(
		&prefCategory, &avgRating, &visitFreq, &catDiversity)
	if err != nil {
		return &models.UserPreferences{
			PreferredCategory:  "general",
			AvgPreferredRating: 4.0,
			VisitFrequency:     1.0,
			CategoryDiversity:  0.5,
		}, nil
	}

	prefs := &models.UserPreferences{
		PreferredCategory:  "general",
		AvgPreferredRating: 4.0,
		VisitFrequency:     1.0,
		CategoryDiversity:  0.5,
	}
	if prefCategory.Valid {
		prefs.PreferredCategory = prefCategory.String
	}
	if avgRating.Valid {
		prefs.AvgPreferredRating = avgRating.Float64
	}
	if visitFreq.Valid {
		prefs.VisitFrequency = visitFreq.Float64
	}
	if catDiversity.Valid {
		prefs.CategoryDiversity = catDiversity.Float64
	}

	return prefs, nil
}
