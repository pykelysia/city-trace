package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/domain/value_objects"
	"city-trace/internal/infrastructure/database"
)

// GeoRepository 地理热点数据访问（对应 geo_hotspots 表，PostGIS 空间查询）
type GeoRepository struct {
	db *database.DB
}

// NewGeoRepository 创建地理仓库
func NewGeoRepository(db *database.DB) *GeoRepository {
	return &GeoRepository{db: db}
}

// CreateHotspot 创建地理热点
func (r *GeoRepository) CreateHotspot(ctx context.Context, hotspot *models.GeoHotspot) error {
	query := `
		INSERT INTO geo_hotspots (
			id, name, description, location, radius_meters, category,
			popularity_score, tags, images, business_hours, contact_info,
			price_range, rating, review_count, created_at, updated_at
		) VALUES (
			$1, $2, $3, ST_Point($4, $5), $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
		)`

	_, err := r.db.ExecContext(ctx, query,
		hotspot.ID, hotspot.Name, hotspot.Description,
		hotspot.Location.Lng, hotspot.Location.Lat, // PostGIS: 经度,纬度
		hotspot.RadiusMeters, hotspot.Category, hotspot.PopularityScore,
		hotspot.Tags, hotspot.Images, hotspot.BusinessHours, hotspot.ContactInfo,
		hotspot.PriceRange, hotspot.Rating, hotspot.ReviewCount,
		hotspot.CreatedAt, hotspot.UpdatedAt)

	return err
}

// GetHotspotByID 根据ID获取热点
func (r *GeoRepository) GetHotspotByID(ctx context.Context, id string) (*models.GeoHotspot, error) {
	query := `
		SELECT id, name, description,
			   ST_X(location) as lng, ST_Y(location) as lat,
			   radius_meters, category, popularity_score, tags, images,
			   business_hours, contact_info, price_range, rating, review_count,
			   created_at, updated_at
		FROM geo_hotspots WHERE id = $1`

	var hotspot models.GeoHotspot
	var lat, lng float64

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&hotspot.ID, &hotspot.Name, &hotspot.Description,
		&lng, &lat, &hotspot.RadiusMeters, &hotspot.Category,
		&hotspot.PopularityScore, &hotspot.Tags, &hotspot.Images,
		&hotspot.BusinessHours, &hotspot.ContactInfo, &hotspot.PriceRange,
		&hotspot.Rating, &hotspot.ReviewCount, &hotspot.CreatedAt, &hotspot.UpdatedAt)

	if err != nil {
		return nil, err
	}

	hotspot.Location = &value_objects.Coordinates{Lat: lat, Lng: lng}
	return &hotspot, nil
}

