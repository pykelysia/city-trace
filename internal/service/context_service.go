package service

import (
	"context"
	"encoding/json"
	"fmt"

	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/repository/redis"
)

// ContextService 上下文服务 —— 组合地理编码 + 天气查询
type ContextService struct {
	logger    *monitoring.Logger
	geocoding GeocodingService
	weather   WeatherService
	cache     *redis.GeoCache
}

// NewContextService 创建上下文服务
func NewContextService(logger *monitoring.Logger, geocoding GeocodingService, weather WeatherService, cache *redis.GeoCache) *ContextService {
	return &ContextService{
		geocoding: geocoding,
		weather:   weather,
		cache:     cache,
	}
}

// GetGeoLocation 获取位置信息（支持缓存）
func (s *ContextService) GetGeoLocation(ctx context.Context, lat, lon string) (*GeoLocation, error) {
	cacheKey := lat + "," + lon

	// 尝试从缓存读取
	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CacheReverseGeocode, cacheKey)
		if err == nil && data != nil {
			var cached GeoLocation
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	// 逆地理编码获取地址信息
	result, err := s.geocoding.ReverseGeocode(ctx, lat, lon)
	if err != nil {
		return nil, fmt.Errorf("reverse geocode: %w", err)
	}

	loc := &GeoLocation{
		Country:  result.Country,
		Province: result.Province,
		City:     result.City,
		District: result.District,
		Name:     result.AoiName,
		Address:  result.FormattedAddress,
		Location: result.Location,
	}

	// 写入缓存
	if s.cache != nil {
		if data, err := json.Marshal(loc); err == nil {
			_ = s.cache.Set(ctx, redis.CacheReverseGeocode, cacheKey, data)
		}
	}

	return loc, nil
}

// GetWeather 获取天气信息（支持缓存）
func (s *ContextService) GetWeather(ctx context.Context, location string) (*WeatherResponse, error) {
	cacheKey := "city:" + location

	// 尝试从缓存读取
	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CachePlaceSearch, cacheKey)
		if err == nil && data != nil {
			var cached WeatherResponse
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	weather, err := s.weather.GetWeatherByCity(ctx, location)
	if err != nil {
		return nil, fmt.Errorf("get weather: %w", err)
	}

	resp := &WeatherResponse{
		Location: location,
		Weather:  *weather,
	}

	// 写入缓存
	if s.cache != nil {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, redis.CachePlaceSearch, cacheKey, data)
		}
	}

	return resp, nil
}

// GetWeatherByCoord 根据经纬度获取天气
func (s *ContextService) GetWeatherByCoord(ctx context.Context, lat, lon string) (*WeatherResponse, error) {
	cacheKey := lat + "," + lon

	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CachePlaceSearch, cacheKey)
		if err == nil && data != nil {
			var cached WeatherResponse
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	latF, lonF := parseCoord(lat), parseCoord(lon)
	weather, err := s.weather.GetWeather(ctx, latF, lonF)
	if err != nil {
		return nil, fmt.Errorf("get weather: %w", err)
	}

	resp := &WeatherResponse{
		Location: fmt.Sprintf("%.4f,%.4f", latF, lonF),
		Weather:  *weather,
	}

	if s.cache != nil {
		if data, err := json.Marshal(resp); err == nil {
			_ = s.cache.Set(ctx, redis.CachePlaceSearch, cacheKey, data)
		}
	}

	return resp, nil
}

// Geocode 地理编码（透传，含缓存）
func (s *ContextService) Geocode(ctx context.Context, address, city string) (*GeocodingResult, error) {
	cacheKey := fmt.Sprintf("%s|%s", address, city)

	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CacheGeocode, cacheKey)
		if err == nil && data != nil {
			var cached GeocodingResult
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	result, err := s.geocoding.Geocode(ctx, address, city)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if data, err := json.Marshal(result); err == nil {
			_ = s.cache.Set(ctx, redis.CacheGeocode, cacheKey, data)
		}
	}

	return result, nil
}

// ReverseGeocode 逆地理编码（透传，含缓存）
func (s *ContextService) ReverseGeocode(ctx context.Context, lat, lon string) (*ReverseGeocodingResult, error) {
	cacheKey := lat + "," + lon

	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CacheReverseGeocode, cacheKey)
		if err == nil && data != nil {
			var cached ReverseGeocodingResult
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	result, err := s.geocoding.ReverseGeocode(ctx, lat, lon)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if data, err := json.Marshal(result); err == nil {
			_ = s.cache.Set(ctx, redis.CacheReverseGeocode, cacheKey, data)
		}
	}

	return result, nil
}

// Direction 路径规划（透传，含缓存）
func (s *ContextService) Direction(ctx context.Context, origin, destination string) (*DirectionResult, error) {
	cacheKey := origin + "|" + destination

	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CacheDirection, cacheKey)
		if err == nil && data != nil {
			var cached DirectionResult
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	result, err := s.geocoding.Direction(ctx, origin, destination)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if data, err := json.Marshal(result); err == nil {
			_ = s.cache.Set(ctx, redis.CacheDirection, cacheKey, data)
		}
	}

	return result, nil
}

// PlaceSearch 地点搜索（透传，含缓存）
func (s *ContextService) PlaceSearch(ctx context.Context, keywords string, page, size int) (*PlaceSearchListResponse, error) {
	cacheKey := fmt.Sprintf("%s:%d:%d", keywords, page, size)

	if s.cache != nil {
		data, err := s.cache.Get(ctx, redis.CachePlaceSearch, cacheKey)
		if err == nil && data != nil {
			var cached PlaceSearchListResponse
			if json.Unmarshal(data, &cached) == nil {
				return &cached, nil
			}
		}
	}

	result, err := s.geocoding.PlaceSearch(ctx, keywords, page, size)
	if err != nil {
		return nil, err
	}

	if s.cache != nil {
		if data, err := json.Marshal(result); err == nil {
			_ = s.cache.Set(ctx, redis.CachePlaceSearch, cacheKey, data)
		}
	}

	return result, nil
}

// CalculateDistance 计算两点间直线距离
func (s *ContextService) CalculateDistance(ctx context.Context, lat1, lng1, lat2, lng2 float64) (*DistanceResult, error) {
	return s.geocoding.CalculateDistance(ctx, lat1, lng1, lat2, lng2)
}

// parseCoord 解析坐标字符串为 float64
func parseCoord(s string) float64 {
	var v float64
	fmt.Sscanf(s, "%f", &v)
	return v
}
