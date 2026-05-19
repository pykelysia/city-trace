package models

import "time"

// JourneyStatus 行程状态：ongoing（进行中）/ ended（已结束）
type JourneyStatus string

const (
	JourneyStatusOngoing JourneyStatus = "ongoing"
	JourneyStatusEnded   JourneyStatus = "ended"
)

// Journey 行程 DB 模型，对齐 init.sql journeys 表
type Journey struct {
	ID              string            `json:"journeyId" db:"id"`
	UserID          string            `json:"-" db:"user_id"`
	FolderID        *string           `json:"folderId,omitempty" db:"folder_id"`
	Title           string            `json:"title" db:"title"`
	Description     *string           `json:"description,omitempty" db:"description"`
	CoverURL        *string           `json:"cover,omitempty" db:"cover_url"`
	Status          JourneyStatus     `json:"status" db:"status"`
	StartTime       *time.Time        `json:"startTime,omitempty" db:"start_time"`
	EndTime         *time.Time        `json:"endTime,omitempty" db:"end_time"`
	StartLatitude   *float64          `json:"startLat,omitempty" db:"start_latitude"`
	StartLongitude  *float64          `json:"startLon,omitempty" db:"start_longitude"`
	EndLatitude     *float64          `json:"endLat,omitempty" db:"end_latitude"`
	EndLongitude    *float64          `json:"endLon,omitempty" db:"end_longitude"`
	RouteLine       *string           `json:"routeLine,omitempty" db:"route_line"`          // WKT 格式 LineString
	AISummary       map[string]interface{} `json:"aiSummary,omitempty" db:"ai_summary"`     // JSONB
	CreatedAt       time.Time         `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time         `json:"updatedAt" db:"updated_at"`
}

// JourneyInfo 行程列表/概要信息
type JourneyInfo struct {
	JourneyID   string        `json:"journeyId"`
	Title       string        `json:"title"`
	Description *string       `json:"description,omitempty"`
	Cover       *string       `json:"cover,omitempty"`
	Status      JourneyStatus `json:"status"`
	StartTime   *time.Time    `json:"startTime,omitempty"`
	EndTime     *time.Time    `json:"endTime,omitempty"`
	FolderID    *string       `json:"folderId,omitempty"`
}

// JourneyDetail 行程详情（含关联瞬间 ID 列表和轨迹 ID 列表）
type JourneyDetail struct {
	JourneyInfo
	Moments      []string `json:"moments"`
	Trajectories []string `json:"trajectories,omitempty"`
}

// JourneyListResponse 行程列表分页响应
type JourneyListResponse struct {
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Size  int           `json:"size"`
	List  []JourneyInfo `json:"list"`
}

// EndJourneyResponse 结束行程响应
type EndJourneyResponse struct {
	JourneyID string        `json:"journeyId"`
	Status    JourneyStatus `json:"status"`
	StartTime *time.Time    `json:"startTime"`
	EndTime   time.Time     `json:"endTime"`
}

func (j *Journey) ToInfo() JourneyInfo {
	return JourneyInfo{
		JourneyID:   j.ID,
		Title:       j.Title,
		Description: j.Description,
		Cover:       j.CoverURL,
		Status:      j.Status,
		StartTime:   j.StartTime,
		EndTime:     j.EndTime,
		FolderID:    j.FolderID,
	}
}
