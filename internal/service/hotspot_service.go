package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/domain/value_objects"
	"city-trace/internal/infrastructure/cache"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/postgres"
	"city-trace/pkg/response"
)

// RecommendationWeights 推荐权重配置
type RecommendationWeights struct {
	DistanceWeight   float64 `yaml:"distance_weight"`
	PopularityWeight float64 `yaml:"popularity_weight"`
	RatingWeight     float64 `yaml:"rating_weight"`
	CategoryWeight   float64 `yaml:"category_weight"`
}

// HotspotServiceConfig 热点服务配置
type HotspotServiceConfig struct {
	DefaultRadiusKm       float64               `yaml:"default_radius_km"`
	MaxRadiusKm           float64               `yaml:"max_radius_km"`
	MaxResults            int                   `yaml:"max_results"`
	CacheTTL              time.Duration         `yaml:"cache_ttl"`
	RecommendationWeights RecommendationWeights `yaml:"recommendation_weights"`
}

// DefaultHotspotServiceConfig 返回默认配置
func DefaultHotspotServiceConfig() *HotspotServiceConfig {
	return &HotspotServiceConfig{
		DefaultRadiusKm: 5.0,
		MaxRadiusKm:     50.0,
		MaxResults:      50,
		CacheTTL:        30 * time.Minute,
		RecommendationWeights: RecommendationWeights{
			DistanceWeight:   0.4,
			PopularityWeight: 0.3,
			RatingWeight:     0.2,
			CategoryWeight:   0.1,
		},
	}
}

// hotspotService 实现 HotspotService 接口
type hotspotService struct {
	logger           *monitoring.Logger
	geoRepo          *postgres.GeoRepository
	userBehaviorRepo *postgres.UserBehaviorRepository
	cacheRepo        *cache.RedisClient
	config           *HotspotServiceConfig
}

// NewHotspotService 创建热点服务实例
func NewHotspotService(
	logger *monitoring.Logger,
	geoRepo *postgres.GeoRepository,
	userBehaviorRepo *postgres.UserBehaviorRepository,
	cacheRepo *cache.RedisClient,
	config *HotspotServiceConfig,
) HotspotService {
	if config == nil {
		config = DefaultHotspotServiceConfig()
	}
	return &hotspotService{
		geoRepo:          geoRepo,
		userBehaviorRepo: userBehaviorRepo,
		cacheRepo:        cacheRepo,
		config:           config,
	}
}

// GetNearbyHotspots 获取附近热点
func (s *hotspotService) GetNearbyHotspots(ctx context.Context, lat, lon float64, radiusKm float64, limit int) ([]*models.GeoHotspot, error) {
	if radiusKm <= 0 {
		radiusKm = s.config.DefaultRadiusKm
	}
	if radiusKm > s.config.MaxRadiusKm {
		radiusKm = s.config.MaxRadiusKm
	}
	if limit <= 0 || limit > s.config.MaxResults {
		limit = s.config.MaxResults
	}

	// 尝试从缓存获取
	cacheKey := buildNearbyCacheKey(lat, lon, radiusKm)
	if cached, err := s.getCachedHotspots(ctx, cacheKey); err == nil && len(cached) > 0 {
		if len(cached) > limit {
			cached = cached[:limit]
		}
		return cached, nil
	}

	// 从数据库查询
	hotspots, err := s.geoRepo.GetNearbyHotspots(ctx, lat, lon, radiusKm, limit)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get nearby hotspots.", Err: err}
	}

	// 缓存结果
	s.cacheHotspots(ctx, cacheKey, hotspots)

	return hotspots, nil
}

// SearchHotspots 搜索热点
func (s *hotspotService) SearchHotspots(ctx context.Context, keyword string, limit int) ([]*models.GeoHotspot, error) {
	if strings.TrimSpace(keyword) == "" {
		return []*models.GeoHotspot{}, nil
	}
	if limit <= 0 || limit > s.config.MaxResults {
		limit = s.config.MaxResults
	}

	hotspots, err := s.geoRepo.SearchHotspots(ctx, keyword, limit)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to search hotspots.", Err: err}
	}

	return hotspots, nil
}

