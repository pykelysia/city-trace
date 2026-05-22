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

	// 兼容路由 /api/v1/storage/...（参考项目路径）
	storage := router.Group("/storage")
	storage.Use(authMW)
	{
		storage.POST("/upload", storageHandler.Upload)
		storage.DELETE("/:id", storageHandler.Delete)
		storage.GET("/:id", storageHandler.GetInfo)
		storage.GET("/:id/url", storageHandler.GetURL)

		// 兼容路由 /api/v1/storage/files/...（参考项目标准路径）
		storage.GET("/files", storageHandler.ListFiles)
		storage.GET("/files/:id", storageHandler.GetInfo)
		storage.GET("/files/:id/url", storageHandler.GetURL)
		storage.DELETE("/files/:id", storageHandler.Delete)
	}
}
