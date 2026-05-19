package websocket

import (
	"sync"
	"time"
)

// Room 聊天房间，管理房间内客户端
type Room struct {
	ID          string
	Name        string
	Type        string    // public / private / journey
	CreatorID   string
	JourneyID   string    // 关联行程 ID（journey 类型房间）
	Description string    // 房间描述
	MaxUsers    int
	CreatedAt   time.Time

	mu      sync.RWMutex
	clients map[string]*Client
	hub     *Hub
}

// AddClient 将客户端加入房间
func (r *Room) AddClient(client *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.MaxUsers > 0 && len(r.clients) >= r.MaxUsers {
		return
	}

	r.clients[client.UserID] = client
	client.RoomID = r.ID
}

// RemoveClient 将客户端移出房间
func (r *Room) RemoveClient(client *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, ok := r.clients[client.UserID]; ok {
		delete(r.clients, client.UserID)
		if client.RoomID == r.ID {
			client.RoomID = ""
		}
	}
}

// Broadcast 向房间内所有客户端广播消息
func (r *Room) Broadcast(msg *Message) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, client := range r.clients {
		select {
		case client.Send <- msg:
		default:
			// 客户端缓冲区满，跳过
		}
	}
}

// ClientCount 获取房间内客户端数量
func (r *Room) ClientCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.clients)
}

// GetClientIDs 获取房间内所有客户端 ID
func (r *Room) GetClientIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]string, 0, len(r.clients))
	for id := range r.clients {
		ids = append(ids, id)
	}
	return ids
}
