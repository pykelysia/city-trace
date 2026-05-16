package models

import (
	"encoding/json"
	"time"
)

// SportType 运动类型枚举
type SportType string

const (
	SportTypeRunning SportType = "RUNNING"
	SportTypeCycling SportType = "CYCLING"
	SportTypeWalking SportType = "WALKING"
	SportTypeHiking  SportType = "HIKING"
	SportTypeDriving SportType = "DRIVING"
	SportTypeOther   SportType = "OTHER"
)

// TrajectoryStatus 轨迹处理状态
type TrajectoryStatus string

const (
	TrajectoryRaw       TrajectoryStatus = "raw"
	TrajectoryProcessing TrajectoryStatus = "processing"
	TrajectoryProcessed  TrajectoryStatus = "processed"
	TrajectoryCompleted  TrajectoryStatus = "completed"
	TrajectoryFailed     TrajectoryStatus = "failed"
)

// Trajectory 轨迹主表模型，对齐 init.sql trajectories 表
type Trajectory struct {
	ID              string             `json:"id" db:"id"`
	UserID          string             `json:"userId" db:"user_id"`
	JourneyID       *string            `json:"journeyId,omitempty" db:"journey_id"`
	Title           string             `json:"title" db:"title"`
	Description     *string            `json:"description,omitempty" db:"description"`
	StartTime       time.Time          `json:"startTime" db:"start_time"`
	EndTime         *time.Time         `json:"endTime,omitempty" db:"end_time"`
	DistanceKm      *float64           `json:"distanceKm,omitempty" db:"distance_km"`
	DurationMinutes *int               `json:"durationMinutes,omitempty" db:"duration_minutes"`
	Status          TrajectoryStatus   `json:"status" db:"status"`
	SportType       SportType          `json:"sportType" db:"sport_type"`
	IsBackground    bool               `json:"isBackground" db:"is_background"`
	DeviceInfo      *json.RawMessage   `json:"deviceInfo,omitempty" db:"device_info"`
	CreatedAt       time.Time          `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time          `json:"updatedAt" db:"updated_at"`
}

// TrajectoryPoint 轨迹点模型，对齐 init.sql trajectory_points 表
type TrajectoryPoint struct {
	ID           string    `json:"id" db:"id"`
	TrajectoryID string    `json:"trajectoryId" db:"trajectory_id"`
	Latitude     float64   `json:"lat" db:"latitude"`
	Longitude    float64   `json:"lon" db:"longitude"`
	Altitude     *float64  `json:"altitude,omitempty" db:"altitude"`
	Speed        *float64  `json:"speed,omitempty" db:"speed"`
	Accuracy     *float64  `json:"accuracy,omitempty" db:"accuracy"`
	Bearing      *float64  `json:"bearing,omitempty" db:"bearing"`
	Timestamp    time.Time `json:"timestamp" db:"timestamp"`
	BatchID      *string   `json:"batchId,omitempty" db:"batch_id"`
	UploadedAt   time.Time `json:"uploadedAt" db:"uploaded_at"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
}

// TrajectoryStats 轨迹统计结果
type TrajectoryStats struct {
	TotalDistance   float64 `json:"totalDistance"`
	TotalDuration   float64 `json:"totalDuration"`
	AvgSpeed        float64 `json:"avgSpeed"`
	MaxSpeed        float64 `json:"maxSpeed"`
	TotalPoints     int     `json:"totalPoints"`
	StopCount       int     `json:"stopCount"`
}
