package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"city-trace/internal/infrastructure/cache"
	"city-trace/pkg/config"
	"city-trace/pkg/response"
)

// RateLimiter 基于 Redis 的速率限制中间件
type RateLimiter struct {
	redis       *cache.RedisClient
	maxRequests int
	window      time.Duration
	keyPrefix   string
}

// NewRateLimiter 创建基于 Redis 的速率限制器
func NewRateLimiter(redisClient *cache.RedisClient, cfg *config.RateLimitConfig) *RateLimiter {
	duration, _ := time.ParseDuration(cfg.WindowDuration)
	if duration <= 0 {
		duration = time.Minute
	}
	rate := cfg.RequestsPerMinute
	if rate <= 0 {
		rate = 100
	}

	return &RateLimiter{
		redis:       redisClient,
		maxRequests: rate,
		window:      duration,
		keyPrefix:   "rate_limit",
	}
}

// Middleware 返回 Gin 中间件处理函数
func (rl *RateLimiter) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := fmt.Sprintf("%s:ip:%s", rl.keyPrefix, c.ClientIP())

		count, err := rl.redis.Incr(c.Request.Context(), key).Result()
		if err != nil {
			c.Next()
			return
		}

		if count == 1 {
			rl.redis.Expire(c.Request.Context(), key, rl.window)
		}

		if int(count) > rl.maxRequests {
			ttl, _ := rl.redis.TTL(c.Request.Context(), key).Result()

			c.Header("X-RateLimit-Limit", strconv.Itoa(rl.maxRequests))
			c.Header("X-RateLimit-Remaining", "0")
			c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))
			c.Header("Retry-After", strconv.FormatInt(int64(ttl.Seconds()), 10))

			response.Error(c, http.StatusTooManyRequests, 1002, "Rate limit exceeded. 请求过于频繁，请稍后重试。")
			c.Abort()
			return
		}

		remaining := rl.maxRequests - int(count)
		ttl, _ := rl.redis.TTL(c.Request.Context(), key).Result()

		c.Header("X-RateLimit-Limit", strconv.Itoa(rl.maxRequests))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		c.Header("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(ttl).Unix(), 10))

		c.Next()
	}
}
