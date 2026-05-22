package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupAIRoutes 注册 AI 服务路由
func SetupAIRoutes(router *gin.RouterGroup, aiHandler *handlers.AIHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	ai := router.Group("/ai")
	{
		// 公开端点
		ai.GET("/models", aiHandler.GetModels)
		ai.GET("/status", aiHandler.GetStatus)

		// 需认证的端点
		aiAuth := ai.Group("")
		aiAuth.Use(authMW)
		{
			aiAuth.POST("/generate/note", aiHandler.GenerateNote)
			aiAuth.POST("/analyze/image", aiHandler.AnalyzeImage)
			aiAuth.POST("/analyze/audio", aiHandler.AnalyzeAudio)

			// 任务管理
			aiAuth.POST("/task", aiHandler.CreateTask)
			aiAuth.GET("/task/:task_id", aiHandler.GetTaskStatus)
			aiAuth.GET("/tasks", aiHandler.ListTasks)
			aiAuth.GET("/task/stats", aiHandler.GetTaskStats)

			// 行程摘要与档案评价
			aiAuth.POST("/summarize/trip", aiHandler.SummarizeTrip)
			aiAuth.POST("/analyze/profile", aiHandler.AnalyzeProfile)

			// 流式生成
			aiAuth.POST("/generate/note/stream", aiHandler.GenerateNoteStream)
		}
	}
}
