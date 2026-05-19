package models

import (
	"time"

	"city-trace/internal/domain/value_objects"
)

// Hotspot 地理热点模型，用于附近推荐和分类浏览
type Hotspot struct {
	ID              string   `json:"id" db:"id"`
	Name            string   `json:"name" db:"name"`
	Description     string   `json:"description,omitempty" db:"description"`
	Lat             float64  `json:"lat" db:"lat"`
	Lon             float64  `json:"lon" db:"lon"`
	Category        string   `json:"category" db:"category"`
	PopularityScore float64  `json:"popularityScore" db:"popularity_score"`
	Rating          float64  `json:"rating,omitempty" db:"rating"`
	Tags            []string `json:"tags,omitempty" db:"tags"`
}

// GeoHotspot 完整地理热点（对应 geo_hotspots 表，使用 PostGIS 空间查询）
type GeoHotspot struct {
	ID              string                 `json:"id" db:"id"`
	Name            string                 `json:"name" db:"name"`
	Description     string                 `json:"description,omitempty" db:"description"`
	Location        *value_objects.Coordinates `json:"location" db:"-"` // 从 ST_X/ST_Y 手动构建
	RadiusMeters    int                    `json:"radius_meters" db:"radius_meters"`
	Category        string                 `json:"category" db:"category"`
	PopularityScore int                    `json:"popularity_score" db:"popularity_score"`
	Tags            []string               `json:"tags,omitempty" db:"tags"`
	Images          []string               `json:"images,omitempty" db:"images"`
	BusinessHours   string                 `json:"business_hours,omitempty" db:"business_hours"`
	ContactInfo     string                 `json:"contact_info,omitempty" db:"contact_info"`
	PriceRange      string                 `json:"price_range,omitempty" db:"price_range"`
	Rating          float64                `json:"rating,omitempty" db:"rating"`
	ReviewCount     int                    `json:"review_count,omitempty" db:"review_count"`
	CreatedAt       time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at" db:"updated_at"`
}

// IsWithinRadius 检查坐标是否在热点范围内
func (h *GeoHotspot) IsWithinRadius(coord *value_objects.Coordinates) bool {
	if h.Location == nil || coord == nil {
		return false
	}
	distance := h.Location.DistanceTo(coord)
	return distance <= float64(h.RadiusMeters)
}

// GetDistanceTo 计算到指定坐标的距离（米）
func (h *GeoHotspot) GetDistanceTo(coord *value_objects.Coordinates) float64 {
	if h.Location == nil || coord == nil {
		return -1
	}
	return h.Location.DistanceTo(coord)
}

// GetCategoryDisplayName 获取分类显示名称
func (h *GeoHotspot) GetCategoryDisplayName() string {
	categoryNames := map[string]string{
		"landmark":      "地标景点",
		"restaurant":    "餐厅美食",
		"shopping":      "购物场所",
		"entertainment": "娱乐休闲",
		"nature":        "自然风光",
		"hotel":         "住宿酒店",
		"transport":     "交通枢纽",
		"medical":       "医疗服务",
		"education":     "教育机构",
		"religious":     "宗教场所",
	}
	if name, exists := categoryNames[h.Category]; exists {
		return name
	}
	return h.Category
}

// GeoHotspotDetail 热点详情（包含额外信息）
type GeoHotspotDetail struct {
	GeoHotspot
}

// HotspotCategory 热点分类
type HotspotCategory struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// GeoStats 地理统计概览
type GeoStats struct {
	TotalHotspots  int     `json:"totalHotspots"`
	TotalCities    int     `json:"totalCities"`
	AvgRating      float64 `json:"avgRating"`
	MostPopular    string  `json:"mostPopular"`
}

// HotspotStats 热点统计
type HotspotStats struct {
	TotalCount    int64            `json:"total_count"`
	CategoryStats map[string]int64 `json:"category_stats"`
	PopularTags   []string         `json:"popular_tags"`
	AvgRating     float64          `json:"avg_rating"`
	TopRatedCount int64            `json:"top_rated_count"`
	LastUpdated   time.Time        `json:"last_updated"`
}

// NearbyHotspotRequest 附近热点查询参数
type NearbyHotspotRequest struct {
	Lat      float64 `json:"lat" form:"lat" binding:"required"`
	Lon      float64 `json:"lon" form:"lon" binding:"required"`
	RadiusKm float64 `json:"radius" form:"radius"`
	Limit    int     `json:"limit" form:"limit"`
}

// SearchHotspotRequest 热点搜索参数
type SearchHotspotRequest struct {
	Keyword string `json:"keyword" form:"keyword" binding:"required"`
	Limit   int    `json:"limit" form:"limit"`
}

// UserHotspotVisit 用户热点访问记录
type UserHotspotVisit struct {
	HotspotID          string    `json:"hotspot_id"`
	LastVisit          time.Time `json:"last_visit"`
	VisitCount         int       `json:"visit_count"`
	TotalScore         float64   `json:"total_score"`
	AvgDurationSeconds float64   `json:"avg_duration_seconds"`
}

// HotspotPopularity 热点流行度
type HotspotPopularity struct {
	HotspotID      string    `json:"hotspot_id"`
	UniqueVisitors int       `json:"unique_visitors"`
	TotalScore     float64   `json:"total_score"`
	AvgScore       float64   `json:"avg_score"`
	LastActivity   time.Time `json:"last_activity"`
}

// UserPreferences 用户偏好
type UserPreferences struct {
	PreferredCategory  string  `json:"preferred_category"`
	AvgPreferredRating float64 `json:"avg_preferred_rating"`
	VisitFrequency     float64 `json:"visit_frequency"`
	CategoryDiversity  float64 `json:"category_diversity"`
}

// HotspotScore 热点评分
type HotspotScore struct {
	HotspotID string  `json:"hotspot_id"`
	Score     float64 `json:"score"`
}