// GetHotspotByID 获取热点详情
func (s *hotspotService) GetHotspotByID(ctx context.Context, id string) (*models.GeoHotspotDetail, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("hotspot:detail:%s", id)
	if cached, err := s.getCachedDetail(ctx, cacheKey); err == nil && cached != nil {
		return cached, nil
	}

	hotspot, err := s.geoRepo.GetHotspotByID(ctx, id)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Hotspot not found."}
	}

	detail := &models.GeoHotspotDetail{GeoHotspot: *hotspot}

	// 缓存详情
	s.cacheDetail(ctx, cacheKey, detail)

	return detail, nil
}

// GetHotspotsByCategory 根据分类获取热点
func (s *hotspotService) GetHotspotsByCategory(ctx context.Context, category string, limit int) ([]*models.GeoHotspot, error) {
	if limit <= 0 || limit > s.config.MaxResults {
		limit = s.config.MaxResults
	}

	hotspots, err := s.geoRepo.GetHotspotsByCategory(ctx, category, limit)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get hotspots by category.", Err: err}
	}

	return hotspots, nil
}

// GetCategories 获取所有热点分类
func (s *hotspotService) GetCategories(ctx context.Context) ([]*models.HotspotCategory, error) {
	cacheKey := "hotspot:categories"
	if cached, err := s.getCachedCategories(ctx, cacheKey); err == nil && len(cached) > 0 {
		return cached, nil
	}

	categories, err := s.geoRepo.GetCategories(ctx)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get categories.", Err: err}
	}

	// 转换为指针切片
	result := make([]*models.HotspotCategory, len(categories))
	for i := range categories {
		result[i] = &categories[i]
	}

	s.cacheCategories(ctx, cacheKey, result)

	return result, nil
}

// GetHotspotStats 获取热点统计信息
func (s *hotspotService) GetHotspotStats(ctx context.Context) (*models.HotspotStats, error) {
	cacheKey := "hotspot:stats"
	if cached, err := s.getCachedStats(ctx, cacheKey); err == nil && cached != nil {
		return cached, nil
	}

	stats, err := s.geoRepo.GetHotspotStats(ctx)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get hotspot stats.", Err: err}
	}

	s.cacheStats(ctx, cacheKey, stats)

	return stats, nil
}

// GetPersonalizedRecommendations 获取个性化推荐
func (s *hotspotService) GetPersonalizedRecommendations(ctx context.Context, userID string, limit int) ([]*models.GeoHotspot, error) {
	if limit <= 0 || limit > s.config.MaxResults {
		limit = s.config.MaxResults
	}

	cacheKey := fmt.Sprintf("recommendations:%s:%d", userID, limit)
	if cached, err := s.getCachedHotspots(ctx, cacheKey); err == nil && len(cached) > 0 {
		if len(cached) > limit {
			cached = cached[:limit]
		}
		return cached, nil
	}

	// 获取用户偏好
	preferences, err := s.userBehaviorRepo.GetUserPreferences(ctx, userID)
	if err != nil {
		s.logger.WithContext(ctx).Warn(ctx, "Failed to get user preferences", "user_id", userID, "error", err)
		preferences = &models.UserPreferences{
			PreferredCategory:  "general",
			AvgPreferredRating: 4.0,
			VisitFrequency:     1.0,
			CategoryDiversity:  0.5,
		}
	}

	// 获取用户历史访问
	userHistory, err := s.userBehaviorRepo.GetUserHistory(ctx, userID, 50)
	if err != nil {
		s.logger.WithContext(ctx).Warn(ctx, "Failed to get user history", "user_id", userID, "error", err)
		userHistory = nil
	}

	// 构建已访问热点集合
	visitedIDs := make(map[string]bool)
	for _, v := range userHistory {
		visitedIDs[v.HotspotID] = true
	}

	// 获取基础热门推荐（按偏好分类优先）
	hotspots, err := s.geoRepo.GetPersonalizedRecommendations(ctx, 0, 0, preferences.PreferredCategory, limit*3)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get recommendations.", Err: err}
	}

	// 评分并排序
	type scored struct {
		hotspot *models.GeoHotspot
		score   float64
	}

	scoredList := make([]scored, 0, len(hotspots))
	for _, h := range hotspots {
		// 跳过已访问的热点
		if visitedIDs[h.ID] {
			continue
		}

		score := s.calculateScore(h, preferences)
		scoredList = append(scoredList, scored{hotspot: h, score: score})
	}

	// 按分数降序排序
	sort.Slice(scoredList, func(i, j int) bool {
		return scoredList[i].score > scoredList[j].score
	})

	// 限制结果数量
	if len(scoredList) > limit {
		scoredList = scoredList[:limit]
	}

	result := make([]*models.GeoHotspot, len(scoredList))
	for i, s := range scoredList {
		result[i] = s.hotspot
	}

	// 缓存结果
	s.cacheHotspots(ctx, cacheKey, result)

	return result, nil
}

