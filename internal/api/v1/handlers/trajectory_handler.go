package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// TrajectoryHandler 轨迹管理 HTTP 处理器
type TrajectoryHandler struct {
	logger            *monitoring.Logger
	trajectoryService service.TrajectoryService
}

// NewTrajectoryHandler 创建轨迹处理器
func NewTrajectoryHandler(logger *monitoring.Logger, trajectoryService service.TrajectoryService) *TrajectoryHandler {
	return &TrajectoryHandler{trajectoryService: trajectoryService}
}

// Create 创建轨迹 POST /api/v1/trajectories
func (h *TrajectoryHandler) Create(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req models.CreateTrajectoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.trajectoryService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// GetByID 获取轨迹详情 GET /api/v1/trajectories/:id
// 也兼容旧版 GET /api/v1/trajectory/:trajectory_id
func (h *TrajectoryHandler) GetByID(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")
	if trajectoryID == "" {
		trajectoryID = c.Param("trajectory_id")
	}

	resp, err := h.trajectoryService.GetByID(c.Request.Context(), userID, trajectoryID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetList 获取轨迹列表 GET /api/v1/trajectories
func (h *TrajectoryHandler) GetList(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	page, _ := parseIntParam(c.DefaultQuery("page", "1"), 1)
	size, _ := parseIntParam(c.DefaultQuery("size", "10"), 10)

	// 如果提供了 journeyId 查询参数，则按行程筛选
	journeyID := c.Query("journeyId")
	if journeyID != "" {
		resp, err := h.trajectoryService.ListByJourneyID(c.Request.Context(), userID, journeyID, page, size)
		if err != nil {
			HandleServiceError(c, err)
			return
		}
		response.Success(c, resp)
		return
	}

	resp, err := h.trajectoryService.GetList(c.Request.Context(), userID, page, size)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Update 更新轨迹 PUT /api/v1/trajectories/:id
// 也兼容旧版 PATCH /api/v1/trajectory/:trajectory_id
func (h *TrajectoryHandler) Update(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")
	if trajectoryID == "" {
		trajectoryID = c.Param("trajectory_id")
	}

	var req models.CreateTrajectoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.trajectoryService.Update(c.Request.Context(), userID, trajectoryID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// Delete 删除轨迹 DELETE /api/v1/trajectories/:id
// 也兼容旧版 DELETE /api/v1/trajectory/:trajectory_id
func (h *TrajectoryHandler) Delete(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")
	if trajectoryID == "" {
		trajectoryID = c.Param("trajectory_id")
	}

	if err := h.trajectoryService.Delete(c.Request.Context(), userID, trajectoryID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// StartRecording 开始录制 POST /api/v1/trajectories/:id/start
func (h *TrajectoryHandler) StartRecording(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req models.CreateTrajectoryRequest
	_ = c.ShouldBindJSON(&req)

	resp, err := h.trajectoryService.StartRecording(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// StopRecording 停止录制 POST /api/v1/trajectories/:id/stop
func (h *TrajectoryHandler) StopRecording(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")

	resp, err := h.trajectoryService.StopRecording(c.Request.Context(), userID, trajectoryID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetActiveRecording 获取活跃录制 GET /api/v1/trajectories/active
func (h *TrajectoryHandler) GetActiveRecording(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	resp, err := h.trajectoryService.GetActiveRecording(c.Request.Context(), userID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// AddPoint 添加轨迹点 POST /api/v1/trajectories/:id/points
// 也兼容旧版 POST /api/v1/trajectory/:trajectory_id/points
func (h *TrajectoryHandler) AddPoint(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")
	if trajectoryID == "" {
		trajectoryID = c.Param("trajectory_id")
	}

	var req models.BatchUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	// 单个点使用 AddPoint，多个点使用 BatchUpload
	if len(req.Points) == 1 {
		if err := h.trajectoryService.AddPoint(c.Request.Context(), userID, trajectoryID, &req.Points[0]); err != nil {
			HandleServiceError(c, err)
			return
		}
		response.Created(c, gin.H{"message": "Point added."})
		return
	}

	if err := h.trajectoryService.BatchUpload(c.Request.Context(), userID, trajectoryID, &req); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, gin.H{"message": "Points added.", "count": len(req.Points)})
}

// GetPoints 获取轨迹点 GET /api/v1/trajectories/:id/points
// 也兼容旧版 GET /api/v1/trajectory/:trajectory_id/points
func (h *TrajectoryHandler) GetPoints(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")
	if trajectoryID == "" {
		trajectoryID = c.Param("trajectory_id")
	}

	startStr := c.Query("start")
	endStr := c.Query("end")

	// 支持按时间范围查询
	if startStr != "" && endStr != "" {
		start, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid start time format (use RFC3339).")
			return
		}
		end, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid end time format (use RFC3339).")
			return
		}

		resp, err := h.trajectoryService.GetPointsByTimeRange(c.Request.Context(), userID, trajectoryID, start, end)
		if err != nil {
			HandleServiceError(c, err)
			return
		}
		response.Success(c, resp)
		return
	}

	resp, err := h.trajectoryService.GetPoints(c.Request.Context(), userID, trajectoryID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetStats 获取轨迹统计 GET /api/v1/trajectories/:id/stats
// 也兼容旧版 GET /api/v1/trajectory/stats?trajectory_id=X
func (h *TrajectoryHandler) GetStats(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")
	if trajectoryID == "" {
		trajectoryID = c.Query("trajectory_id")
	}
	if trajectoryID == "" {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "trajectory_id is required.")
		return
	}

	resp, err := h.trajectoryService.GetStats(c.Request.Context(), userID, trajectoryID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// --- 基于行程 ID 的兼容路由 ---

// CreateByJourney 通过行程创建轨迹 POST /api/v1/journeys/:journey_id/trajectory
func (h *TrajectoryHandler) CreateByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	var req models.CreateTrajectoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	// 注入 journey_id
	req.JourneyID = &journeyID

	resp, err := h.trajectoryService.Create(c.Request.Context(), userID, &req)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, resp)
}

// ListByJourney 获取行程的轨迹列表 GET /api/v1/journeys/:journey_id/trajectory
func (h *TrajectoryHandler) ListByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")
	page, _ := parseIntParam(c.DefaultQuery("page", "1"), 1)
	size, _ := parseIntParam(c.DefaultQuery("size", "10"), 10)

	resp, err := h.trajectoryService.ListByJourneyID(c.Request.Context(), userID, journeyID, page, size)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// ProcessByJourney 处理行程的轨迹 PUT /api/v1/journeys/:journey_id/trajectory/process
func (h *TrajectoryHandler) ProcessByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	trajList, err := h.trajectoryService.ListByJourneyID(c.Request.Context(), userID, journeyID, 1, 1)
	if err != nil || len(trajList.List) == 0 {
		response.Error(c, http.StatusNotFound, response.ErrTrajectoryNotFound, "Trajectory not found for this journey.")
		return
	}

	resp, err := h.trajectoryService.ProcessTrajectory(c.Request.Context(), userID, trajList.List[0].ID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// StatsByJourney 获取行程的轨迹统计 GET /api/v1/journeys/:journey_id/trajectory/stats
func (h *TrajectoryHandler) StatsByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	trajList, err := h.trajectoryService.ListByJourneyID(c.Request.Context(), userID, journeyID, 1, 1)
	if err != nil || len(trajList.List) == 0 {
		response.Error(c, http.StatusNotFound, response.ErrTrajectoryNotFound, "Trajectory not found for this journey.")
		return
	}

	resp, err := h.trajectoryService.GetStats(c.Request.Context(), userID, trajList.List[0].ID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}

// DeleteByJourney 删除行程的轨迹 DELETE /api/v1/journeys/:journey_id/trajectory
func (h *TrajectoryHandler) DeleteByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	trajList, err := h.trajectoryService.ListByJourneyID(c.Request.Context(), userID, journeyID, 1, 1)
	if err != nil || len(trajList.List) == 0 {
		response.Error(c, http.StatusNotFound, response.ErrTrajectoryNotFound, "Trajectory not found for this journey.")
		return
	}

	if err := h.trajectoryService.Delete(c.Request.Context(), userID, trajList.List[0].ID); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.NoContent(c)
}

// UploadPointsByJourney 通过行程批量上传轨迹点 POST /api/v1/journey/:journey_id/points
func (h *TrajectoryHandler) UploadPointsByJourney(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	journeyID := c.Param("journey_id")

	trajList, err := h.trajectoryService.ListByJourneyID(c.Request.Context(), userID, journeyID, 1, 1)
	if err != nil || len(trajList.List) == 0 {
		response.Error(c, http.StatusNotFound, response.ErrTrajectoryNotFound, "Trajectory not found for this journey.")
		return
	}

	var req models.BatchUploadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	if err := h.trajectoryService.BatchUpload(c.Request.Context(), userID, trajList.List[0].ID, &req); err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Created(c, gin.H{"message": "Points uploaded.", "count": len(req.Points)})
}

// ProcessTrajectory 处理轨迹 POST /api/v1/trajectories/:id/process
func (h *TrajectoryHandler) ProcessTrajectory(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	trajectoryID := c.Param("id")

	resp, err := h.trajectoryService.ProcessTrajectory(c.Request.Context(), userID, trajectoryID)
	if err != nil {
		HandleServiceError(c, err)
		return
	}

	response.Success(c, resp)
}