// GetNearbyHotspots 根据位置搜索附近热点
func (r *GeoRepository) GetNearbyHotspots(ctx context.Context, lat, lng float64, radiusKm float64, limit int) ([]*models.GeoHotspot, error) {
	query := `
		SELECT id, name, description,
			   ST_X(location) as lng, ST_Y(location) as lat,
			   radius_meters, category, popularity_score, tags, images,
			   business_hours, contact_info, price_range, rating, review_count,
			   created_at, updated_at
		FROM geo_hotspots
		WHERE ST_DWithin(location, ST_Point($1, $2), $3 * 1000)
		ORDER BY ST_Distance(location, ST_Point($1, $2))
		LIMIT $4`

	rows, err := r.db.QueryContext(ctx, query, lng, lat, radiusKm, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotspots []*models.GeoHotspot
	for rows.Next() {
		var hotspot models.GeoHotspot
		var lat, lng float64

		err := rows.Scan(
			&hotspot.ID, &hotspot.Name, &hotspot.Description,
			&lng, &lat, &hotspot.RadiusMeters, &hotspot.Category,
			&hotspot.PopularityScore, &hotspot.Tags, &hotspot.Images,
			&hotspot.BusinessHours, &hotspot.ContactInfo, &hotspot.PriceRange,
			&hotspot.Rating, &hotspot.ReviewCount, &hotspot.CreatedAt, &hotspot.UpdatedAt)
		if err != nil {
			return nil, err
		}

		hotspot.Location = &value_objects.Coordinates{Lat: lat, Lng: lng}
		hotspots = append(hotspots, &hotspot)
	}

	return hotspots, nil
}

// SearchHotspots 搜索热点（按名称和描述模糊匹配）
func (r *GeoRepository) SearchHotspots(ctx context.Context, query string, limit int) ([]*models.GeoHotspot, error) {
	searchQuery := "%" + strings.ToLower(query) + "%"
	sqlQuery := `
		SELECT id, name, description,
			   ST_X(location) as lng, ST_Y(location) as lat,
			   radius_meters, category, popularity_score, tags, images,
			   business_hours, contact_info, price_range, rating, review_count,
			   created_at, updated_at
		FROM geo_hotspots
		WHERE LOWER(name) LIKE $1 OR LOWER(description) LIKE $1
		ORDER BY popularity_score DESC, rating DESC
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, sqlQuery, searchQuery, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotspots []*models.GeoHotspot
	for rows.Next() {
		var hotspot models.GeoHotspot
		var lat, lng float64

		err := rows.Scan(
			&hotspot.ID, &hotspot.Name, &hotspot.Description,
			&lng, &lat, &hotspot.RadiusMeters, &hotspot.Category,
			&hotspot.PopularityScore, &hotspot.Tags, &hotspot.Images,
			&hotspot.BusinessHours, &hotspot.ContactInfo, &hotspot.PriceRange,
			&hotspot.Rating, &hotspot.ReviewCount, &hotspot.CreatedAt, &hotspot.UpdatedAt)
		if err != nil {
			return nil, err
		}

		hotspot.Location = &value_objects.Coordinates{Lat: lat, Lng: lng}
		hotspots = append(hotspots, &hotspot)
	}

	return hotspots, nil
}

// GetHotspotsByCategory 根据分类获取热点
func (r *GeoRepository) GetHotspotsByCategory(ctx context.Context, category string, limit int) ([]*models.GeoHotspot, error) {
	query := `
		SELECT id, name, description,
			   ST_X(location) as lng, ST_Y(location) as lat,
			   radius_meters, category, popularity_score, tags, images,
			   business_hours, contact_info, price_range, rating, review_count,
			   created_at, updated_at
		FROM geo_hotspots
		WHERE category = $1
		ORDER BY popularity_score DESC, rating DESC
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, category, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotspots []*models.GeoHotspot
	for rows.Next() {
		var hotspot models.GeoHotspot
		var lat, lng float64

		err := rows.Scan(
			&hotspot.ID, &hotspot.Name, &hotspot.Description,
			&lng, &lat, &hotspot.RadiusMeters, &hotspot.Category,
			&hotspot.PopularityScore, &hotspot.Tags, &hotspot.Images,
			&hotspot.BusinessHours, &hotspot.ContactInfo, &hotspot.PriceRange,
			&hotspot.Rating, &hotspot.ReviewCount, &hotspot.CreatedAt, &hotspot.UpdatedAt)
		if err != nil {
			return nil, err
		}

		hotspot.Location = &value_objects.Coordinates{Lat: lat, Lng: lng}
		hotspots = append(hotspots, &hotspot)
	}

	return hotspots, nil
}

// GetCategories 获取所有分类及其热点数量
func (r *GeoRepository) GetCategories(ctx context.Context) ([]models.HotspotCategory, error) {
	query := `
		SELECT category AS name, COUNT(*) AS count
		FROM geo_hotspots
		GROUP BY category
		ORDER BY count DESC`

	var categories []models.HotspotCategory
	err := r.db.SelectContext(ctx, &categories, query)
	if err != nil {
		return nil, err
	}
	return categories, nil
}

// GetHotspotStats 获取热点统计信息
func (r *GeoRepository) GetHotspotStats(ctx context.Context) (*models.HotspotStats, error) {
	query := `
		SELECT
			COUNT(*) as total_count,
			COUNT(CASE WHEN rating >= 4.5 THEN 1 END) as top_rated_count,
			COALESCE(AVG(rating), 0) as avg_rating
		FROM geo_hotspots`

	var stats models.HotspotStats
	stats.CategoryStats = make(map[string]int64)
	stats.LastUpdated = time.Now()

	err := r.db.QueryRowContext(ctx, query).Scan(
		&stats.TotalCount, &stats.TopRatedCount, &stats.AvgRating)
	if err != nil {
		return nil, fmt.Errorf("get hotspot stats: %w", err)
	}

	// 获取分类统计
	categoryQuery := `SELECT category, COUNT(*) FROM geo_hotspots GROUP BY category`
	categoryRows, err := r.db.QueryContext(ctx, categoryQuery)
	if err != nil {
		return nil, err
	}
	defer categoryRows.Close()

	for categoryRows.Next() {
		var category string
		var count int64
		if err := categoryRows.Scan(&category, &count); err == nil {
			stats.CategoryStats[category] = count
		}
	}

	stats.PopularTags = []string{"热门", "推荐", "必去"}
	return &stats, nil
}

// GetPersonalizedRecommendations 基于基础评分获取推荐热点
func (r *GeoRepository) GetPersonalizedRecommendations(ctx context.Context, lat, lng float64, preferCategory string, limit int) ([]*models.GeoHotspot, error) {
	query := `
		SELECT id, name, description,
			   ST_X(location) as lng, ST_Y(location) as lat,
			   radius_meters, category, popularity_score, tags, images,
			   business_hours, contact_info, price_range, rating, review_count,
			   created_at, updated_at
		FROM geo_hotspots
		ORDER BY
			CASE WHEN category = $1 THEN 1 ELSE 2 END,
			popularity_score DESC,
			rating DESC
		LIMIT $2`

	rows, err := r.db.QueryContext(ctx, query, preferCategory, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hotspots []*models.GeoHotspot
	for rows.Next() {
		var hotspot models.GeoHotspot
		var lat, lng float64

		err := rows.Scan(
			&hotspot.ID, &hotspot.Name, &hotspot.Description,
			&lng, &lat, &hotspot.RadiusMeters, &hotspot.Category,
			&hotspot.PopularityScore, &hotspot.Tags, &hotspot.Images,
			&hotspot.BusinessHours, &hotspot.ContactInfo, &hotspot.PriceRange,
			&hotspot.Rating, &hotspot.ReviewCount, &hotspot.CreatedAt, &hotspot.UpdatedAt)
		if err != nil {
			return nil, err
		}

		hotspot.Location = &value_objects.Coordinates{Lat: lat, Lng: lng}
		hotspots = append(hotspots, &hotspot)
	}

	return hotspots, nil
}

// UpdateHotspotPopularity 更新热点热度
func (r *GeoRepository) UpdateHotspotPopularity(ctx context.Context, id string, score int) error {
	query := `UPDATE geo_hotspots SET popularity_score = $1, updated_at = NOW() WHERE id = $2`
	_, err := r.db.ExecContext(ctx, query, score, id)
	return err
}

// DeleteHotspot 删除热点
func (r *GeoRepository) DeleteHotspot(ctx context.Context, id string) error {
	query := `DELETE FROM geo_hotspots WHERE id = $1`
	_, err := r.db.ExecContext(ctx, query, id)
	return err
}
