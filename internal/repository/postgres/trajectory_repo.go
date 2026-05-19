package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// TrajectoryRepository 轨迹数据访问层
type TrajectoryRepository struct {
	db *database.DB
}

func NewTrajectoryRepository(db *database.DB) *TrajectoryRepository {
	return &TrajectoryRepository{db: db}
}

// Create 创建轨迹主记录
func (r *TrajectoryRepository) Create(ctx context.Context, t *models.Trajectory) error {
	query := `INSERT INTO trajectories (id, user_id, journey_id, title, description, start_time, end_time, status, sport_type, is_background, device_info)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
	          RETURNING created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		t.ID, t.UserID, t.JourneyID, t.Title, t.Description,
		t.StartTime, t.EndTime, t.Status, t.SportType,
		t.IsBackground, t.DeviceInfo,
	).Scan(&t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create trajectory: %w", err)
	}
	return nil
}

// GetByID 按 ID 查询轨迹
func (r *TrajectoryRepository) GetByID(ctx context.Context, id string) (*models.Trajectory, error) {
	var t models.Trajectory
	err := r.db.GetContext(ctx, &t, "SELECT * FROM trajectories WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get trajectory: %w", err)
	}
	return &t, nil
}

// GetByJourneyID 按行程 ID 查询轨迹
func (r *TrajectoryRepository) GetByJourneyID(ctx context.Context, journeyID string) (*models.Trajectory, error) {
	var t models.Trajectory
	err := r.db.GetContext(ctx, &t,
		"SELECT * FROM trajectories WHERE journey_id = $1 ORDER BY created_at DESC LIMIT 1", journeyID)
	if err != nil {
		return nil, fmt.Errorf("get trajectory by journey: %w", err)
	}
	return &t, nil
}

// UpdateStatus 更新轨迹状态和统计信息
func (r *TrajectoryRepository) UpdateStatus(ctx context.Context, id string, status models.TrajectoryStatus) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE trajectories SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
		status, id)
	if err != nil {
		return fmt.Errorf("update trajectory status: %w", err)
	}
	return nil
}

// Delete 删除轨迹及其关联点（CASCADE）
func (r *TrajectoryRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM trajectories WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete trajectory: %w", err)
	}
	return nil
}

// DeleteByJourneyID 按行程 ID 删除轨迹
func (r *TrajectoryRepository) DeleteByJourneyID(ctx context.Context, journeyID string) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM trajectories WHERE journey_id = $1", journeyID)
	if err != nil {
		return fmt.Errorf("delete trajectory by journey: %w", err)
	}
	return nil
}

// --- 轨迹点 ---

// BatchCreatePoints 批量创建轨迹点
func (r *TrajectoryRepository) BatchCreatePoints(ctx context.Context, points []models.TrajectoryPoint) error {
	if len(points) == 0 {
		return nil
	}

	query := `INSERT INTO trajectory_points (id, trajectory_id, latitude, longitude, altitude, speed, accuracy, bearing, timestamp, batch_id)
	          VALUES (:id, :trajectory_id, :latitude, :longitude, :altitude, :speed, :accuracy, :bearing, :timestamp, :batch_id)
	          ON CONFLICT (trajectory_id, timestamp) DO NOTHING`

	for i := range points {
		_, err := r.db.NamedExecContext(ctx, query, &points[i])
		if err != nil {
			return fmt.Errorf("batch create point: %w", err)
		}
	}
	return nil
}

// GetPointsByTrajectoryID 获取轨迹的所有轨迹点
func (r *TrajectoryRepository) GetPointsByTrajectoryID(ctx context.Context, trajectoryID string) ([]models.TrajectoryPoint, error) {
	var points []models.TrajectoryPoint
	err := r.db.SelectContext(ctx, &points,
		"SELECT * FROM trajectory_points WHERE trajectory_id = $1 ORDER BY timestamp ASC",
		trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("get trajectory points: %w", err)
	}
	return points, nil
}

// GetStats 获取轨迹统计信息
func (r *TrajectoryRepository) GetStats(ctx context.Context, trajectoryID string) (*models.TrajectoryStats, error) {
	var stats models.TrajectoryStats

	err := r.db.GetContext(ctx, &stats.TotalDistance,
		"SELECT COALESCE(distance_km, 0) FROM trajectories WHERE id = $1", trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("get distance: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.TotalDuration,
		"SELECT COALESCE(duration_minutes, 0) FROM trajectories WHERE id = $1", trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("get duration: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.TotalPoints,
		"SELECT COUNT(*) FROM trajectory_points WHERE trajectory_id = $1", trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("count points: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.AvgSpeed,
		"SELECT COALESCE(AVG(speed), 0) FROM trajectory_points WHERE trajectory_id = $1 AND speed IS NOT NULL",
		trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("avg speed: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.MaxSpeed,
		"SELECT COALESCE(MAX(speed), 0) FROM trajectory_points WHERE trajectory_id = $1",
		trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("max speed: %w", err)
	}

	return &stats, nil
}

// GetStatsByJourneyID 按行程 ID 获取轨迹统计
func (r *TrajectoryRepository) GetStatsByJourneyID(ctx context.Context, journeyID string) (*models.TrajectoryStats, error) {
	traj, err := r.GetByJourneyID(ctx, journeyID)
	if err != nil {
		return nil, err
	}
	return r.GetStats(ctx, traj.ID)
}

// Update 更新轨迹信息
func (r *TrajectoryRepository) Update(ctx context.Context, t *models.Trajectory) error {
	query := `UPDATE trajectories SET
		title = $1, description = $2, end_time = $3, distance_km = $4,
		duration_minutes = $5, status = $6, updated_at = CURRENT_TIMESTAMP
		WHERE id = $7`
	_, err := r.db.ExecContext(ctx, query,
		t.Title, t.Description, t.EndTime, t.DistanceKm,
		t.DurationMinutes, t.Status, t.ID)
	if err != nil {
		return fmt.Errorf("update trajectory: %w", err)
	}
	return nil
}

// CountList 统计用户轨迹总数
func (r *TrajectoryRepository) CountList(ctx context.Context, userID string) (int64, error) {
	var total int64
	err := r.db.GetContext(ctx, &total,
		"SELECT COUNT(*) FROM trajectories WHERE user_id = $1", userID)
	if err != nil {
		return 0, fmt.Errorf("count trajectories: %w", err)
	}
	return total, nil
}

// GetList 获取用户轨迹列表（分页）
func (r *TrajectoryRepository) GetList(ctx context.Context, userID string, page, size int) ([]models.Trajectory, error) {
	offset := (page - 1) * size
	query := `SELECT id, user_id, journey_id, title, description, start_time, end_time,
	       distance_km, duration_minutes, status, sport_type, is_background,
	       device_info, created_at, updated_at
	       FROM trajectories WHERE user_id = $1
	       ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	var trajectories []models.Trajectory
	err := r.db.SelectContext(ctx, &trajectories, query, userID, size, offset)
	if err != nil {
		return nil, fmt.Errorf("list trajectories: %w", err)
	}
	return trajectories, nil
}

