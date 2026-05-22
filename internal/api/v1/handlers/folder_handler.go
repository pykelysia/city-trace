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

// FolderHandler 文件夹管理 HTTP 处理器
type FolderHandler struct {
	logger        *monitoring.Logger
	folderService service.FolderService
}

func NewFolderHandler(logger *monitoring.Logger, folderService service.FolderService) *FolderHandler {
	return &FolderHandler{logger: logger, folderService: folderService}
}

// Create 创建文件夹 POST /api/v1/journey/folder
func (h *FolderHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req service.CreateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.folderService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// GetList 获取全部文件夹 GET /api/v1/journey/folders
func (h *FolderHandler) GetList(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	resp, err := h.folderService.GetList(c.Request.Context(), userID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetDetail 获取文件夹详情 GET /api/v1/journey/folder/:folder_id
func (h *FolderHandler) GetDetail(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	folderID := c.Param("folder_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))

	resp, err := h.folderService.GetDetail(c.Request.Context(), userID, folderID, page, size)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Update 更新文件夹 PATCH /api/v1/journey/folder/:folder_id
func (h *FolderHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	folderID := c.Param("folder_id")

	var req service.UpdateFolderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.folderService.Update(c.Request.Context(), userID, folderID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Delete 删除文件夹 DELETE /api/v1/journey/folder/:folder_id
func (h *FolderHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	folderID := c.Param("folder_id")

	if err := h.folderService.Delete(c.Request.Context(), userID, folderID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// MoveJourneyIn 将行程移入文件夹 POST /api/v1/journey/folder/:folder_id/move/:journey_id
func (h *FolderHandler) MoveJourneyIn(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	folderID := c.Param("folder_id")
	journeyID := c.Param("journey_id")

	if err := h.folderService.MoveJourneyIn(c.Request.Context(), userID, folderID, journeyID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// MoveJourneyOut 将行程移出文件夹 DELETE /api/v1/journey/folder/:folder_id/move/:journey_id
func (h *FolderHandler) MoveJourneyOut(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	folderID := c.Param("folder_id")
	journeyID := c.Param("journey_id")

	if err := h.folderService.MoveJourneyOut(c.Request.Context(), userID, folderID, journeyID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}
