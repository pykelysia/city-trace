// Package redis 地理编码缓存
//
// 缓存策略（配置驱动）：
//   - 正编码：24h TTL
//   - 逆编码：24h TTL
//   - 路径规划：1h TTL
//   - 地点搜索：1h TTL
package redis

import (
	"context"
	"fmt"
	"time"

	"city-trace/internal/infrastructure/cache"
	"city-trace/pkg/config"
)

// GeoCache 地理数据缓存（泛化键值缓存，由调用方序列化）
type GeoCache struct {
	client *cache.RedisClient
	cfg    *config.GeocodingCacheConfig
}

// NewGeoCache 创建地理缓存
func NewGeoCache(client *cache.RedisClient) *GeoCache {
	return &GeoCache{client: client}
}

// SetConfig 设置缓存过期配置（启动时注入）
func (gc *GeoCache) SetConfig(cfg *config.GeocodingCacheConfig) {
	gc.cfg = cfg
}

func (gc *GeoCache) ttl(d time.Duration, defaultMinutes int) time.Duration {
	if d > 0 {
		return d
	}
	return time.Duration(defaultMinutes) * time.Minute
}

// CacheKind 缓存类型
type CacheKind int

const (
	CacheGeocode CacheKind = iota
	CacheReverseGeocode
	CacheDirection
	CachePlaceSearch
)

func (k CacheKind) prefix() string {
	switch k {
	case CacheGeocode:
		return "geo"
	case CacheReverseGeocode:
		return "regeo"
	case CacheDirection:
		return "dir"
	case CachePlaceSearch:
		return "place"
	default:
		return "unknown"
	}
}

func (k CacheKind) defaultTTLMinutes() int {
	switch k {
	case CacheGeocode, CacheReverseGeocode:
		return 1440
	case CacheDirection, CachePlaceSearch:
		return 60
	default:
		return 60
	}
}

func (gc *GeoCache) resolveTTL(k CacheKind) time.Duration {
	if gc.cfg == nil {
		return time.Duration(k.defaultTTLMinutes()) * time.Minute
	}
	switch k {
	case CacheGeocode:
		return gc.cfg.GeocodeTTL
	case CacheReverseGeocode:
		return gc.cfg.ReverseGeocodeTTL
	case CacheDirection:
		return gc.cfg.DirectionsTTL
	case CachePlaceSearch:
		return gc.cfg.DirectionsTTL
	default:
		return 0
	}
}

func cacheKey(kind CacheKind, key string) string {
	return fmt.Sprintf("geo:%s:%s", kind.prefix(), key)
}

// Get 获取缓存数据（返回 nil 表示未命中）
func (gc *GeoCache) Get(ctx context.Context, kind CacheKind, key string) ([]byte, error) {
	data, err := gc.client.Get(ctx, cacheKey(kind, key)).Bytes()
	if err != nil {
		return nil, err
	}
	return data, nil
}

// Set 设置缓存数据
func (gc *GeoCache) Set(ctx context.Context, kind CacheKind, key string, data []byte) error {
	ttl := gc.resolveTTL(kind)
	if ttl == 0 {
		ttl = time.Duration(kind.defaultTTLMinutes()) * time.Minute
	}
	return gc.client.Set(ctx, cacheKey(kind, key), data, ttl).Err()
}
