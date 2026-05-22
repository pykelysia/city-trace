package websocket

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 4096
)

// Client 单个 WebSocket 连接
type Client struct {
	Hub      *Hub
	Conn     *websocket.Conn
	Send     chan *Message
	UserID   string
	RoomID   string
	LastPing time.Time
}

// NewClient 创建 WebSocket 客户端
func NewClient(hub *Hub, conn *websocket.Conn, userID string) *Client {
	return &Client{
		Hub:    hub,
		Conn:   conn,
		Send:   make(chan *Message, 256),
		UserID: userID,
	}
}

// readPump 从 WebSocket 连接读取消息
func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseNormalClosure) {
				c.Hub.Logger().Error(context.Background(), "WebSocket read error", "user_id", c.UserID, "error", err)
			}
			break
		}

		var msg Message
		if err := json.Unmarshal(message, &msg); err != nil {
			c.Hub.Logger().Error(context.Background(), "WebSocket unmarshal error", "user_id", c.UserID, "error", err)
			continue
		}

		msg.UserID = c.UserID
		msg.Time = time.Now().UnixMilli()

		switch msg.Type {
		case "ping":
			pong := &Message{Type: "pong", UserID: c.UserID, Time: msg.Time}
			select {
			case c.Send <- pong:
			default:
			}

		case "join":
			if msg.RoomID != "" {
				if room, ok := c.Hub.GetRoom(msg.RoomID); ok {
					room.AddClient(c)
					c.RoomID = msg.RoomID
					room.Broadcast(&Message{
						Type:   "join",
						RoomID: msg.RoomID,
						UserID: c.UserID,
						Time:   time.Now().UnixMilli(),
					})
				}
			}

		case "leave":
			if msg.RoomID != "" {
				if room, ok := c.Hub.GetRoom(msg.RoomID); ok {
					room.RemoveClient(c)
					c.RoomID = ""
					room.Broadcast(&Message{
						Type:   "leave",
						RoomID: msg.RoomID,
						UserID: c.UserID,
						Time:   time.Now().UnixMilli(),
					})
				}
			}

		case "chat_message", "location_update", "typing":
			if c.RoomID != "" {
				if room, ok := c.Hub.GetRoom(c.RoomID); ok {
					room.Broadcast(&msg)
				}
			}
		}
	}
}

// writePump 向 WebSocket 连接写入消息
func (c *Client) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			data, err := json.Marshal(message)
			if err != nil {
				c.Hub.Logger().Error(context.Background(), "WebSocket marshal error", "user_id", c.UserID, "error", err)
				continue
			}

			if err := c.Conn.WriteMessage(websocket.TextMessage, data); err != nil {
				c.Hub.Logger().Error(context.Background(), "WebSocket write error", "user_id", c.UserID, "error", err)
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