// calculateScore 根据用户偏好计算热点评分
func (s *hotspotService) calculateScore(hotspot *models.GeoHotspot, prefs *models.UserPreferences) float64 {
	weights := s.config.RecommendationWeights

	// 热度分数 (归一化到0-1)
	popularityScore := float64(hotspot.PopularityScore) / 1000.0
	if popularityScore > 1.0 {
		popularityScore = 1.0
	}

	// 评分分数 (归一化到0-1)
	ratingScore := hotspot.Rating / 5.0
	if ratingScore > 1.0 {
		ratingScore = 1.0
	}

	// 类别匹配分数：如果匹配用户偏好分类则高分
	categoryScore := 0.5
	if hotspot.Category == prefs.PreferredCategory {
		categoryScore = 1.0
	}

	// 综合分数（不含距离，因为推荐不依赖用户当前位置）
	totalScore := weights.PopularityWeight*math.Max(0, math.Min(1, popularityScore)) +
		weights.RatingWeight*math.Max(0, math.Min(1, ratingScore)) +
		weights.CategoryWeight*math.Max(0, math.Min(1, categoryScore))

	return math.Max(0, math.Min(1, totalScore))
}

// GetHotspotsByArea 根据边界框获取热点（空间查询）
func (s *hotspotService) GetHotspotsByArea(ctx context.Context, minLat, maxLat, minLon, maxLon string) ([]*models.GeoHotspot, error) {
	minLatF, err := strconv.ParseFloat(minLat, 64)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid minLat."}
	}
	maxLatF, err := strconv.ParseFloat(maxLat, 64)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid maxLat."}
	}
	minLonF, err := strconv.ParseFloat(minLon, 64)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid minLon."}
	}
	maxLonF, err := strconv.ParseFloat(maxLon, 64)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid maxLon."}
	}

	// 计算边界框中心和对角线半径
	centerLat := (minLatF + maxLatF) / 2
	centerLon := (minLonF + maxLonF) / 2
	c1 := &value_objects.Coordinates{Lat: minLatF, Lng: minLonF}
	c2 := &value_objects.Coordinates{Lat: maxLatF, Lng: maxLonF}
	radiusKm := c1.DistanceTo(c2) / 2000.0 // 对角线一半，转为 km

	// 保守放大半径确保覆盖整个边界框
	radiusKm = math.Max(radiusKm, 0.5)

	hotspots, err := s.geoRepo.GetNearbyHotspots(ctx, centerLat, centerLon, radiusKm, s.config.MaxResults*2)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get hotspots by area.", Err: err}
	}

	// 过滤出严格在边界框内的结果
	filtered := make([]*models.GeoHotspot, 0, len(hotspots))
	for _, h := range hotspots {
		if h.Location != nil &&
			h.Location.Lat >= minLatF && h.Location.Lat <= maxLatF &&
			h.Location.Lng >= minLonF && h.Location.Lng <= maxLonF {
			filtered = append(filtered, h)
		}
	}
	return filtered, nil
}

