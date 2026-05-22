package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// StoryHandler 游记 HTTP 处理器
type StoryHandler struct {
	logger       *monitoring.Logger
	storyService service.StoryService
}

// NewStoryHandler 创建游记处理器
func NewStoryHandler(logger *monitoring.Logger, storyService service.StoryService) *StoryHandler {
	return &StoryHandler{storyService: storyService}
}

// GetUserStories GET /api/v1/stories
func (h *StoryHandler) GetUserStories(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))

	resp, err := h.storyService.GetUserStories(c.Request.Context(), userID, page, size)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetStoryDetail GET /api/v1/stories/:story_id
func (h *StoryHandler) GetStoryDetail(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	if storyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID is required.")
		return
	}

	resp, err := h.storyService.GetStoryDetail(c.Request.Context(), userID, storyID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// PublishStory POST /api/v1/stories/:story_id/publish
func (h *StoryHandler) PublishStory(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	if storyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID is required.")
		return
	}

	resp, err := h.storyService.PublishStory(c.Request.Context(), userID, storyID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// DeleteStory DELETE /api/v1/stories/:story_id
func (h *StoryHandler) DeleteStory(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	if storyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID is required.")
		return
	}

	err := h.storyService.DeleteStory(c.Request.Context(), userID, storyID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// GetStoryStatistics GET /api/v1/stories/statistics
func (h *StoryHandler) GetStoryStatistics(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	resp, err := h.storyService.GetStoryStatistics(c.Request.Context(), userID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetStoryByJourney GET /api/v1/journeys/:journey_id/stories
func (h *StoryHandler) GetStoryByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")
	if journeyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Journey ID is required.")
		return
	}

	resp, err := h.storyService.GetStoryByJourney(c.Request.Context(), userID, journeyID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Create POST /api/v1/stories
func (h *StoryHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req struct {
		JourneyID string `json:"journeyId" binding:"required"`
		Title     string `json:"title" binding:"required"`
		Body      string `json:"body"`
		Style     string `json:"style"`
		Language  string `json:"language"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.storyService.CreateStory(c.Request.Context(), userID, req.JourneyID, req.Title, req.Body, req.Style, req.Language)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// Update PUT /api/v1/stories/:story_id
func (h *StoryHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	if storyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID is required.")
		return
	}

	var req struct {
		Title    *string `json:"title"`
		Body     *string `json:"body"`
		Style    *string `json:"style"`
		Language *string `json:"language"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.storyService.UpdateStory(c.Request.Context(), userID, storyID, req.Title, req.Body, req.Style, req.Language)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// LinkMoment POST /api/v1/stories/:story_id/moments
func (h *StoryHandler) LinkMoment(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	if storyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID is required.")
		return
	}

	var req struct {
		MomentID  string `json:"momentId" binding:"required"`
		Position  int    `json:"position"`
		UsageType string `json:"usageType"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	usageType := models.MomentUsageType(req.UsageType)
	err := h.storyService.LinkMoment(c.Request.Context(), userID, storyID, req.MomentID, req.Position, usageType)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// UnlinkMoment DELETE /api/v1/stories/:story_id/moments/:moment_id
func (h *StoryHandler) UnlinkMoment(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	momentID := c.Param("moment_id")
	if storyID == "" || momentID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID and Moment ID are required.")
		return
	}

	err := h.storyService.UnlinkMoment(c.Request.Context(), userID, storyID, momentID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// UpdateMomentOrder PUT /api/v1/stories/:story_id/moments/order
func (h *StoryHandler) UpdateMomentOrder(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	storyID := c.Param("story_id")
	if storyID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Story ID is required.")
		return
	}

	var req struct {
		Orders map[string]int `json:"orders" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	err := h.storyService.UpdateMomentOrder(c.Request.Context(), userID, storyID, req.Orders)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}
