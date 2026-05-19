// Package routes HTTP 路由注册
// 负责 Gin 引擎初始化、全局中间件挂载和各业务模块路由注册。
package routes

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/infrastructure/cache"
	"city-trace/internal/infrastructure/database"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/pkg/config"
)

// SetupRouter 创建 Gin 引擎，挂载全局中间件和基础端点
func SetupRouter(db *database.DB, redisClient *cache.RedisClient, cfg *config.Config,
	authHandler *handlers.AuthHandler, journeyHandler *handlers.JourneyHandler,
	folderHandler *handlers.FolderHandler, storageHandler *handlers.StorageHandler,
	momentHandler *handlers.MomentHandler, aiHandler *handlers.AIHandler,
	geoContextHandler *handlers.GeoContextHandler, wsHandler *handlers.WebSocketHandler,
	trajectoryHandler *handlers.TrajectoryHandler,
	geoHotspotHandler *handlers.GeoHotspotHandler,
	parseToken middleware.TokenParser,
	storyHandler *handlers.StoryHandler,
) *gin.Engine {
	if cfg.Server.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	logger, err := monitoring.NewLogger(&cfg.Monitoring)
	if err != nil {
		panic("failed to initialize logger: " + err.Error())
	}

	metrics := monitoring.NewMetrics(&cfg.Monitoring)
	rateLimiter := middleware.NewRateLimiter(redisClient, &cfg.RateLimit)

	router := gin.New()

	// 全局中间件链：日志 → 恢复 → 指标 → 安全 → CORS → 限流
	router.Use(logger.GinLogger())
	router.Use(logger.GinRecovery())
	router.Use(metrics.Middleware())
	router.Use(monitoring.SecurityMiddleware())
	router.Use(corsMiddleware())
	router.Use(rateLimiter.Middleware())

	// 基础端点
	router.GET("/metrics", monitoring.MetricsHandler()) // Prometheus 指标
	router.GET("/health", healthCheckHandler)            // 存活检查
	router.GET("/ready", readinessCheckHandler(db, redisClient)) // 就绪检查（含 DB/Redis）

	// API v1 路由组
	v1 := router.Group("/api/v1")
	SetupAuthRoutes(v1, authHandler, parseToken)
	SetupJourneyRoutes(v1, journeyHandler, folderHandler, momentHandler, parseToken)
	SetupStorageRoutes(v1, storageHandler, parseToken)
	SetupMomentRoutes(v1, momentHandler, parseToken)
	SetupAIRoutes(v1, aiHandler, parseToken)
	SetupGeoContextRoutes(v1, geoContextHandler)
	SetupWebSocketRoutes(v1, wsHandler)
	SetupTrajectoryRoutes(v1, trajectoryHandler, parseToken)
	SetupJourneyTrajectoryRoutes(v1, trajectoryHandler, parseToken)
	SetupGeoHotspotRoutes(v1, geoHotspotHandler, parseToken)
	SetupStoryRoutes(v1, storyHandler, parseToken)

	return router
}

// corsMiddleware 允许跨域访问
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// healthCheckHandler 存活检查：返回服务基本信息
func healthCheckHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "citytrace",
		"time":    time.Now().UTC(),
	})
}

// readinessCheckHandler 就绪检查：验证数据库和 Redis 是否可达
func readinessCheckHandler(db *database.DB, redisClient *cache.RedisClient) gin.HandlerFunc {
	return func(c *gin.Context) {
		checks := make(map[string]string)

		if err := db.Ping(); err != nil {
			checks["database"] = "unhealthy"
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"checks": checks,
			})
			return
		}
		checks["database"] = "ok"

		if err := redisClient.Ping(context.Background()); err != nil {
			checks["redis"] = "unhealthy"
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status": "unhealthy",
				"checks": checks,
			})
			return
		}
		checks["redis"] = "ok"

		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"checks": checks,
			"time":   time.Now().UTC(),
		})
	}
}