// GetRecommendedHotspots 获取个性化推荐（含用户位置）
func (s *hotspotService) GetRecommendedHotspots(ctx context.Context, userID string, lat, lon string, limit int) ([]*models.GeoHotspot, error) {
	if limit <= 0 || limit > s.config.MaxResults {
		limit = s.config.MaxResults
	}

	latF, err := strconv.ParseFloat(lat, 64)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid latitude."}
	}
	lonF, err := strconv.ParseFloat(lon, 64)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid longitude."}
	}

	// 优先尝试基于位置的推荐
	if latF != 0 || lonF != 0 {
		// 获取用户偏好分类
		preferences, err := s.userBehaviorRepo.GetUserPreferences(ctx, userID)
		if err != nil {
			preferences = &models.UserPreferences{
				PreferredCategory: "general",
				AvgPreferredRating: 4.0,
				VisitFrequency:     1.0,
				CategoryDiversity:  0.5,
			}
		}

		hotspots, err := s.geoRepo.GetPersonalizedRecommendations(ctx, latF, lonF, preferences.PreferredCategory, limit)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get recommendations.", Err: err}
		}
		return hotspots, nil
	}

	// 无有效位置时回退到无位置推荐
	return s.GetPersonalizedRecommendations(ctx, userID, limit)
}

// RecordVisit 记录用户访问热点
func (s *hotspotService) RecordVisit(ctx context.Context, userID, hotspotID string) error {
	if userID == "" || hotspotID == "" {
		return &ServiceError{Code: response.ErrInvalidParams, Message: "userID and hotspotID are required."}
	}

	// 验证热点存在
	_, err := s.geoRepo.GetHotspotByID(ctx, hotspotID)
	if err != nil {
		return &ServiceError{Code: response.ErrGeoLocation, Message: "Hotspot not found.", Err: err}
	}

	if err := s.userBehaviorRepo.RecordVisitSimple(ctx, userID, "hotspot", hotspotID); err != nil {
		return &ServiceError{Code: response.ErrDatabase, Message: "Failed to record visit.", Err: err}
	}
	return nil
}

// GetPopularHotspots 获取附近热门热点
func (s *hotspotService) GetPopularHotspots(ctx context.Context, lat, lon string, radius float64, limit int) ([]*models.GeoHotspot, error) {
	if limit <= 0 || limit > s.config.MaxResults {
		limit = s.config.MaxResults
	}
	if radius <= 0 {
		radius = s.config.DefaultRadiusKm
	}
	if radius > s.config.MaxRadiusKm {
		radius = s.config.MaxRadiusKm
	}

	// 获取热门热点 ID 列表（最近 30 天）
	since := time.Now().AddDate(0, 0, -30)
	popularIDs, err := s.userBehaviorRepo.GetPopularHotspotIDs(ctx, since, limit*2)
	if err != nil {
		return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get popular hotspot IDs.", Err: err}
	}

	// 按 ID 建立快速查找集合
	idSet := make(map[string]bool, len(popularIDs))
	for _, id := range popularIDs {
		idSet[id] = true
	}

	var result []*models.GeoHotspot

	// 如果提供了位置信息，从附近热点中筛选热门
	if lat != "" && lon != "" {
		latF, err := strconv.ParseFloat(lat, 64)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid latitude."}
		}
		lonF, err := strconv.ParseFloat(lon, 64)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrInvalidParams, Message: "Invalid longitude."}
		}

		nearby, err := s.geoRepo.GetNearbyHotspots(ctx, latF, lonF, radius, limit*3)
		if err != nil {
			return nil, &ServiceError{Code: response.ErrDatabase, Message: "Failed to get nearby hotspots.", Err: err}
		}

		for _, h := range nearby {
			if idSet[h.ID] {
				result = append(result, h)
				if len(result) >= limit {
					break
				}
			}
		}
	}

	// 如果位置筛选无结果或未提供位置，直接取热门 ID 对应的热点
	if len(result) == 0 {
		for _, id := range popularIDs {
			if len(result) >= limit {
				break
			}
			hotspot, err := s.geoRepo.GetHotspotByID(ctx, id)
			if err != nil {
				continue
			}
			result = append(result, hotspot)
		}
	}

	if result == nil {
		result = []*models.GeoHotspot{}
	}
	return result, nil
}

