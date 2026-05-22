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

// JourneyHandler 行程管理 HTTP 处理器
type JourneyHandler struct {
	logger         *monitoring.Logger
	journeyService service.JourneyService
}

func NewJourneyHandler(logger *monitoring.Logger, journeyService service.JourneyService) *JourneyHandler {
	return &JourneyHandler{logger: logger, journeyService: journeyService}
}

// Create 创建行程 POST /api/v1/journey
func (h *JourneyHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req service.CreateJourneyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.journeyService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// GetByID 获取行程详情 GET /api/v1/journey/:journey_id
func (h *JourneyHandler) GetByID(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	resp, err := h.journeyService.GetByID(c.Request.Context(), userID, journeyID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetList 获取行程列表 GET /api/v1/journey/list
func (h *JourneyHandler) GetList(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	timeAscend, _ := strconv.ParseBool(c.DefaultQuery("timeAscend", "false"))

	req := &service.JourneyListRequest{
		Page:       page,
		Size:       size,
		TimeAscend: timeAscend,
	}

	if folderID := c.Query("folderId"); folderID != "" {
		req.FolderID = &folderID
	}
	if keyword := c.Query("keyword"); keyword != "" {
		req.Keyword = &keyword
	}

	resp, err := h.journeyService.GetList(c.Request.Context(), userID, req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Update 更新行程 PATCH /api/v1/journey/:journey_id
func (h *JourneyHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	var req service.UpdateJourneyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.journeyService.Update(c.Request.Context(), userID, journeyID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// End 结束行程 PATCH /api/v1/journey/:journey_id/end
func (h *JourneyHandler) End(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	var body struct {
		Description string `json:"description"`
	}
	// 忽略 bind 错误，description 可选
	_ = c.ShouldBindJSON(&body)

	resp, err := h.journeyService.End(c.Request.Context(), userID, journeyID, body.Description)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetActive 获取用户当前进行中的行程 GET /api/v1/journey/active
func (h *JourneyHandler) GetActive(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	resp, err := h.journeyService.GetActive(c.Request.Context(), userID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetDetail 获取行程完整详情（含瞬间和轨迹） GET /api/v1/journey/:journey_id/detail
func (h *JourneyHandler) GetDetail(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	resp, err := h.journeyService.GetDetail(c.Request.Context(), userID, journeyID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Delete 删除行程 DELETE /api/v1/journey/:journey_id
func (h *JourneyHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	if err := h.journeyService.Delete(c.Request.Context(), userID, journeyID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}
