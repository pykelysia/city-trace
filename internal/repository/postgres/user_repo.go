package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// UserRepository 用户数据访问层
type UserRepository struct {
	db *database.DB
}

func NewUserRepository(db *database.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetByAccount 按账号查询用户
func (r *UserRepository) GetByAccount(ctx context.Context, account string) (*models.User, error) {
	var user models.User
	err := r.db.GetContext(ctx, &user,
		"SELECT id, account, password_hash, username, avatar_url, cover_url, signature, created_at, updated_at FROM users WHERE account = $1", account)
	if err != nil {
		return nil, fmt.Errorf("get user by account: %w", err)
	}
	return &user, nil
}

// GetByUsername 按用户名查询用户
func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := r.db.GetContext(ctx, &user,
		"SELECT id, account, password_hash, username, avatar_url, cover_url, signature, created_at, updated_at FROM users WHERE username = $1", username)
	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}
	return &user, nil
}

// GetByID 按用户 ID 查询用户
func (r *UserRepository) GetByID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	err := r.db.GetContext(ctx, &user,
		"SELECT id, account, password_hash, username, avatar_url, cover_url, signature, created_at, updated_at FROM users WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &user, nil
}

// Create 创建用户（id 由数据库自动生成 UUID）
func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	query := `INSERT INTO users (account, password_hash, username, avatar_url)
	          VALUES ($1, $2, $3, $4)
	          RETURNING id, created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		user.Account, user.PasswordHash, user.Username, user.AvatarURL,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}
	return nil
}

// Update 更新用户信息
func (r *UserRepository) Update(ctx context.Context, user *models.User) error {
	query := `UPDATE users SET account = $1, username = $2, avatar_url = $3, updated_at = CURRENT_TIMESTAMP
	          WHERE id = $4
	          RETURNING updated_at`
	err := r.db.QueryRowContext(ctx, query,
		user.Account, user.Username, user.AvatarURL, user.ID,
	).Scan(&user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}

// IsAccountExists 检查账号是否已注册
func (r *UserRepository) IsAccountExists(ctx context.Context, account string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, "SELECT EXISTS(SELECT 1 FROM users WHERE account = $1)", account)
	if err != nil {
		return false, fmt.Errorf("check account exists: %w", err)
	}
	return exists, nil
}
