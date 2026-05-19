// Package websocket 实时通信中心
// 基于 gorilla/websocket 实现，支持多房间广播、在线管理。
package websocket

import (
	"log"
	"sync"
	"time"
)

// Hub 中央消息管理器，管理所有房间和客户端连接
type Hub struct {
	mu              sync.RWMutex
	rooms           map[string]*Room
	clients         map[string]*Client // 全局客户端索引
	register        chan *Client
	unregister      chan *Client
	broadcast       chan *Message
	cleanupInterval time.Duration
	heartbeatTimeout time.Duration
}

// Message WebSocket 消息协议
type Message struct {
	Type    string      `json:"type"`              // join / leave / ping / pong / location_update / chat_message / typing
	RoomID  string      `json:"roomId,omitempty"`  // 目标房间
	UserID  string      `json:"userId,omitempty"`  // 发送者
	Payload interface{} `json:"payload,omitempty"` // 消息内容
	Time    int64       `json:"time"`              // Unix 毫秒时间戳
}

// NewHub 创建 Hub 实例
func NewHub() *Hub {
	return &Hub{
		rooms:            make(map[string]*Room),
		clients:          make(map[string]*Client),
		register:         make(chan *Client, 256),
		unregister:       make(chan *Client, 256),
		broadcast:         make(chan *Message, 256),
		cleanupInterval:  30 * time.Second,
		heartbeatTimeout: 60 * time.Second,
	}
}

// Run 启动 Hub 事件循环
func (h *Hub) Run() {
	ticker := time.NewTicker(h.cleanupInterval)
	defer ticker.Stop()

	for {
		select {
		case client := <-h.register:
			h.mu.Lock()
			h.clients[client.UserID] = client
			h.mu.Unlock()

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client.UserID]; ok {
				delete(h.clients, client.UserID)
				for _, room := range h.rooms {
					room.RemoveClient(client)
				}
				close(client.Send)
			}
			h.mu.Unlock()

		case msg := <-h.broadcast:
			h.mu.RLock()
			if msg.RoomID != "" {
				if room, ok := h.rooms[msg.RoomID]; ok {
					room.Broadcast(msg)
				}
			} else {
				// 全局广播（慎用）
				for _, client := range h.clients {
					select {
					case client.Send <- msg:
					default:
					}
				}
			}
			h.mu.RUnlock()

		case <-ticker.C:
			h.cleanupInactiveClients()
		}
	}
}

// cleanupInactiveClients 清理心跳超时的客户端
func (h *Hub) cleanupInactiveClients() {
	h.mu.Lock()
	defer h.mu.Unlock()

	now := time.Now()
	for userID, client := range h.clients {
		// 检查客户端是否有 LastPing 字段，如果有且超时就清理
		if !client.LastPing.IsZero() && now.Sub(client.LastPing) > h.heartbeatTimeout {
			log.Printf("Cleaning up inactive client: %s", userID)
			delete(h.clients, userID)
			for _, room := range h.rooms {
				room.RemoveClient(client)
			}
			close(client.Send)
		}
	}
}

// CreateRoom 创建新房间
func (h *Hub) CreateRoom(id, name, roomType, creatorID string, maxUsers int) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()

	room := &Room{
		ID:        id,
		Name:      name,
		Type:      roomType,
		CreatorID: creatorID,
		MaxUsers:  maxUsers,
		CreatedAt: time.Now(),
		clients:   make(map[string]*Client),
		hub:       h,
	}
	h.rooms[id] = room
	return room
}

// GetRoom 获取房间
func (h *Hub) GetRoom(id string) (*Room, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	room, ok := h.rooms[id]
	return room, ok
}

// DeleteRoom 删除房间
func (h *Hub) DeleteRoom(id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if room, ok := h.rooms[id]; ok {
		for _, client := range room.clients {
			room.RemoveClient(client)
		}
		delete(h.rooms, id)
	}
}

// GetClient 获取客户端
func (h *Hub) GetClient(userID string) (*Client, bool) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	client, ok := h.clients[userID]
	return client, ok
}

// BroadcastToRoom 向指定房间广播消息
func (h *Hub) BroadcastToRoom(roomID string, msg *Message) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if room, ok := h.rooms[roomID]; ok {
		room.Broadcast(msg)
	}
}

// Register 注册客户端到 Hub
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// Unregister 从 Hub 注销客户端
func (h *Hub) Unregister(client *Client) {
	h.unregister <- client
}

// Rooms 返回所有房间的只读副本
func (h *Hub) Rooms() map[string]*Room {
	h.mu.RLock()
	defer h.mu.RUnlock()
	rooms := make(map[string]*Room, len(h.rooms))
	for k, v := range h.rooms {
		rooms[k] = v
	}
	return rooms
}

// ClientCount 返回当前在线客户端数
func (h *Hub) ClientCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}
