package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// MomentHandler 瞬间管理 HTTP 处理器
type MomentHandler struct {
	logger        *monitoring.Logger
	momentService service.MomentService
}

func NewMomentHandler(logger *monitoring.Logger, momentService service.MomentService) *MomentHandler {
	return &MomentHandler{logger: logger, momentService: momentService}
}

// Create 创建瞬间 POST /api/v1/journey/moment
func (h *MomentHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req service.CreateMomentRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters: "+err.Error())
		return
	}

	resp, err := h.momentService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// GetByID 获取瞬间详情 GET /api/v1/journey/moment/:moment_id
func (h *MomentHandler) GetByID(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	momentID := c.Param("moment_id")
	if momentID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Moment ID is required.")
		return
	}

	resp, err := h.momentService.GetByID(c.Request.Context(), userID, momentID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Update 更新瞬间 PATCH /api/v1/journey/moment/:moment_id
func (h *MomentHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	momentID := c.Param("moment_id")
	if momentID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Moment ID is required.")
		return
	}

	var req service.UpdateMomentRequest
	if err := c.ShouldBind(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.momentService.Update(c.Request.Context(), userID, momentID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetListByJourney 获取行程下的瞬间列表 GET /api/v1/journey/:journey_id/moments
func (h *MomentHandler) GetListByJourney(c *gin.Context) {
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

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	resp, err := h.momentService.GetListByJourney(c.Request.Context(), userID, journeyID, page, size)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetPresignedURL 获取文件预签名 URL POST /api/v1/journey/moment/presigned-url
func (h *MomentHandler) GetPresignedURL(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req struct {
		FileID string `json:"fileId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "File ID is required.")
		return
	}

	url, err := h.momentService.GetPresignedURL(c.Request.Context(), userID, req.FileID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, gin.H{"url": url})
}

// Delete 删除瞬间 DELETE /api/v1/journey/moment/:moment_id
func (h *MomentHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	momentID := c.Param("moment_id")
	if momentID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Moment ID is required.")
		return
	}

	if err := h.momentService.Delete(c.Request.Context(), userID, momentID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}
