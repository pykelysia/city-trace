package service

import (
	"context"
)

// --- DTOs ---

// GeoLocation 位置信息（对齐 OpenAPI GeoLocation schema）
type GeoLocation struct {
	Country  string             `json:"country"`
	Province string             `json:"province"`
	City     string             `json:"city"`
	District string             `json:"district"`
	Name     string             `json:"name"`
	Address  string             `json:"address"`
	Location GeoCoordinate      `json:"location"`
	AdCode   string             `json:"adCode,omitempty"`
}

// GeoCoordinate 经纬度坐标
type GeoCoordinate struct {
	Lat string `json:"lat"`
	Lon string `json:"lon"`
}

// GeocodingResult 地理编码结果
type GeocodingResult struct {
	Location    GeoCoordinate `json:"location"`
	Address     string        `json:"address"`
	Province    string        `json:"province"`
	City        string        `json:"city"`
	District    string        `json:"district"`
	AdCode      string        `json:"adCode"`
	Country     string        `json:"country"`
	Level       string        `json:"level"`
}

// ReverseGeocodingResult 逆地理编码结果
type ReverseGeocodingResult struct {
	Address         string      `json:"address"`
	FormattedAddress string     `json:"formattedAddress"`
	Province        string      `json:"province"`
	City            string      `json:"city"`
	District        string      `json:"district"`
	Township        string      `json:"township"`
	Neighborhood    string      `json:"neighborhood"`
	Street          string      `json:"street"`
	AdCode          string      `json:"adCode"`
	Country         string      `json:"country"`
	Location        GeoCoordinate `json:"location"`
	AoiName         string      `json:"aoiName,omitempty"`
}

// DirectionStep 路径规划中的一步
type DirectionStep struct {
	Instruction string  `json:"instruction"`
	Distance    float64 `json:"distance"`
	Duration    float64 `json:"duration"`
	Road        string  `json:"road,omitempty"`
	Orientation string  `json:"orientation,omitempty"`
	Action      string  `json:"action,omitempty"`
	Polyline    string  `json:"polyline,omitempty"`
}

// DirectionResult 路径规划结果
type DirectionResult struct {
	TotalDistance float64         `json:"totalDistance"`
	TotalDuration float64         `json:"totalDuration"`
	Steps         []DirectionStep `json:"steps"`
	Polyline      string          `json:"polyline,omitempty"`
	Toll          float64         `json:"toll,omitempty"`
}

// PlaceSearchResult 地点搜索结果
type PlaceSearchResult struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Address     string        `json:"address"`
	Location    GeoCoordinate `json:"location"`
	Type        string        `json:"type"`
	Tel         string        `json:"tel,omitempty"`
	Distance    string        `json:"distance,omitempty"`
	Rating      string        `json:"rating,omitempty"`
	AdCode      string        `json:"adCode"`
	Province    string        `json:"province"`
	City        string        `json:"city"`
	District    string        `json:"district"`
}

// PlaceSearchListResponse 地点搜索分页响应
type PlaceSearchListResponse struct {
	Total  int                 `json:"total"`
	Page   int                 `json:"page"`
	Size   int                 `json:"size"`
	List   []PlaceSearchResult `json:"list"`
}

// DistanceResult 距离计算结果
type DistanceResult struct {
	DistanceMeters float64 `json:"distanceMeters"`
	DistanceKm     float64 `json:"distanceKm"`
}

// GeocodingService 地理编码/逆地理编码服务接口
type GeocodingService interface {
	// Geocode 地理编码：地址 → 经纬度
	Geocode(ctx context.Context, address, city string) (*GeocodingResult, error)
	// ReverseGeocode 逆地理编码：经纬度 → 地址信息
	ReverseGeocode(ctx context.Context, lat, lon string) (*ReverseGeocodingResult, error)
	// Direction 路径规划（驾车）
	Direction(ctx context.Context, origin, destination string) (*DirectionResult, error)
	// PlaceSearch 地点搜索
	PlaceSearch(ctx context.Context, keywords string, page, size int) (*PlaceSearchListResponse, error)
	// CalculateDistance 计算两点间直线距离（Haversine）
	CalculateDistance(ctx context.Context, lat1, lng1, lat2, lng2 float64) (*DistanceResult, error)
}
