package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// HotspotRepository 地理热点数据访问层
type HotspotRepository struct {
	db *database.DB
}

func NewHotspotRepository(db *database.DB) *HotspotRepository {
	return &HotspotRepository{db: db}
}

// GetByID 按 ID 查询热点
func (r *HotspotRepository) GetByID(ctx context.Context, id string) (*models.Hotspot, error) {
	var h models.Hotspot
	err := r.db.GetContext(ctx, &h, "SELECT * FROM hotspots WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get hotspot: %w", err)
	}
	return &h, nil
}

// GetNearby 按距离查询附近热点（使用 PostGIS 空间查询）
func (r *HotspotRepository) GetNearby(ctx context.Context, lat, lng float64, radiusKm float64, limit, offset int) ([]models.Hotspot, int64, error) {
	var total int64
	err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM hotspots
		 WHERE ST_DWithin(
		     geom::geography,
		     ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
		     $3
		 )`, lng, lat, radiusKm*1000)
	if err != nil {
		return nil, 0, fmt.Errorf("count nearby hotspots: %w", err)
	}

	if total == 0 {
		return []models.Hotspot{}, 0, nil
	}

	var hotspots []models.Hotspot
	err = r.db.SelectContext(ctx, &hotspots,
		`SELECT id, name, description, lat, lon, category, popularity_score, rating, tags,
		        ST_Distance(
		            geom::geography,
		            ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography
		        ) AS distance
		 FROM hotspots
		 WHERE ST_DWithin(
		     geom::geography,
		     ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography,
		     $3
		 )
		 ORDER BY distance ASC
		 LIMIT $4 OFFSET $5`,
		lng, lat, radiusKm*1000, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get nearby hotspots: %w", err)
	}

	return hotspots, total, nil
}

// Search 按关键词搜索热点
func (r *HotspotRepository) Search(ctx context.Context, keyword string, limit, offset int) ([]models.Hotspot, int64, error) {
	var total int64
	err := r.db.GetContext(ctx, &total,
		`SELECT COUNT(*) FROM hotspots
		 WHERE name ILIKE $1 OR description ILIKE $1 OR tags::text ILIKE $1`,
		"%"+keyword+"%")
	if err != nil {
		return nil, 0, fmt.Errorf("count search hotspots: %w", err)
	}

	if total == 0 {
		return []models.Hotspot{}, 0, nil
	}

	var hotspots []models.Hotspot
	err = r.db.SelectContext(ctx, &hotspots,
		`SELECT id, name, description, lat, lon, category, popularity_score, rating, tags
		 FROM hotspots
		 WHERE name ILIKE $1 OR description ILIKE $1 OR tags::text ILIKE $1
		 ORDER BY popularity_score DESC
		 LIMIT $2 OFFSET $3`,
		"%"+keyword+"%", limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("search hotspots: %w", err)
	}

	return hotspots, total, nil
}

// GetByCategory 按分类获取热点
func (r *HotspotRepository) GetByCategory(ctx context.Context, category string, limit, offset int) ([]models.Hotspot, int64, error) {
	var total int64
	err := r.db.GetContext(ctx, &total,
		"SELECT COUNT(*) FROM hotspots WHERE category = $1", category)
	if err != nil {
		return nil, 0, fmt.Errorf("count category hotspots: %w", err)
	}

	if total == 0 {
		return []models.Hotspot{}, 0, nil
	}

	var hotspots []models.Hotspot
	err = r.db.SelectContext(ctx, &hotspots,
		`SELECT id, name, description, lat, lon, category, popularity_score, rating, tags
		 FROM hotspots WHERE category = $1
		 ORDER BY popularity_score DESC
		 LIMIT $2 OFFSET $3`, category, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("get category hotspots: %w", err)
	}

	return hotspots, total, nil
}

// GetCategories 获取所有分类及其热点数量
func (r *HotspotRepository) GetCategories(ctx context.Context) ([]models.HotspotCategory, error) {
	var categories []models.HotspotCategory
	err := r.db.SelectContext(ctx, &categories,
		`SELECT category AS name, COUNT(*) AS count
		 FROM hotspots GROUP BY category ORDER BY count DESC`)
	if err != nil {
		return nil, fmt.Errorf("get categories: %w", err)
	}
	return categories, nil
}

// GetStats 获取地理统计概览
func (r *HotspotRepository) GetStats(ctx context.Context) (*models.GeoStats, error) {
	stats := &models.GeoStats{}

	err := r.db.GetContext(ctx, &stats.TotalHotspots, "SELECT COUNT(*) FROM hotspots")
	if err != nil {
		return nil, fmt.Errorf("count total hotspots: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.TotalCities,
		`SELECT COUNT(DISTINCT category) FROM hotspots`)
	if err != nil {
		return nil, fmt.Errorf("count total cities: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.AvgRating,
		"SELECT COALESCE(AVG(rating), 0) FROM hotspots WHERE rating IS NOT NULL")
	if err != nil {
		return nil, fmt.Errorf("avg rating: %w", err)
	}

	err = r.db.GetContext(ctx, &stats.MostPopular,
		"SELECT name FROM hotspots ORDER BY popularity_score DESC LIMIT 1")
	if err != nil {
		return nil, fmt.Errorf("most popular: %w", err)
	}

	return stats, nil
}

// GetRecommendations 基于用户偏好获取推荐热点
func (r *HotspotRepository) GetRecommendations(ctx context.Context, lat, lng float64, limit int) ([]models.Hotspot, error) {
	var hotspots []models.Hotspot
	err := r.db.SelectContext(ctx, &hotspots,
		`SELECT id, name, description, lat, lon, category, popularity_score, rating, tags,
		        (0.4 / NULLIF(ST_Distance(geom::geography, ST_SetSRID(ST_MakePoint($1, $2), 4326)::geography), 0) * 1000
		         + 0.3 * popularity_score
		         + 0.2 * COALESCE(rating, 0)
		        ) AS recommendation_score
		 FROM hotspots
		 ORDER BY recommendation_score DESC
		 LIMIT $3`, lng, lat, limit)
	if err != nil {
		return nil, fmt.Errorf("get recommendations: %w", err)
	}
	return hotspots, nil
}
