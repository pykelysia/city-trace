package service

import (
	"context"
	"fmt"
	"mime/multipart"

	"city-trace/internal/domain/models"
)

// MomentService 瞬间管理模块服务接口
type MomentService interface {
	Create(ctx context.Context, userID string, req *CreateMomentRequest) (*MomentDetail, error)
	GetByID(ctx context.Context, userID, momentID string) (*MomentDetail, error)
	GetListByJourney(ctx context.Context, userID, journeyID string, page, size int) (*MomentListResponse, error)
	GetPresignedURL(ctx context.Context, userID, fileID string) (string, error)
	Update(ctx context.Context, userID, momentID string, req *UpdateMomentRequest) (*MomentDetail, error)
	Delete(ctx context.Context, userID, momentID string) error
}

// CreateMomentRequest multipart/form-data 创建瞬间请求
type CreateMomentRequest struct {
	JourneyID string                `form:"journeyId" binding:"required"`
	Type      string                `form:"type" binding:"required,oneof=text image audio location markpoint"`
	Title     string                `form:"title"`
	Lat       string                `form:"lat" binding:"required"`
	Lon       string                `form:"lon" binding:"required"`
	Location  string                `form:"location"`
	Context   string                `form:"context"`
	Media     *multipart.FileHeader `form:"media"`
}

// UpdateMomentRequest multipart/form-data 更新瞬间请求
type UpdateMomentRequest struct {
	Title            string                `form:"title"`
	Location         string                `form:"location"`
	Context          string                `form:"context"`
	Media            *multipart.FileHeader `form:"media"`
	MediaDescription string                `form:"mediaDescription"`
	Tags             string                `form:"tags"`
}

// MomentDetail 瞬间详情 API 响应（严格对齐 OpenAPI MomentInfo Schema）
type MomentDetail struct {
	MomentID         string               `json:"momentId"`
	JourneyID        string               `json:"journeyId"`
	Time             string               `json:"time"`
	Type             string               `json:"type"`
	Title            *string              `json:"title"`
	Location         MomentLocationOutput `json:"location"`
	Context          *string              `json:"context"`
	Media            *string              `json:"media"`
	MediaDescription *string              `json:"mediaDescription"`
	Tags             []string             `json:"tags"`
}

// MomentListResponse 瞬间列表响应
type MomentListResponse struct {
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Size  int            `json:"size"`
	List  []*MomentDetail `json:"list"`
}

// MomentLocationOutput 位置信息（OpenAPI 中 lat/lon 为 string）
type MomentLocationOutput struct {
	Lat  string  `json:"lat"`
	Lon  string  `json:"lon"`
	Name *string `json:"name"`
}

// toMomentDetail 将领域模型转换为 API 响应
func toMomentDetail(m *models.Moment) *MomentDetail {
	d := &MomentDetail{
		MomentID:  m.ID,
		JourneyID: m.JourneyID,
		Time:      m.RecordedAt.Format("2006-01-02T15:04:05Z07:00"),
		Type:      string(m.Type),
		Title:     m.Title,
		Context:   m.ContentText,
		Media:     m.MediaURL,
	}

	loc := MomentLocationOutput{}
	if m.Latitude != nil {
		loc.Lat = formatFloat(*m.Latitude)
	}
	if m.Longitude != nil {
		loc.Lon = formatFloat(*m.Longitude)
	}
	if m.PoiName != nil {
		loc.Name = m.PoiName
	}
	d.Location = loc

	// 从 AIAnalysis JSONB 中提取 tags
	if m.AIAnalysis != nil {
		if desc, ok := m.AIAnalysis["description"].(string); ok && desc != "" {
			d.MediaDescription = &desc
		}
		if tagsRaw, ok := m.AIAnalysis["tags"]; ok {
			switch v := tagsRaw.(type) {
			case []interface{}:
				for _, t := range v {
					if s, ok := t.(string); ok {
						d.Tags = append(d.Tags, s)
					}
				}
			case []string:
				d.Tags = v
			}
		}
	}
	if d.Tags == nil {
		d.Tags = []string{}
	}

	return d
}

// formatFloat 将 float64 格式化为保留 6 位小数的字符串
func formatFloat(v float64) string {
	if v == float64(int64(v)) {
		return fmt.Sprintf("%.1f", v)
	}
	s := fmt.Sprintf("%.6f", v)
	// 去除末尾多余的 0
	for len(s) > 1 && s[len(s)-1] == '0' {
		s = s[:len(s)-1]
	}
	if s[len(s)-1] == '.' {
		s = s[:len(s)-1]
	}
	return s
}
