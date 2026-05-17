package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupStorageRoutes 注册文件存储相关路由
func SetupStorageRoutes(router *gin.RouterGroup, storageHandler *handlers.StorageHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	file := router.Group("/file")
	file.Use(authMW)
	{
		file.POST("/upload", storageHandler.Upload)
		file.DELETE("/:file_id", storageHandler.Delete)
		file.GET("/:file_id", storageHandler.GetInfo)
		file.GET("/:file_id/url", storageHandler.GetURL)
		file.GET("/list", storageHandler.ListFiles)
	}
}
