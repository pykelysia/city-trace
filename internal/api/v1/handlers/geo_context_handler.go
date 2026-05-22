package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// GeoContextHandler 地理与上下文 HTTP 处理器
type GeoContextHandler struct {
	logger     *monitoring.Logger
	ctxService *service.ContextService
}

func NewGeoContextHandler(logger *monitoring.Logger, ctxService *service.ContextService) *GeoContextHandler {
	return &GeoContextHandler{logger: logger, ctxService: ctxService}
}

// GetGeoLocation GET /api/v1/context/geo
func (h *GeoContextHandler) GetGeoLocation(c *gin.Context) {
	lat := strings.TrimSpace(c.Query("lat"))
	lon := strings.TrimSpace(c.Query("lon"))
	if lat == "" || lon == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "lat and lon are required.")
		return
	}

	loc, err := h.ctxService.GetGeoLocation(c.Request.Context(), lat, lon)
	if err != nil {
		HandleServiceError(c, service.NewGeoError(err))
		return
	}

	response.Success(c, loc)
}

// GetWeather GET /api/v1/context/weather
func (h *GeoContextHandler) GetWeather(c *gin.Context) {
	location := strings.TrimSpace(c.Query("location"))
	lat := strings.TrimSpace(c.Query("lat"))
	lon := strings.TrimSpace(c.Query("lon"))

	var (
		weather *service.WeatherResponse
		err     error
	)

	switch {
	case location != "":
		weather, err = h.ctxService.GetWeather(c.Request.Context(), location)
	case lat != "" && lon != "":
		weather, err = h.ctxService.GetWeatherByCoord(c.Request.Context(), lat, lon)
	default:
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "location or lat/lon is required.")
		return
	}

	if err != nil {
		HandleServiceError(c, service.NewWeatherError(err))
		return
	}

	response.Success(c, weather)
}

// Geocode GET /api/v1/geocoding/geo
func (h *GeoContextHandler) Geocode(c *gin.Context) {
	address := strings.TrimSpace(c.Query("address"))
	city := strings.TrimSpace(c.Query("city"))
	if address == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "address is required.")
		return
	}

	result, err := h.ctxService.Geocode(c.Request.Context(), address, city)
	if err != nil {
		HandleServiceError(c, service.NewGeoError(err))
		return
	}

	response.Success(c, result)
}

// ReverseGeocode GET /api/v1/geocoding/reverse
func (h *GeoContextHandler) ReverseGeocode(c *gin.Context) {
	lat := strings.TrimSpace(c.Query("lat"))
	lon := strings.TrimSpace(c.Query("lon"))
	if lat == "" || lon == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "lat and lon are required.")
		return
	}

	result, err := h.ctxService.ReverseGeocode(c.Request.Context(), lat, lon)
	if err != nil {
		HandleServiceError(c, service.NewGeoError(err))
		return
	}

	response.Success(c, result)
}

// Direction GET /api/v1/geocoding/direction
func (h *GeoContextHandler) Direction(c *gin.Context) {
	origin := strings.TrimSpace(c.Query("origin"))
	destination := strings.TrimSpace(c.Query("destination"))
	if origin == "" || destination == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "origin and destination are required.")
		return
	}

	result, err := h.ctxService.Direction(c.Request.Context(), origin, destination)
	if err != nil {
		HandleServiceError(c, service.NewGeoError(err))
		return
	}

	response.Success(c, result)
}

// CalculateDistance GET /api/v1/geocoding/distance
func (h *GeoContextHandler) CalculateDistance(c *gin.Context) {
	lat1, _ := strconv.ParseFloat(c.Query("lat1"), 64)
	lng1, _ := strconv.ParseFloat(c.Query("lng1"), 64)
	lat2, _ := strconv.ParseFloat(c.Query("lat2"), 64)
	lng2, _ := strconv.ParseFloat(c.Query("lng2"), 64)
	if lat1 == 0 || lng1 == 0 || lat2 == 0 || lng2 == 0 {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "lat1, lng1, lat2, lng2 are required.")
		return
	}

	result, err := h.ctxService.CalculateDistance(c.Request.Context(), lat1, lng1, lat2, lng2)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, result)
}

// PlaceSearch GET /api/v1/geocoding/place
func (h *GeoContextHandler) PlaceSearch(c *gin.Context) {
	keywords := strings.TrimSpace(c.Query("keywords"))
	if keywords == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "keywords is required.")
		return
	}

	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "20")

	p, err := parseIntParam(page, 1)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "invalid page.")
		return
	}
	s, err := parseIntParam(size, 1)
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "invalid size.")
		return
	}

	result, err := h.ctxService.PlaceSearch(c.Request.Context(), keywords, p, s)
	if err != nil {
		HandleServiceError(c, service.NewGeoError(err))
		return
	}

	response.Success(c, result)
}

func parseIntParam(val string, defaultVal int) (int, error) {
	if val == "" {
		return defaultVal, nil
	}
	var n int
	_, err := fmt.Sscanf(val, "%d", &n)
	if err != nil || n < 1 {
		return defaultVal, fmt.Errorf("invalid int: %s", val)
	}
	return n, nil
}
