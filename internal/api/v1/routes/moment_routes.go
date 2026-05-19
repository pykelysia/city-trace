package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupMomentRoutes 注册瞬间管理路由
func SetupMomentRoutes(router *gin.RouterGroup, momentHandler *handlers.MomentHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	moment := router.Group("/journey/moment")
	moment.Use(authMW)
	{
		moment.POST("", momentHandler.Create)
		moment.POST("/presigned-url", momentHandler.GetPresignedURL)
		moment.GET("/:moment_id", momentHandler.GetByID)
		moment.PATCH("/:moment_id", momentHandler.Update)
		moment.DELETE("/:moment_id", momentHandler.Delete)
	}
}
