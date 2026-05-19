package routes

import (
	"github.com/gin-gonic/gin"

	"city-trace/internal/api/v1/handlers"
)

// SetupWebSocketRoutes 注册 WebSocket 路由
func SetupWebSocketRoutes(router *gin.RouterGroup, wsHandler *handlers.WebSocketHandler) {
	router.GET("/ws", wsHandler.HandleWebSocket)
}
