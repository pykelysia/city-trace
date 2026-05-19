package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"

	"github.com/lib/pq"
)

// JSONMap 支持 jsonb 字段的数据库扫描与存储
type JSONMap map[string]interface{}

// Scan 实现 sql.Scanner 接口，用于从 jsonb 列扫描
func (m *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*m = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("type assertion to []byte failed")
	}
	return json.Unmarshal(bytes, m)
}

// Value 实现 driver.Valuer 接口，用于写入 jsonb 列
func (m *JSONMap) Value() (driver.Value, error) {
	if m == nil || *m == nil {
		return nil, nil
	}
	return json.Marshal(*m)
}

// Story AI 生成的游记，对齐 init.sql generated_stories 表
type Story struct {
	ID                  string           `json:"id" db:"id"`
	JourneyID           string           `json:"journeyId" db:"journey_id"`
	AITaskID            *string          `json:"aiTaskId,omitempty" db:"ai_task_id"`
	Title               string           `json:"title" db:"title"`
	Body                string           `json:"body" db:"body"`
	Hashtags            pq.StringArray   `json:"hashtags,omitempty" db:"hashtags"`
	ImageSuggestions    *json.RawMessage `json:"imageSuggestions,omitempty" db:"image_suggestions"`
	Style               string           `json:"style" db:"style"`
	Language            string           `json:"language" db:"language"`
	WordCount           int              `json:"wordCount" db:"word_count"`
	ReadingTimeMinutes  int              `json:"readingTimeMinutes" db:"reading_time_minutes"`
	QualityScore        float64          `json:"qualityScore" db:"quality_score"`
	IsPublished         bool             `json:"isPublished" db:"is_published"`
	CreatedAt           time.Time        `json:"createdAt" db:"created_at"`
	UpdatedAt           time.Time        `json:"updatedAt" db:"updated_at"`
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

// GeneratedStory AI 生成的完整游记模型，与 generated_stories 表对齐
type GeneratedStory struct {
	ID               string        `json:"id" db:"id"`
	JourneyID        string        `json:"journeyId" db:"journey_id"`
	AITaskID         *string       `json:"aiTaskId,omitempty" db:"ai_task_id"`
	Title            string        `json:"title" db:"title"`
	Body             string        `json:"body" db:"body"`
	Hashtags         pq.StringArray `json:"hashtags" db:"hashtags"`
	ImageSuggestions *JSONMap      `json:"imageSuggestions,omitempty" db:"image_suggestions"`
	Style            string        `json:"style" db:"style"`
	Language         string        `json:"language" db:"language"`
	WordCount        int           `json:"wordCount" db:"word_count"`
	ReadingTimeMin   int           `json:"readingTimeMin" db:"reading_time_minutes"`
	QualityScore     float64       `json:"qualityScore" db:"quality_score"`
	IsPublished      bool          `json:"isPublished" db:"is_published"`
	CreatedAt        time.Time     `json:"createdAt" db:"created_at"`
	UpdatedAt        time.Time     `json:"updatedAt" db:"updated_at"`
}

// StoryDetail 游记详情，包含关联的瞬间
type StoryDetail struct {
	GeneratedStory
	Moments []Moment `json:"moments,omitempty"`
}

// StoryListResponse 游记列表响应
type StoryListResponse struct {
	Stories []GeneratedStory `json:"stories"`
	Total   int              `json:"total"`
	Page    int              `json:"page"`
	Size    int              `json:"size"`
	HasMore bool             `json:"has_more"`
}

// StoryStatistics 游记统计信息
type StoryStatistics struct {
	TotalStories  int `json:"totalStories"`
	TotalJourneys int `json:"totalJourneys"`
	AvgLength     int `json:"avgLength"`
}
