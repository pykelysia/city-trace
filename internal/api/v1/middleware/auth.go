package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"city-trace/pkg/response"
)

// TokenParser 令牌解析函数，返回 userID
type TokenParser func(tokenString string) (string, error)

// AuthRequired 认证中间件：校验 JWT 令牌并将 userID 注入上下文
func AuthRequired(parseToken TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, 401, response.ErrNotLoggedIn, "User not logged in.")
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			response.Error(c, 401, response.ErrNotLoggedIn, "User not logged in.")
			c.Abort()
			return
		}

		userID, err := parseToken(parts[1])
		if err != nil {
			response.Error(c, 401, response.ErrTokenInvalid, "Token invalid or expired.")
			c.Abort()
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}

// GetUserID 从上下文中获取当前登录用户 ID
func GetUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("userID")
	if !exists {
		return "", false
	}
	id, ok := userID.(string)
	return id, ok
}
