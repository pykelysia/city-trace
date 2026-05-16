package models

import "time"

// MomentType 瞬间类型：文本 / 标记点 / 图像 / 声音
type MomentType string

const (
	MomentTypeText     MomentType = "text"
	MomentTypeMark     MomentType = "markpoint"
	MomentTypeImage    MomentType = "image"
	MomentTypeAudio    MomentType = "audio"
)

// MomentLocation 瞬间的经纬度和地点名称
type MomentLocation struct {
	Lat  string `json:"lat"`
	Lon  string `json:"lon"`
	Name string `json:"name"`
}

// Moment 瞬间 DB 模型
type Moment struct {
	ID               string         `json:"momentId" db:"moment_id"`
	JourneyID        string         `json:"journeyId" db:"journey_id"`
	Time             time.Time      `json:"time" db:"moment_time"`
	Type             MomentType     `json:"type" db:"type"`
	Title            *string        `json:"title,omitempty" db:"title"`
	Lat              string         `json:"-" db:"lat"`
	Lon              string         `json:"-" db:"lon"`
	LocationName     *string        `json:"-" db:"location_name"`
	Context          *string        `json:"context,omitempty" db:"context"`
	MediaURL         *string        `json:"media,omitempty" db:"media_url"`
	MediaDescription *string        `json:"mediaDescription,omitempty" db:"media_description"`
	Tags             []string       `json:"tags,omitempty" db:"tags"`
	AIAnalysis       *string        `json:"-" db:"ai_analysis"`
}

// MomentInfo 瞬间详情 API 响应
type MomentInfo struct {
	MomentID         string         `json:"momentId"`
	JourneyID        string         `json:"journeyId"`
	Time             time.Time      `json:"time"`
	Type             MomentType     `json:"type"`
	Title            *string        `json:"title,omitempty"`
	Location         MomentLocation `json:"location"`
	Context          *string        `json:"context,omitempty"`
	Media            *string        `json:"media,omitempty"`
	MediaDescription *string        `json:"mediaDescription,omitempty"`
	Tags             []string       `json:"tags,omitempty"`
}

// CreateMomentRequest multipart/form-data 创建请求
type CreateMomentRequest struct {
	JourneyID string     `form:"journeyId" binding:"required"`
	Type      MomentType `form:"type" binding:"required,oneof=text markpoint image audio"`
	Title     string     `form:"title"`
	Lat       string     `form:"lat" binding:"required"`
	Lon       string     `form:"lon" binding:"required"`
	Location  string     `form:"location"`
	Context   string     `form:"context"`
}

// UpdateMomentRequest 更新瞬间请求（字段可选）
type UpdateMomentRequest struct {
	Title            string `form:"title"`
	Location         string `form:"location"`
	Context          string `form:"context"`
	MediaDescription string `form:"mediaDescription"`
	Tags             string `form:"tags"`
}

func (m *Moment) ToInfo() MomentInfo {
	info := MomentInfo{
		MomentID:         m.ID,
		JourneyID:        m.JourneyID,
		Time:             m.Time,
		Type:             m.Type,
		Title:            m.Title,
		Context:          m.Context,
		Media:            m.MediaURL,
		MediaDescription: m.MediaDescription,
		Tags:             m.Tags,
	}
	if m.Lat != "" || m.Lon != "" || m.LocationName != nil {
		info.Location = MomentLocation{
			Lat:  m.Lat,
			Lon:  m.Lon,
			Name: "",
		}
		if m.LocationName != nil {
			info.Location.Name = *m.LocationName
		}
	}
	return info
}
