package models

import "time"

// Trajectory 轨迹元数据
type Trajectory struct {
	ID        string    `json:"id" db:"id"`
	UserID    string    `json:"userId" db:"user_id"`
	JourneyID string    `json:"journeyId" db:"journey_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

// TrajectoryPoint 轨迹点（GPS 坐标 + 传感器数据）
type TrajectoryPoint struct {
	Timestamp time.Time `json:"time"`
	Lat       float64   `json:"lat"`
	Lon       float64   `json:"lon"`
	Accuracy  *float64  `json:"accuracy,omitempty"`
	Speed     *float64  `json:"speed,omitempty"`
	Bearing   *float64  `json:"bearing,omitempty"`
	Altitude  *float64  `json:"altitude,omitempty"`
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
