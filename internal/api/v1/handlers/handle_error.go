package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"city-trace/internal/service"
	"city-trace/pkg/response"
)

// HandleServiceError 统一将 ServiceError 转换为 HTTP 响应
func HandleServiceError(c *gin.Context, err error) {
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
		if code == response.ErrJourneyOngoing {
			return http.StatusConflict
		}
		return http.StatusNotFound
	case code >= 2000:
		if code == response.ErrPermissionDenied {
			return http.StatusForbidden
		}
		if code == response.ErrAccountExists {
			return http.StatusBadRequest
		}
		return http.StatusUnauthorized
	case code >= 1000:
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
