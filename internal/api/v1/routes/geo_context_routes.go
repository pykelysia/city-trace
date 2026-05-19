package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
)

// SetupGeoContextRoutes 注册地理/上下文路由
// 无需认证的公开接口
func SetupGeoContextRoutes(v1 *gin.RouterGroup, h *handlers.GeoContextHandler) {
	// Context 服务（OpenAPI 定义）
	v1.GET("/context/geo", h.GetGeoLocation)
	v1.GET("/context/weather", h.GetWeather)

	// 地理编码补充接口
	v1.GET("/geocoding/geo", h.Geocode)
	v1.GET("/geocoding/reverse", h.ReverseGeocode)
	v1.GET("/geocoding/direction", h.Direction)
	v1.GET("/geocoding/place", h.PlaceSearch)
	v1.GET("/geocoding/distance", h.CalculateDistance)

	// 兼容路径别名（参考项目标准路径）
	v1.GET("/geocoding/geocode", h.Geocode)
	v1.GET("/geocoding/reverse-geocode", h.ReverseGeocode)
	v1.GET("/geocoding/directions", h.Direction)
	v1.GET("/geocoding/places", h.PlaceSearch)
}
