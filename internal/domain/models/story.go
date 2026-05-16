package models

import "time"

// Story AI 生成的游记
type Story struct {
	ID        string    `json:"id" db:"id"`
	JourneyID string    `json:"journeyId" db:"journey_id"`
	Title     string    `json:"title" db:"title"`
	Body      string    `json:"body" db:"body"`
	Tags      []string  `json:"tags,omitempty" db:"tags"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

// StoryInfo 游记详情/列表项
type StoryInfo struct {
	StoryID   string    `json:"storyId"`
	JourneyID string    `json:"journeyId"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
}
