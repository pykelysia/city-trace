package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupJourneyRoutes 注册行程和文件夹相关路由
func SetupJourneyRoutes(router *gin.RouterGroup, journeyHandler *handlers.JourneyHandler, folderHandler *handlers.FolderHandler, momentHandler *handlers.MomentHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	journey := router.Group("/journey")
	journey.Use(authMW)
	{
		// 行程管理
		journey.POST("", journeyHandler.Create)
		journey.GET("/list", journeyHandler.GetList)
		journey.GET("/active", journeyHandler.GetActive)
		journey.GET("/:journey_id", journeyHandler.GetByID)
		journey.GET("/:journey_id/detail", journeyHandler.GetDetail)
		journey.GET("/:journey_id/moments", momentHandler.GetListByJourney)
		journey.PATCH("/:journey_id", journeyHandler.Update)
		journey.PATCH("/:journey_id/end", journeyHandler.End)
		journey.DELETE("/:journey_id", journeyHandler.Delete)

		// 文件夹管理
		journey.POST("/folder", folderHandler.Create)
		journey.GET("/folders", folderHandler.GetList)
		journey.GET("/folder/:folder_id", folderHandler.GetDetail)
		journey.PATCH("/folder/:folder_id", folderHandler.Update)
		journey.DELETE("/folder/:folder_id", folderHandler.Delete)
		journey.POST("/folder/:folder_id/move/:journey_id", folderHandler.MoveJourneyIn)
		journey.DELETE("/folder/:folder_id/move/:journey_id", folderHandler.MoveJourneyOut)
	}
}
