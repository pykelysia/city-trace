package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupTrajectoryRoutes 注册轨迹相关路由
func SetupTrajectoryRoutes(router *gin.RouterGroup, handler *handlers.TrajectoryHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	// 新版路由 /api/v1/trajectories/...
	// 注意：/active 必须在 /:id 之前注册以避免 Gin 参数冲突
	t := router.Group("/trajectories")
	t.Use(authMW)
	{
		t.GET("/active", handler.GetActiveRecording)

		t.POST("", handler.Create)
		t.GET("", handler.GetList)
		t.GET("/:id", handler.GetByID)
		t.PUT("/:id", handler.Update)
		t.DELETE("/:id", handler.Delete)

		t.POST("/:id/start", handler.StartRecording)
		t.POST("/:id/stop", handler.StopRecording)
		t.POST("/:id/points", handler.AddPoint)
		t.GET("/:id/points", handler.GetPoints)
		t.GET("/:id/stats", handler.GetStats)
		t.POST("/:id/process", handler.ProcessTrajectory)
	}

	// 向后兼容路由 /api/v1/trajectory/...（使用 :trajectory_id 参数）
	// 注意：固定路径必须在参数路径之前注册
	legacy := router.Group("/trajectory")
	legacy.Use(authMW)
	{
		legacy.POST("", handler.Create)
		legacy.GET("/list", handler.GetList)
		legacy.GET("/stats", handler.GetStats)
		legacy.GET("/:trajectory_id", handler.GetByID)
		legacy.PATCH("/:trajectory_id", handler.Update)
		legacy.DELETE("/:trajectory_id", handler.Delete)
		legacy.POST("/:trajectory_id/points", handler.AddPoint)
		legacy.GET("/:trajectory_id/points", handler.GetPoints)
		legacy.GET("/:trajectory_id/points", handler.GetPoints)
	}
}

// SetupJourneyTrajectoryRoutes 基于行程 ID 的兼容路由 journeys (复数)
func SetupJourneyTrajectoryRoutes(router *gin.RouterGroup, handler *handlers.TrajectoryHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)
	byJourney := router.Group("/journeys/:journey_id/trajectory")
	byJourney.Use(authMW)
	{
		byJourney.POST("", handler.CreateByJourney)
		byJourney.GET("", handler.ListByJourney)
		byJourney.PUT("/process", handler.ProcessByJourney)
		byJourney.GET("/stats", handler.StatsByJourney)
		byJourney.DELETE("", handler.DeleteByJourney)
	}

	pointByJourney := router.Group("/journey/:journey_id")
	pointByJourney.Use(authMW)
	{
		pointByJourney.POST("/points", handler.UploadPointsByJourney)
	}
}
