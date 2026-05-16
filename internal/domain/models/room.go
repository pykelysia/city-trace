package models

import "time"

// RoomType 房间类型
type RoomType string

const (
	RoomTypePublic  RoomType = "public"
	RoomTypePrivate RoomType = "private"
	RoomTypeJourney RoomType = "journey"
)

// Room 聊天房间模型，对齐 init.sql rooms 表
type Room struct {
	ID          string    `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Type        RoomType  `json:"type" db:"type"`
	CreatorID   string    `json:"creatorId" db:"creator_id"`
	JourneyID   *string   `json:"journeyId,omitempty" db:"journey_id"`
	Description *string   `json:"description,omitempty" db:"description"`
	MaxUsers    int       `json:"maxUsers" db:"max_users"`
	IsActive    bool      `json:"isActive" db:"is_active"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// RoomUser 房间用户关联模型，对齐 init.sql room_users 表
type RoomUser struct {
	RoomID   string    `json:"roomId" db:"room_id"`
	UserID   string    `json:"userId" db:"user_id"`
	JoinedAt time.Time `json:"joinedAt" db:"joined_at"`
}
