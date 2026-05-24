// Package models 领域模型定义
// 严格对应 OpenAPI Schema，每个模型包含 DB 结构体、请求/响应 DTO 和转换方法。
package models

import "time"

// User 用户 DB 模型，- 标签防止密码哈希被序列化
type User struct {
	ID           string    `json:"userId" db:"id"`
	Account      string    `json:"account" db:"account"`
	Username     string    `json:"username" db:"username"`
	PasswordHash string    `json:"-" db:"password_hash"`
	AvatarURL    *string   `json:"avatar,omitempty" db:"avatar_url"`
	CoverURL     *string   `json:"coverUrl,omitempty" db:"cover_url"`
	Signature    *string   `json:"signature,omitempty" db:"signature"`
	CreatedAt    time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt    time.Time `json:"updatedAt" db:"updated_at"`
}

// RegisterRequest POST /user/register 请求体
type RegisterRequest struct {
	Username string `json:"username" binding:"required"`
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
	Captcha  string `json:"captcha,omitempty"`
}

// LoginRequest POST /user/login 请求体
type LoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse 注册/登录成功响应
type AuthResponse struct {
	UserID string `json:"userId"`
	Token  string `json:"token"`
}

// LoginResponse 登录响应（含 refresh token 和用户信息）
type LoginResponse struct {
	Token        string      `json:"token"`
	RefreshToken string      `json:"refresh_token"`
	ExpiresIn    int         `json:"expires_in"`
	User         UserProfile `json:"user"`
}

// UserProfile GET /user/profile 响应
type UserProfile struct {
	UserID   string  `json:"userId"`
	Account  string  `json:"account"`
	Username string  `json:"username"`
	Avatar   *string `json:"avatar,omitempty"`
}

// UpdateProfileRequest PUT /user/profile 全量更新
type UpdateProfileRequest struct {
	UserID   string `json:"userId" binding:"required"`
	Account  string `json:"account" binding:"required"`
	Username string `json:"username" binding:"required"`
	Avatar   string `json:"avatar" binding:"required"`
}

// UploadAvatarResponse POST /user/avatar/upload 响应
type UploadAvatarResponse struct {
	AvatarURL string `json:"avatarUrl"`
}

// CheckTokenResponse GET /user/check-token 响应
type CheckTokenResponse struct {
	UserID string `json:"userId"`
	Token  string `json:"token"`
}

// ToProfile 将 DB 模型转换为 API 响应
func (u *User) ToProfile() UserProfile {
	return UserProfile{
		UserID:   u.ID,
		Account:  u.Account,
		Username: u.Username,
		Avatar:   u.AvatarURL,
	}
}
