package models

import (
	"encoding/json"
	"time"

	"github.com/lib/pq"
)

// Story AI 生成的游记，对齐 init.sql generated_stories 表
type Story struct {
	ID                  string                 `json:"id" db:"id"`
	JourneyID           string                 `json:"journeyId" db:"journey_id"`
	AITaskID            *string                `json:"aiTaskId,omitempty" db:"ai_task_id"`
	Title               string                 `json:"title" db:"title"`
	Body                string                 `json:"body" db:"body"`
	Hashtags            pq.StringArray         `json:"hashtags,omitempty" db:"hashtags"`
	ImageSuggestions    *json.RawMessage       `json:"imageSuggestions,omitempty" db:"image_suggestions"`
	Style               string                 `json:"style" db:"style"`
	Language            string                 `json:"language" db:"language"`
	WordCount           int                    `json:"wordCount" db:"word_count"`
	ReadingTimeMinutes  int                    `json:"readingTimeMinutes" db:"reading_time_minutes"`
	QualityScore        float64                `json:"qualityScore" db:"quality_score"`
	IsPublished         bool                   `json:"isPublished" db:"is_published"`
	CreatedAt           time.Time              `json:"createdAt" db:"created_at"`
	UpdatedAt           time.Time              `json:"updatedAt" db:"updated_at"`
}

// StoryInfo 游记详情/列表项
type StoryInfo struct {
	StoryID    string    `json:"storyId"`
	JourneyID  string    `json:"journeyId"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Hashtags   []string  `json:"hashtags,omitempty"`
	Style      string    `json:"style"`
	CreatedAt  time.Time `json:"createdAt"`
}
