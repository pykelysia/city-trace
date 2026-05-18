package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// MomentHandler 瞬间管理 HTTP 处理器
type MomentHandler struct {
	momentService service.MomentService
}

func NewMomentHandler(momentService service.MomentService) *MomentHandler {
	return &MomentHandler{momentService: momentService}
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