// --- 缓存辅助方法 ---

func buildNearbyCacheKey(lat, lon, radiusKm float64) string {
	return fmt.Sprintf("hotspots:nearby:%.4f:%.4f:%.1f", lat, lon, radiusKm)
}

func (s *hotspotService) getCachedHotspots(ctx context.Context, key string) ([]*models.GeoHotspot, error) {
	if s.cacheRepo == nil {
		return nil, fmt.Errorf("cache not available")
	}
	data, err := s.cacheRepo.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var hotspots []*models.GeoHotspot
	if err := json.Unmarshal([]byte(data), &hotspots); err != nil {
		return nil, err
	}
	return hotspots, nil
}

func (s *hotspotService) cacheHotspots(ctx context.Context, key string, hotspots []*models.GeoHotspot) {
	if s.cacheRepo == nil {
		return
	}
	data, err := json.Marshal(hotspots)
	if err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to marshal hotspots for cache", "error", err)
		return
	}
	if err := s.cacheRepo.Set(ctx, key, string(data), s.config.CacheTTL).Err(); err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to cache hotspots", "key", key, "error", err)
	}
}

func (s *hotspotService) getCachedDetail(ctx context.Context, key string) (*models.GeoHotspotDetail, error) {
	if s.cacheRepo == nil {
		return nil, fmt.Errorf("cache not available")
	}
	data, err := s.cacheRepo.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var detail models.GeoHotspotDetail
	if err := json.Unmarshal([]byte(data), &detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

func (s *hotspotService) cacheDetail(ctx context.Context, key string, detail *models.GeoHotspotDetail) {
	if s.cacheRepo == nil {
		return
	}
	data, err := json.Marshal(detail)
	if err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to marshal hotspot detail for cache", "error", err)
		return
	}
	if err := s.cacheRepo.Set(ctx, key, string(data), s.config.CacheTTL).Err(); err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to cache hotspot detail", "key", key, "error", err)
	}
}

func (s *hotspotService) getCachedCategories(ctx context.Context, key string) ([]*models.HotspotCategory, error) {
	if s.cacheRepo == nil {
		return nil, fmt.Errorf("cache not available")
	}
	data, err := s.cacheRepo.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var categories []*models.HotspotCategory
	if err := json.Unmarshal([]byte(data), &categories); err != nil {
		return nil, err
	}
	return categories, nil
}

func (s *hotspotService) cacheCategories(ctx context.Context, key string, categories []*models.HotspotCategory) {
	if s.cacheRepo == nil {
		return
	}
	data, err := json.Marshal(categories)
	if err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to marshal categories for cache", "error", err)
		return
	}
	if err := s.cacheRepo.Set(ctx, key, string(data), s.config.CacheTTL).Err(); err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to cache categories", "key", key, "error", err)
	}
}

func (s *hotspotService) getCachedStats(ctx context.Context, key string) (*models.HotspotStats, error) {
	if s.cacheRepo == nil {
		return nil, fmt.Errorf("cache not available")
	}
	data, err := s.cacheRepo.Get(ctx, key).Result()
	if err != nil {
		return nil, err
	}
	var stats models.HotspotStats
	if err := json.Unmarshal([]byte(data), &stats); err != nil {
		return nil, err
	}
	return &stats, nil
}

func (s *hotspotService) cacheStats(ctx context.Context, key string, stats *models.HotspotStats) {
	if s.cacheRepo == nil {
		return
	}
	data, err := json.Marshal(stats)
	if err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to marshal stats for cache", "error", err)
		return
	}
	// 统计信息缓存较短时间
	if err := s.cacheRepo.Set(ctx, key, string(data), 10*time.Minute).Err(); err != nil {
		s.logger.WithContext(ctx).Error(ctx, "Failed to cache stats", "key", key, "error", err)
	}
}

// Ensure *hotspotService satisfies HotspotService
var _ HotspotService = (*hotspotService)(nil)
