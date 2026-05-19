package handlers

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"city-trace/internal/api/v1/middleware"
	ws "city-trace/internal/websocket"
	"city-trace/pkg/response"
)

// WebSocketHandler WebSocket 连接处理器
type WebSocketHandler struct {
	hub        *ws.Hub
	upgrader   websocket.Upgrader
	parseToken middleware.TokenParser
}

// NewWebSocketHandler 创建 WebSocket 处理器
func NewWebSocketHandler(hub *ws.Hub, parseToken middleware.TokenParser) *WebSocketHandler {
	return &WebSocketHandler{
		hub: hub,
		upgrader: websocket.Upgrader{
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
			CheckOrigin: func(r *http.Request) bool {
				return true // 开发环境允许所有来源
			},
		},
		parseToken: parseToken,
	}
}

// HandleWebSocket WebSocket 连接入口 GET /api/v1/ws?token=
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	token := c.Query("token")
	if token == "" {
		response.Error(c, http.StatusUnauthorized, response.ErrNotLoggedIn, "User not logged in.")
		return
	}

	userID, err := h.parseToken(token)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, response.ErrTokenInvalid, "Token invalid or expired.")
		return
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("websocket upgrade error: %v", err)
		return
	}

	client := ws.NewClient(h.hub, conn, userID)
	h.hub.Register(client)

	go client.WritePump()
	go client.ReadPump()
}
