// Package main CityTrace 后端服务入口
//
// 启动流程：
//  1. 加载配置（config/{env}.yaml）
//  2. 初始化 PostgreSQL 连接池
//  3. 初始化 Redis 连接池
//  4. 构建 Gin 路由（含中间件链）
//  5. 启动 HTTP 服务器
//  6. 监听 SIGINT/SIGTERM 实现优雅关闭
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/routes"
	"city-trace/internal/infrastructure/cache"
	"city-trace/internal/infrastructure/database"
	"city-trace/internal/infrastructure/storage"
	"city-trace/internal/repository/postgres"
	"city-trace/internal/repository/redis"
	"city-trace/internal/service"
	ai "city-trace/internal/service/ai"
	geocodingclient "city-trace/internal/service/geocoding"
	weatherclient "city-trace/internal/service/weather"
	ws "city-trace/internal/websocket"
	"city-trace/pkg/config"
)

func main() {
	cfg, err := config.LoadConfig(getEnvOrDefault("ENV", "dev"))
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}
	defer redisClient.Close()

	// 初始化存储客户端
	storageClient, err := storage.NewStorageClient(&cfg.Storage)
	if err != nil {
		log.Fatalf("Failed to initialize storage client: %v", err)
	}

	// 初始化 Repository
	userRepo := postgres.NewUserRepository(db)
	journeyRepo := postgres.NewJourneyRepository(db)
	folderRepo := postgres.NewFolderRepository(db)
	momentRepo := postgres.NewMomentRepository(db)
	storyRepo := postgres.NewStoryRepository(db)
	storyMomentRepo := postgres.NewStoryMomentRepository(db)
	aiRepo := postgres.NewAIRepository(db)
	trajectoryRepo := postgres.NewTrajectoryRepository(db)
	geoRepo := postgres.NewGeoRepository(db)
	userBehaviorRepo := postgres.NewUserBehaviorRepository(db, nil)
	roomRepo := postgres.NewRoomRepository(db)

	// 初始化缓存
	fileCache := redis.NewFileCache(redisClient)
	geoCache := redis.NewGeoCache(redisClient)
	geoCache.SetConfig(&cfg.Geocoding.CacheConfig)

	// 初始化 AI 组件
	aiBackend := ai.NewAIBackendClient(&cfg.AI)
	aiQueue := ai.NewTaskQueue(redisClient.Client, &cfg.AIQueue, aiBackend)
	aiQueue.StartConsumer()

	geocodingClient := geocodingclient.NewClient(&cfg.Geocoding)
	weatherClient := weatherclient.NewClient(&cfg.Weather)

	// 初始化 Service
	authService := service.NewAuthService(userRepo, folderRepo, storageClient, &cfg.Auth)
	journeyService := service.NewJourneyService(journeyRepo, folderRepo, trajectoryRepo)
	folderService := service.NewFolderService(folderRepo, journeyRepo)
	storageService := service.NewStorageService(fileCache, storageClient, &cfg.Storage)
	momentService := service.NewMomentService(momentRepo, journeyRepo, storageService)
	aiService := service.NewAIService(aiRepo, journeyRepo, momentRepo, aiBackend, aiQueue)
	contextService := service.NewContextService(geocodingClient, weatherClient, geoCache)
	storyService := service.NewStoryService(storyRepo, storyMomentRepo, journeyRepo, momentRepo)
	trajectoryService := service.NewTrajectoryService(trajectoryRepo, journeyRepo)
	hotspotService := service.NewHotspotService(geoRepo, userBehaviorRepo, redisClient, nil)

	// 初始化 WebSocket Hub
	wsHub := ws.NewHub()
	wsHub.SetRoomRepository(roomRepo)
	go wsHub.Run()

	// 初始化 Handler
	authHandler := handlers.NewAuthHandler(authService)
	journeyHandler := handlers.NewJourneyHandler(journeyService)
	folderHandler := handlers.NewFolderHandler(folderService)
	storageHandler := handlers.NewStorageHandler(storageService)
	momentHandler := handlers.NewMomentHandler(momentService)
	aiHandler := handlers.NewAIHandler(aiService)
	geoContextHandler := handlers.NewGeoContextHandler(contextService)
	storyHandler := handlers.NewStoryHandler(storyService)
	trajectoryHandler := handlers.NewTrajectoryHandler(trajectoryService)
	geoHotspotHandler := handlers.NewGeoHotspotHandler(hotspotService)

	// 创建令牌解析函数（供中间件使用）
	parseToken := routes.NewTokenParser(authService)
	wsHandler := handlers.NewWebSocketHandler(wsHub, parseToken)
	wsHandler.SetRoomRepository(roomRepo)
	wsHandler.SetJourneyRepository(journeyRepo)

	router := routes.SetupRouter(db, redisClient, cfg, authHandler, journeyHandler, folderHandler, storageHandler, momentHandler, aiHandler, geoContextHandler, wsHandler, trajectoryHandler, geoHotspotHandler, parseToken, storyHandler)

	readTimeout, _ := time.ParseDuration(cfg.Server.ReadTimeout)
	writeTimeout, _ := time.ParseDuration(cfg.Server.WriteTimeout)

	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
	}

	go func() {
		log.Printf("Starting server on %s:%d", cfg.Server.Host, cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	shutdownTimeout, _ := time.ParseDuration(cfg.Server.ShutdownTimeout)
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
