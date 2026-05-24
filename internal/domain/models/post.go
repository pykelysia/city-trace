package models

import (
	"encoding/json"
	"time"
)

// Post 社区帖子 DB 模型，对齐 init.sql posts 表
type Post struct {
	ID               string          `json:"postId" db:"id"`
	UserID           string          `json:"-" db:"user_id"`
	JourneyID        *string         `json:"journeyId,omitempty" db:"journey_id"`
	Title            string          `json:"title" db:"title"`
	Caption          *string         `json:"caption,omitempty" db:"caption"`
	Images           json.RawMessage `json:"images" db:"images"`
	City             *string         `json:"city,omitempty" db:"city"`
	Tags             []string        `json:"tags" db:"tags"`
	RouteLine        *string         `json:"routeLine,omitempty" db:"route_line"` // WKT 格式
	MomentCount      int             `json:"momentCount" db:"moment_count"`
	DurationMinutes  int             `json:"durationMinutes" db:"duration_minutes"`
	MileageKm        float64         `json:"mileageKm" db:"mileage_km"`
	HighlightMoments json.RawMessage `json:"highlightMoments,omitempty" db:"highlight_moments"`
	ViewsCount       int             `json:"viewsCount" db:"views_count"`
	LikesCount       int             `json:"likesCount" db:"likes_count"`
	Status           string          `json:"status" db:"status"`
	CreatedAt        time.Time       `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time       `json:"updatedAt" db:"updated_at"`
}
