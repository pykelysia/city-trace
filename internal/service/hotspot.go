package service

import (
	"context"

	"city-trace/internal/domain/models"
)

// HotspotService 地理热点服务接口
type HotspotService interface {
	// GetNearbyHotspots 获取附近热点
	GetNearbyHotspots(ctx context.Context, lat, lon float64, radiusKm float64, limit int) ([]*models.GeoHotspot, error)
	// SearchHotspots 搜索热点
	SearchHotspots(ctx context.Context, keyword string, limit int) ([]*models.GeoHotspot, error)
	// GetHotspotByID 根据ID获取热点详情
	GetHotspotByID(ctx context.Context, id string) (*models.GeoHotspotDetail, error)
	// GetHotspotsByCategory 根据分类获取热点
	GetHotspotsByCategory(ctx context.Context, category string, limit int) ([]*models.GeoHotspot, error)
	// GetCategories 获取所有热点分类
	GetCategories(ctx context.Context) ([]*models.HotspotCategory, error)
	// GetHotspotStats 获取热点统计信息
	GetHotspotStats(ctx context.Context) (*models.HotspotStats, error)
	// GetPersonalizedRecommendations 获取个性化推荐
	GetPersonalizedRecommendations(ctx context.Context, userID string, limit int) ([]*models.GeoHotspot, error)

	// GetHotspotsByArea 根据边界框获取热点（空间查询）
	GetHotspotsByArea(ctx context.Context, minLat, maxLat, minLon, maxLon string) ([]*models.GeoHotspot, error)
	// GetRecommendedHotspots 获取个性化推荐（含位置）
	GetRecommendedHotspots(ctx context.Context, userID string, lat, lon string, limit int) ([]*models.GeoHotspot, error)
	// RecordVisit 记录用户访问热点
	RecordVisit(ctx context.Context, userID, hotspotID string) error
	// GetPopularHotspots 获取附近热门热点
	GetPopularHotspots(ctx context.Context, lat, lon string, radius float64, limit int) ([]*models.GeoHotspot, error)
}
