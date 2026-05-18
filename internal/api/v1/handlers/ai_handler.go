package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// AIHandler AI 服务 HTTP 处理器
type AIHandler struct {
	aiService service.AIService
}

func NewAIHandler(aiService service.AIService) *AIHandler {
	return &AIHandler{aiService: aiService}
}

// GenerateNote POST /api/v1/ai/generate/note
func (h *AIHandler) GenerateNote(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req struct {
		JourneyID string `json:"journeyId" binding:"required"`
		Style     string `json:"style" binding:"required"`
		Prompt    string `json:"prompt"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters. journeyId and style are required.")
		return
	}

	resp, err := h.aiService.GenerateNote(c.Request.Context(), userID, req.JourneyID, req.Style, req.Prompt)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// AnalyzeImage POST /api/v1/ai/analyze/image
func (h *AIHandler) AnalyzeImage(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req struct {
		MomentID string `json:"momentId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "momentId is required.")
		return
	}

	resp, err := h.aiService.AnalyzeImage(c.Request.Context(), userID, req.MomentID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// AnalyzeAudio POST /api/v1/ai/analyze/audio
func (h *AIHandler) AnalyzeAudio(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req struct {
		MomentID string `json:"momentId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "momentId is required.")
		return
	}

	resp, err := h.aiService.AnalyzeAudio(c.Request.Context(), userID, req.MomentID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetModels GET /api/v1/ai/models
func (h *AIHandler) GetModels(c *gin.Context) {
	resp, err := h.aiService.GetModels(c.Request.Context())
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetStatus GET /api/v1/ai/status
func (h *AIHandler) GetStatus(c *gin.Context) {
	resp, err := h.aiService.GetStatus(c.Request.Context())
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// CreateTask POST /api/v1/ai/task
func (h *AIHandler) CreateTask(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req service.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.aiService.CreateTask(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// GetTaskStatus GET /api/v1/ai/task/:task_id
func (h *AIHandler) GetTaskStatus(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	taskID := c.Param("task_id")
	resp, err := h.aiService.GetTaskStatus(c.Request.Context(), userID, taskID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// ListTasks GET /api/v1/ai/tasks
func (h *AIHandler) ListTasks(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	resp, err := h.aiService.ListTasks(c.Request.Context(), userID, page, size)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetTaskStats GET /api/v1/ai/task/stats
func (h *AIHandler) GetTaskStats(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	resp, err := h.aiService.GetTaskStats(c.Request.Context(), userID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}
