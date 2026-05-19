package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupStoryRoutes 注册游记相关路由
//
// 注意: /statistics 必须在 /:story_id 之前注册，否则 Gin 会将 "statistics"
// 解析为 story_id 参数。
func SetupStoryRoutes(router *gin.RouterGroup, storyHandler *handlers.StoryHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	// /api/v1/stories
	stories := router.Group("/stories")
	stories.Use(authMW)
	{
		// 创建游记
		stories.POST("", storyHandler.Create)
		// 获取游记列表
		stories.GET("", storyHandler.GetUserStories)
		// 统计（必须在 :story_id 之前注册）
		stories.GET("/statistics", storyHandler.GetStoryStatistics)
		// 获取/更新/删除单个游记
		stories.GET("/:story_id", storyHandler.GetStoryDetail)
		stories.PUT("/:story_id", storyHandler.Update)
		stories.DELETE("/:story_id", storyHandler.DeleteStory)
		// 游记瞬间关联管理
		stories.POST("/:story_id/moments", storyHandler.LinkMoment)
		stories.DELETE("/:story_id/moments/:moment_id", storyHandler.UnlinkMoment)
		stories.PUT("/:story_id/moments/order", storyHandler.UpdateMomentOrder)
	}

	// /api/v1/journeys/:journey_id/stories
	router.GET("/journeys/:journey_id/stories", authMW, storyHandler.GetStoryByJourney)
}
