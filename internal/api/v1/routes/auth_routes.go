package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/service"
)

// SetupAuthRoutes 注册用户认证相关路由
func SetupAuthRoutes(router *gin.RouterGroup, authHandler *handlers.AuthHandler, parseToken middleware.TokenParser) {
	authMW := middleware.AuthRequired(parseToken)

	user := router.Group("/user")
	{
		user.POST("/register", authHandler.Register)
		user.POST("/login", authHandler.Login)
		user.POST("/refresh", authHandler.RefreshToken)
		user.GET("/profile", authMW, authHandler.GetProfile)
		user.PUT("/profile", authMW, authHandler.UpdateProfile)
		user.POST("/avatar/upload", authMW, authHandler.UploadAvatar)
		user.POST("/logout", authMW, authHandler.Logout)
		user.GET("/check-token", authMW, authHandler.CheckToken)
	}
}

// NewTokenParser 从 AuthService 创建中间件令牌解析函数
func NewTokenParser(authService service.AuthService) middleware.TokenParser {
	return authService.ParseToken
}
