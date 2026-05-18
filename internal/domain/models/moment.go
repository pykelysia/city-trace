package models

import "time"

// MomentType 瞬间类型：text / image / audio / location
type MomentType string

const (
	MomentTypeText     MomentType = "text"
	MomentTypeImage    MomentType = "image"
	MomentTypeAudio    MomentType = "audio"
	MomentTypeLocation MomentType = "location"
)

// MomentLocation 瞬间的经纬度和地点名称（API 响应结构）
type MomentLocation struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
	Name string  `json:"name"`
}

// Moment 瞬间 DB 模型，严格对齐 init.sql moments 表
type Moment struct {
	ID          string                 `json:"momentId" db:"id"`
	JourneyID   string                 `json:"journeyId" db:"journey_id"`
	Type        MomentType             `json:"type" db:"type"`
	Title       *string                `json:"title,omitempty" db:"title"`
	RecordedAt  time.Time              `json:"recordedAt" db:"recorded_at"`
	PoiName     *string                `json:"poiName,omitempty" db:"poi_name"`
	Latitude    *float64               `json:"lat,omitempty" db:"latitude"`
	Longitude   *float64               `json:"lon,omitempty" db:"longitude"`
	ContentText *string                `json:"content,omitempty" db:"content_text"`
	MediaURL    *string                `json:"media,omitempty" db:"media_url"`
	AIAnalysis  map[string]interface{} `json:"aiAnalysis,omitempty" db:"ai_analysis"`
	CreatedAt   time.Time              `json:"createdAt" db:"created_at"`
}

// MomentInfo 瞬间详情 API 响应
type MomentInfo struct {
	MomentID   string         `json:"momentId"`
	JourneyID  string         `json:"journeyId"`
	Type       MomentType     `json:"type"`
	Title      *string        `json:"title,omitempty"`
	RecordedAt time.Time      `json:"recordedAt"`
	Location   MomentLocation `json:"location"`
	Content    *string        `json:"content,omitempty"`
	Media      *string        `json:"media,omitempty"`
}

// CreateMomentRequest multipart/form-data 创建请求
type CreateMomentRequest struct {
	JourneyID string     `form:"journeyId" binding:"required"`
	Type      MomentType `form:"type" binding:"required,oneof=text image audio location"`
	Title     string     `form:"title"`
	Lat       string     `form:"lat"`
	Lon       string     `form:"lon"`
	Location  string     `form:"location"`
	Context   string     `form:"context"`
}

// UpdateMomentRequest 更新瞬间请求（字段可选）
type UpdateMomentRequest struct {
	Title    string `form:"title"`
	Location string `form:"location"`
	Context  string `form:"context"`
}

// MediaURLString 安全获取媒体 URL，nil 时返回空串
func (m *Moment) MediaURLString() string {
	if m.MediaURL != nil {
		return *m.MediaURL
	}
	return ""
}

// PoiNameString 安全获取地点名称，nil 时返回空串
func (m *Moment) PoiNameString() string {
	if m.PoiName != nil {
		return *m.PoiName
	}
	return ""
}

// ContentTextString 安全获取文本内容，nil 时返回空串
func (m *Moment) ContentTextString() string {
	if m.ContentText != nil {
		return *m.ContentText
	}
	return ""
}

func (m *Moment) ToInfo() MomentInfo {
	info := MomentInfo{
		MomentID:   m.ID,
		JourneyID:  m.JourneyID,
		Type:       m.Type,
		Title:      m.Title,
		RecordedAt: m.RecordedAt,
		Content:    m.ContentText,
		Media:      m.MediaURL,
	}
	if m.Latitude != nil || m.Longitude != nil || m.PoiName != nil {
		loc := MomentLocation{}
		if m.Latitude != nil {
			loc.Lat = *m.Latitude
		}
		if m.Longitude != nil {
			loc.Lon = *m.Longitude
		}
		if m.PoiName != nil {
			loc.Name = *m.PoiName
		}
		info.Location = loc
	}
	return info
}