// GetActiveByUserID 获取用户当前活跃的轨迹（status IN ('raw','processing')）
func (r *TrajectoryRepository) GetActiveByUserID(ctx context.Context, userID string) (*models.Trajectory, error) {
	var t models.Trajectory
	err := r.db.GetContext(ctx, &t,
		`SELECT id, user_id, journey_id, title, description, start_time, end_time,
		       distance_km, duration_minutes, status, sport_type, is_background,
		       device_info, created_at, updated_at
		 FROM trajectories
		 WHERE user_id = $1 AND status IN ('raw','processing')
		 ORDER BY created_at DESC LIMIT 1`, userID)
	if err != nil {
		return nil, fmt.Errorf("get active trajectory: %w", err)
	}
	return &t, nil
}

// CountListByJourneyID 统计行程的轨迹总数
func (r *TrajectoryRepository) CountListByJourneyID(ctx context.Context, journeyID string) (int64, error) {
	var total int64
	err := r.db.GetContext(ctx, &total,
		"SELECT COUNT(*) FROM trajectories WHERE journey_id = $1", journeyID)
	if err != nil {
		return 0, fmt.Errorf("count trajectories by journey: %w", err)
	}
	return total, nil
}

// GetListByJourneyID 按行程 ID 获取轨迹列表（分页）
func (r *TrajectoryRepository) GetListByJourneyID(ctx context.Context, journeyID string, page, size int) ([]models.Trajectory, error) {
	offset := (page - 1) * size
	query := `SELECT id, user_id, journey_id, title, description, start_time, end_time,
	       distance_km, duration_minutes, status, sport_type, is_background,
	       device_info, created_at, updated_at
	       FROM trajectories WHERE journey_id = $1
	       ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	var trajectories []models.Trajectory
	err := r.db.SelectContext(ctx, &trajectories, query, journeyID, size, offset)
	if err != nil {
		return nil, fmt.Errorf("list trajectories by journey: %w", err)
	}
	return trajectories, nil
}

// --- 轨迹点 ---

// BatchInsertPoints 批量插入轨迹点（单条 SQL，高性能）
func (r *TrajectoryRepository) BatchInsertPoints(ctx context.Context, trajectoryID string, points []models.TrajectoryPoint) error {
	if len(points) == 0 {
		return nil
	}

	query := `INSERT INTO trajectory_points (
		id, trajectory_id, latitude, longitude, altitude, speed,
		accuracy, bearing, timestamp, batch_id, uploaded_at, created_at
	) VALUES `

	values := make([]interface{}, 0, len(points)*12)
	placeholders := make([]string, 0, len(points))

	for i, p := range points {
		offset := i * 12
		placeholders = append(placeholders, fmt.Sprintf(
			"($%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d, $%d)",
			offset+1, offset+2, offset+3, offset+4, offset+5, offset+6,
			offset+7, offset+8, offset+9, offset+10, offset+11, offset+12,
		))
		values = append(values,
			p.ID, p.TrajectoryID, p.Latitude, p.Longitude,
			p.Altitude, p.Speed, p.Accuracy, p.Bearing,
			p.Timestamp, p.BatchID, p.CreatedAt, p.CreatedAt,
		)
	}

	query += fmt.Sprintf("%s ON CONFLICT (trajectory_id, timestamp) DO NOTHING", strings.Join(placeholders, ", "))

	_, err := r.db.ExecContext(ctx, query, values...)
	if err != nil {
		return fmt.Errorf("batch insert points: %w", err)
	}
	return nil
}

// GetPoints 获取轨迹的所有轨迹点
func (r *TrajectoryRepository) GetPoints(ctx context.Context, trajectoryID string) ([]models.TrajectoryPoint, error) {
	var points []models.TrajectoryPoint
	err := r.db.SelectContext(ctx, &points,
		"SELECT * FROM trajectory_points WHERE trajectory_id = $1 ORDER BY timestamp ASC",
		trajectoryID)
	if err != nil {
		return nil, fmt.Errorf("get points: %w", err)
	}
	return points, nil
}

// GetPointsByTimeRange 按时间范围获取轨迹点
func (r *TrajectoryRepository) GetPointsByTimeRange(ctx context.Context, trajectoryID string, start, end time.Time) ([]models.TrajectoryPoint, error) {
	var points []models.TrajectoryPoint
	err := r.db.SelectContext(ctx, &points,
		`SELECT * FROM trajectory_points
		 WHERE trajectory_id = $1 AND timestamp >= $2 AND timestamp <= $3
		 ORDER BY timestamp ASC`,
		trajectoryID, start, end)
	if err != nil {
		return nil, fmt.Errorf("get points by time range: %w", err)
	}
	return points, nil
}

// DeletePoints 删除轨迹的所有轨迹点
func (r *TrajectoryRepository) DeletePoints(ctx context.Context, trajectoryID string) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM trajectory_points WHERE trajectory_id = $1", trajectoryID)
	if err != nil {
		return fmt.Errorf("delete points: %w", err)
	}
	return nil
}

// CountPoints 统计轨迹点数量
func (r *TrajectoryRepository) CountPoints(ctx context.Context, trajectoryID string) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM trajectory_points WHERE trajectory_id = $1", trajectoryID)
	if err != nil {
		return 0, fmt.Errorf("count points: %w", err)
	}
	return count, nil
}

// --- 行程使用统计 ---

// GetJourneyStatsByDateRange 按日期范围统计行程（后续完善）
func (r *TrajectoryRepository) GetJourneyStatsByDateRange(ctx context.Context, userID string, start, end time.Time) (interface{}, error) {
	return nil, nil
}
