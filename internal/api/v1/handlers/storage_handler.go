package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// StorageHandler 文件存储 HTTP 处理器
type StorageHandler struct {
	logger         *monitoring.Logger
	storageService service.StorageService
}

func NewStorageHandler(logger *monitoring.Logger, storageService service.StorageService) *StorageHandler {
	return &StorageHandler{logger: logger, storageService: storageService}
}

// Upload 上传文件 POST /api/v1/file/upload
func (h *StorageHandler) Upload(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	fileType := c.PostForm("type")
	if fileType == "" {
		fileType = c.DefaultQuery("type", "image")
	}

	file, err := c.FormFile("file")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "No file uploaded.")
		return
	}

	record, err := h.storageService.Upload(c.Request.Context(), userID, file, fileType)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, record)
}

// Delete 删除文件 DELETE /api/v1/file/:file_id
func (h *StorageHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	fileID := c.Param("file_id")
	if fileID == "" {
		fileID = c.Param("id")
	}
	if fileID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "File ID is required.")
		return
	}

	if err := h.storageService.Delete(c.Request.Context(), userID, fileID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// GetInfo 获取文件信息 GET /api/v1/file/:file_id
func (h *StorageHandler) GetInfo(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	fileID := c.Param("file_id")
	if fileID == "" {
		fileID = c.Param("id")
	}
	if fileID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "File ID is required.")
		return
	}

	record, err := h.storageService.GetInfo(c.Request.Context(), userID, fileID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, record)
}

// GetURL 获取文件访问 URL GET /api/v1/file/:file_id/url
func (h *StorageHandler) GetURL(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	fileID := c.Param("file_id")
	if fileID == "" {
		fileID = c.Param("id")
	}
	if fileID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "File ID is required.")
		return
	}

	url, err := h.storageService.GetURL(c.Request.Context(), userID, fileID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, gin.H{"url": url})
}

// ListFiles 获取文件列表 GET /api/v1/file/list
func (h *StorageHandler) ListFiles(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	page := c.DefaultQuery("page", "1")
	size := c.DefaultQuery("size", "10")
	fileType := c.Query("type")

	p := parseInt(page, 1)
	s := parseInt(size, 10)

	resp, err := h.storageService.ListFiles(c.Request.Context(), userID, fileType, p, s)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// parseInt 解析整数，失败返回默认值
func parseInt(s string, defaultVal int) int {
	val := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return defaultVal
		}
		val = val*10 + int(c-'0')
	}
	if val <= 0 {
		return defaultVal
	}
	return val
}
