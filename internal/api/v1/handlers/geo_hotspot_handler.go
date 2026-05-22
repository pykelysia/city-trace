package handlers

import (
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// GeoHotspotHandler 地理热点 HTTP 处理器
type GeoHotspotHandler struct {
	logger         *monitoring.Logger
	hotspotService service.HotspotService
}

// NewGeoHotspotHandler 创建地理热点处理器
func NewGeoHotspotHandler(logger *monitoring.Logger, hotspotService service.HotspotService) *GeoHotspotHandler {
	return &GeoHotspotHandler{hotspotService: hotspotService}
}

// GetNearbyHotspots GET /api/v1/geo/hotspots/nearby?lat=&lon=&radius=&limit=
func (h *GeoHotspotHandler) GetNearbyHotspots(c *gin.Context) {
	latStr := strings.TrimSpace(c.Query("lat"))
	lonStr := strings.TrimSpace(c.Query("lon"))
	if latStr == "" || lonStr == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "lat and lon are required.")
		return
	}

	lat, err := strconv.ParseFloat(latStr, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "invalid lat.")
		return
	}
	lon, err := strconv.ParseFloat(lonStr, 64)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "invalid lon.")
		return
	}

	radius := 5.0
	if radiusStr := strings.TrimSpace(c.Query("radius")); radiusStr != "" {
		if v, err := strconv.ParseFloat(radiusStr, 64); err == nil && v > 0 {
			radius = v
		}
	}

	limit := 20
	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = int(math.Min(float64(v), 100))
		}
	}

	hotspots, err := h.hotspotService.GetNearbyHotspots(c.Request.Context(), lat, lon, radius, limit)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}

// SearchHotspots GET /api/v1/geo/hotspots/search?keyword=&limit=
func (h *GeoHotspotHandler) SearchHotspots(c *gin.Context) {
	keyword := strings.TrimSpace(c.Query("keyword"))
	if keyword == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "keyword is required.")
		return
	}

	limit := 20
	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = int(math.Min(float64(v), 100))
		}
	}

	hotspots, err := h.hotspotService.SearchHotspots(c.Request.Context(), keyword, limit)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}

// GetHotspotDetails GET /api/v1/geo/hotspots/:id
func (h *GeoHotspotHandler) GetHotspotDetails(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "id is required.")
		return
	}

	detail, err := h.hotspotService.GetHotspotByID(c.Request.Context(), id)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, detail)
}

// GetHotspotsByCategory GET /api/v1/geo/hotspots/categories/:category?limit=
func (h *GeoHotspotHandler) GetHotspotsByCategory(c *gin.Context) {
	category := c.Param("category")
	if category == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "category is required.")
		return
	}

	limit := 20
	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = int(math.Min(float64(v), 100))
		}
	}

	hotspots, err := h.hotspotService.GetHotspotsByCategory(c.Request.Context(), category, limit)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}

// GetCategories GET /api/v1/geo/categories
func (h *GeoHotspotHandler) GetCategories(c *gin.Context) {
	categories, err := h.hotspotService.GetCategories(c.Request.Context())
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, categories)
}

// GetHotspotStats GET /api/v1/geo/stats
func (h *GeoHotspotHandler) GetHotspotStats(c *gin.Context) {
	stats, err := h.hotspotService.GetHotspotStats(c.Request.Context())
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, stats)
}

// GetPersonalizedRecommendations GET /api/v1/geo/recommendations?limit=
func (h *GeoHotspotHandler) GetPersonalizedRecommendations(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	limit := 20
	if limitStr := strings.TrimSpace(c.Query("limit")); limitStr != "" {
		if v, err := strconv.Atoi(limitStr); err == nil && v > 0 {
			limit = int(math.Min(float64(v), 100))
		}
	}

	hotspots, err := h.hotspotService.GetPersonalizedRecommendations(c.Request.Context(), userID, limit)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}

// GetHotspotsByArea GET /geo/hotspots/area?minLat=&maxLat=&minLon=&maxLon=
func (h *GeoHotspotHandler) GetHotspotsByArea(c *gin.Context) {
	minLat := strings.TrimSpace(c.Query("minLat"))
	maxLat := strings.TrimSpace(c.Query("maxLat"))
	minLon := strings.TrimSpace(c.Query("minLon"))
	maxLon := strings.TrimSpace(c.Query("maxLon"))

	if minLat == "" || maxLat == "" || minLon == "" || maxLon == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "minLat, maxLat, minLon, maxLon are required.")
		return
	}

	hotspots, err := h.hotspotService.GetHotspotsByArea(c.Request.Context(), minLat, maxLat, minLon, maxLon)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}

// GetRecommendedHotspots GET /geo/hotspots/recommended?lat=&lon=&limit=
func (h *GeoHotspotHandler) GetRecommendedHotspots(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	lat := strings.TrimSpace(c.Query("lat"))
	lon := strings.TrimSpace(c.Query("lon"))
	limitStr := c.DefaultQuery("limit", "10")

	if lat == "" || lon == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "lat and lon are required.")
		return
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	hotspots, err := h.hotspotService.GetRecommendedHotspots(c.Request.Context(), userID, lat, lon, limit)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}

// RecordVisit POST /geo/hotspots/:id/visit
func (h *GeoHotspotHandler) RecordVisit(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	hotspotID := c.Param("id")
	if hotspotID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "id is required.")
		return
	}

	err := h.hotspotService.RecordVisit(c.Request.Context(), userID, hotspotID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// GetPopularHotspots GET /geo/hotspots/popular?lat=&lon=&radius=&limit=
func (h *GeoHotspotHandler) GetPopularHotspots(c *gin.Context) {
	lat := strings.TrimSpace(c.Query("lat"))
	lon := strings.TrimSpace(c.Query("lon"))
	radiusStr := c.DefaultQuery("radius", "5.0")
	limitStr := c.DefaultQuery("limit", "20")

	radius, err := strconv.ParseFloat(radiusStr, 64)
	if err != nil || radius < 0 {
		radius = 5.0
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}
	limit = int(math.Min(float64(limit), 100))

	hotspots, err := h.hotspotService.GetPopularHotspots(c.Request.Context(), lat, lon, radius, limit)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, hotspots)
}
