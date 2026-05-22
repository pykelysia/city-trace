package handlers

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"

	"city-trace/internal/api/v1/middleware"
	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	ws "city-trace/internal/websocket"
	"city-trace/pkg/response"
)

// RoomRepository 房间查询接口
type RoomRepository interface {
	GetRoomByID(ctx context.Context, id string) (*models.Room, error)
	AddUserToRoom(ctx context.Context, userID, roomID string) error
}

// JourneyRepository 行程查询接口
type JourneyRepository interface {
	GetByID(ctx context.Context, id string) (*models.Journey, error)
}

// WebSocketHandler WebSocket 连接处理器
type WebSocketHandler struct {
	logger       *monitoring.Logger
	hub          *ws.Hub
	upgrader     websocket.Upgrader
	parseToken   middleware.TokenParser
	roomRepo     RoomRepository
	journeyRepo  JourneyRepository
}

// NewWebSocketHandler 创建 WebSocket 处理器
func NewWebSocketHandler(logger *monitoring.Logger, hub *ws.Hub, parseToken middleware.TokenParser) *WebSocketHandler {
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

// SetRoomRepository 设置房间仓库
func (h *WebSocketHandler) SetRoomRepository(repo RoomRepository) {
	h.roomRepo = repo
}

// SetJourneyRepository 设置行程仓库
func (h *WebSocketHandler) SetJourneyRepository(repo JourneyRepository) {
	h.journeyRepo = repo
}

// HandleWebSocket WebSocket 连接入口 GET /api/v1/ws?token=&room_id=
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

	roomID := c.Query("room_id")

	// 验证房间访问权限
	if roomID != "" {
		if h.roomRepo == nil {
			response.Error(c, http.StatusInternalServerError, response.ErrInternal, "Room service unavailable.")
			return
		}

		room, err := h.roomRepo.GetRoomByID(c.Request.Context(), roomID)
		if err != nil {
			response.Error(c, http.StatusNotFound, response.ErrJourneyNotFound, "Room not found.")
			return
		}

		// journey 类型房间验证用户是否为行程所有者
		if room.Type == models.RoomTypeJourney && h.journeyRepo != nil && room.JourneyID != nil {
			journey, err := h.journeyRepo.GetByID(c.Request.Context(), *room.JourneyID)
			if err != nil || journey.UserID != userID {
				response.Error(c, http.StatusForbidden, response.ErrPermissionDenied, "Access denied.")
				return
			}
		}
	}

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.WithContext(c.Request.Context()).Error(c.Request.Context(), "WebSocket upgrade error", "error", err)
		return
	}

	client := ws.NewClient(h.hub, conn, userID)
	h.hub.Register(client)

	// 自动加入房间
	if roomID != "" {
		if room, ok := h.hub.GetRoom(roomID); ok {
			room.AddClient(client)
			client.RoomID = roomID
			_ = h.roomRepo.AddUserToRoom(c.Request.Context(), userID, roomID)
		}
	}

	go client.WritePump()
	go client.ReadPump()
}
