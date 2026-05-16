package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/domain/models"
	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// AuthHandler 用户认证 HTTP 处理器
type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register 用户注册 POST /api/v1/user/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req models.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.authService.Register(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Created(c, resp)
}

// Login 用户登录 POST /api/v1/user/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req models.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	resp, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, resp)
}

// GetProfile 获取用户信息 GET /api/v1/user/profile
func (h *AuthHandler) GetProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	profile, err := h.authService.GetProfile(c.Request.Context(), userID)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, profile)
}

// UpdateProfile 更新用户信息 PUT /api/v1/user/profile
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	var req models.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "Invalid parameters.")
		return
	}

	// 保证只能更新自己的信息
	req.UserID = userID

	profile, err := h.authService.UpdateProfile(c.Request.Context(), userID, &req)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, profile)
}

// UploadAvatar 上传头像 POST /api/v1/user/avatar/upload
func (h *AuthHandler) UploadAvatar(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	file, err := c.FormFile("avatar")
	if err != nil {
		response.Error(c, http.StatusBadRequest, response.ErrInvalidParams, "No file uploaded.")
		return
	}

	resp, err := h.authService.UploadAvatar(c.Request.Context(), userID, file)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, resp)
}

// Logout 退出登录 POST /api/v1/user/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	userID, ok := middleware.GetUserID(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	if err := h.authService.Logout(c.Request.Context(), userID); err != nil {
		h.handleError(c, err)
		return
	}

	response.NoContent(c)
}

// CheckToken 检查登录状态 GET /api/v1/user/check-token
func (h *AuthHandler) CheckToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	// 剥离 Bearer 前缀
	tokenString := authHeader
	const bearerPrefix = "Bearer "
	if len(authHeader) > len(bearerPrefix) && authHeader[:len(bearerPrefix)] == bearerPrefix {
		tokenString = authHeader[len(bearerPrefix):]
	}

	resp, err := h.authService.CheckToken(c.Request.Context(), tokenString)
	if err != nil {
		h.handleError(c, err)
		return
	}

	response.Success(c, resp)
}

// handleError 统一将 ServiceError 转换为 HTTP 响应
func (h *AuthHandler) handleError(c *gin.Context, err error) {
	se, ok := err.(*service.ServiceError)
	if !ok {
		response.Error(c, http.StatusInternalServerError, response.ErrInternal, "Internal error.")
		return
	}

	httpStatus := serviceErrorToHTTPStatus(se.Code)
	response.Error(c, httpStatus, se.Code, se.Message)
}

// serviceErrorToHTTPStatus 将业务状态码映射到 HTTP 状态码
func serviceErrorToHTTPStatus(code int) int {
	switch {
	case code >= 5001:
		return http.StatusServiceUnavailable
	case code >= 3000:
		return http.StatusNotFound
	case code >= 2000:
		if code == 2004 {
			return http.StatusBadRequest
		}
		return http.StatusUnauthorized
	case code >= 1000:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}
