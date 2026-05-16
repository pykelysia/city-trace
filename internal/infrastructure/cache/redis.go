// Package cache Redis 缓存客户端
// 基于 go-redis 建立连接池，提供 Ping/Close 等基础操作。
package cache

import (
	"context"
	"fmt"

	"github.com/go-redis/redis/v8"

	"city-trace/pkg/config"
)

// RedisClient 包装 redis.Client，对外暴露连接
type RedisClient struct {
	*redis.Client
	cfg *config.RedisConfig
}

// NewRedisClient 根据配置创建并验证 Redis 连接池
func NewRedisClient(cfg *config.RedisConfig) (*RedisClient, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping Redis: %w", err)
	}

	return &RedisClient{Client: client, cfg: cfg}, nil
}

// Ping 检测 Redis 连接是否存活
func (r *RedisClient) Ping(ctx context.Context) error {
	return r.Client.Ping(ctx).Err()
}

// Close 关闭 Redis 连接池
func (r *RedisClient) Close() error {
	return r.Client.Close()
}
