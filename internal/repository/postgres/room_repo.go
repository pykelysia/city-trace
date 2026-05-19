package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// RoomRepository 房间数据访问层
type RoomRepository struct {
	db *database.DB
}

func NewRoomRepository(db *database.DB) *RoomRepository {
	return &RoomRepository{db: db}
}

// CreateRoom 创建房间记录
func (r *RoomRepository) CreateRoom(ctx context.Context, room *models.Room) error {
	query := `INSERT INTO rooms (id, name, type, creator_id, journey_id, description, max_users, is_active, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())`
	_, err := r.db.ExecContext(ctx, query,
		room.ID, room.Name, room.Type, room.CreatorID,
		room.JourneyID, room.Description, room.MaxUsers, room.IsActive)
	if err != nil {
		return fmt.Errorf("create room: %w", err)
	}
	return nil
}

// GetRoomByID 按 ID 获取房间
func (r *RoomRepository) GetRoomByID(ctx context.Context, id string) (*models.Room, error) {
	var room models.Room
	err := r.db.GetContext(ctx, &room, `SELECT * FROM rooms WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("get room by id: %w", err)
	}
	return &room, nil
}

// IsUserInRoom 检查用户是否在房间中
func (r *RoomRepository) IsUserInRoom(ctx context.Context, userID, roomID string) (bool, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		`SELECT COUNT(*) FROM room_users WHERE room_id = $1 AND user_id = $2`, roomID, userID)
	if err != nil {
		return false, fmt.Errorf("check user in room: %w", err)
	}
	return count > 0, nil
}

// AddUserToRoom 添加用户到房间
func (r *RoomRepository) AddUserToRoom(ctx context.Context, userID, roomID string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO room_users (room_id, user_id, joined_at) VALUES ($1, $2, NOW()) ON CONFLICT DO NOTHING`,
		roomID, userID)
	if err != nil {
		return fmt.Errorf("add user to room: %w", err)
	}
	return nil
}

// RemoveUserFromRoom 从房间移除用户
func (r *RoomRepository) RemoveUserFromRoom(ctx context.Context, userID, roomID string) error {
	result, err := r.db.ExecContext(ctx,
		`DELETE FROM room_users WHERE room_id = $1 AND user_id = $2`, roomID, userID)
	if err != nil {
		return fmt.Errorf("remove user from room: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not in room")
	}
	return nil
}

// GetRoomUsers 获取房间内所有用户 ID
func (r *RoomRepository) GetRoomUsers(ctx context.Context, roomID string) ([]string, error) {
	var userIDs []string
	err := r.db.SelectContext(ctx, &userIDs,
		`SELECT user_id FROM room_users WHERE room_id = $1`, roomID)
	if err != nil {
		return nil, fmt.Errorf("get room users: %w", err)
	}
	return userIDs, nil
}
