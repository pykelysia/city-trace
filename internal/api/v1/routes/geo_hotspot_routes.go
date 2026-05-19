package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
)

// SetupGeoHotspotRoutes 注册地理热点相关路由
func SetupGeoHotspotRoutes(router *gin.RouterGroup, geoHotspotHandler *handlers.GeoHotspotHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	geo := router.Group("/geo")
	{
		// 公共端点（无需认证）
		geo.GET("/hotspots/nearby", geoHotspotHandler.GetNearbyHotspots)
		geo.GET("/hotspots/search", geoHotspotHandler.SearchHotspots)
		geo.GET("/hotspots/:id", geoHotspotHandler.GetHotspotDetails)
		geo.GET("/hotspots/categories/:category", geoHotspotHandler.GetHotspotsByCategory)
		geo.GET("/categories", geoHotspotHandler.GetCategories)
		geo.GET("/stats", geoHotspotHandler.GetHotspotStats)
		geo.GET("/hotspots/area", geoHotspotHandler.GetHotspotsByArea)
		geo.GET("/hotspots/popular", geoHotspotHandler.GetPopularHotspots)

		// 需认证的端点
		geo.GET("/recommendations", authMW, geoHotspotHandler.GetPersonalizedRecommendations)
		geo.GET("/hotspots/recommended", authMW, geoHotspotHandler.GetRecommendedHotspots)
		geo.POST("/hotspots/:id/visit", authMW, geoHotspotHandler.RecordVisit)
	}
}
