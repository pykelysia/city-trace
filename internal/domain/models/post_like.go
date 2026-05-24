package models

import "time"

// PostLike 帖子点赞 DB 模型，对齐 init.sql post_likes 表
type PostLike struct {
	ID        string    `json:"id" db:"id"`
	PostID    string    `json:"postId" db:"post_id"`
	UserID    string    `json:"userId" db:"user_id"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}
