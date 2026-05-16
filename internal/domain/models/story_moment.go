package models

import "time"

// MomentUsageType 瞬间在游记中的使用类型
type MomentUsageType string

const (
	MomentUsageContent   MomentUsageType = "content"
	MomentUsageCover     MomentUsageType = "cover"
	MomentUsageHighlight MomentUsageType = "highlight"
)

// StoryMoment 游记-瞬间关联表模型，对齐 init.sql story_moments 表
type StoryMoment struct {
	ID         string          `json:"id" db:"id"`
	StoryID    string          `json:"storyId" db:"story_id"`
	MomentID   string          `json:"momentId" db:"moment_id"`
	Position   int             `json:"position" db:"position"`
	IsFeatured bool            `json:"isFeatured" db:"is_featured"`
	UsageType  MomentUsageType `json:"usageType" db:"usage_type"`
	CreatedAt  time.Time       `json:"createdAt" db:"created_at"`
}
