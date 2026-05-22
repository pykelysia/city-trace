package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/monitoring"
	"city-trace/internal/infrastructure/storage"
	"city-trace/internal/repository/postgres"
	"city-trace/pkg/config"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"math/rand"
)

// authService 实现 AuthService 接口
type authService struct {
	logger     *monitoring.Logger
	userRepo   *postgres.UserRepository
	folderRepo *postgres.FolderRepository
	storage    storage.StorageClient
	cfg        *config.AuthConfig
}

// NewAuthService 创建认证服务实例
func NewAuthService(logger *monitoring.Logger, userRepo *postgres.UserRepository, folderRepo *postgres.FolderRepository, storageClient storage.StorageClient, cfg *config.AuthConfig) AuthService {
	return &authService{
		logger:     logger,
		userRepo:   userRepo,
		folderRepo: folderRepo,
		storage:    storageClient,
		cfg:        cfg,
	}
}

// accessTokenClaims JWT 访问令牌载荷
type accessTokenClaims struct {
	UserID string `json:"userId"`
	jwt.RegisteredClaims
}

// refreshTokenClaims JWT 刷新令牌载荷
type refreshTokenClaims struct {
	UserID string `json:"userId"`
	jwt.RegisteredClaims
}

// Register 注册新用户
func (s *authService) Register(ctx context.Context, req *models.RegisterRequest) (*models.AuthResponse, error) {
	// 校验账号是否存在
	exists, err := s.userRepo.IsAccountExists(ctx, req.Account)
	if err != nil {
		return nil, &ServiceError{Code: 1003, Message: "Database error.", Err: err}
	}
	if exists {
		return nil, &ServiceError{Code: 2004, Message: "Account exists."}
	}

	// bcrypt 哈希密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.cfg.BcryptCost)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	passwordHash := string(hashedPassword)

	user := &models.User{
		Account:      req.Account,
		Username:     req.Username,
		PasswordHash: passwordHash,
	}

	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, &ServiceError{Code: 1003, Message: "Database error.", Err: err}
	}

	// 为新用户创建默认文件夹（对用户不可见）
	now := time.Now()
	defaultFolder := &models.Folder{
		ID:     fmt.Sprintf("f_%d_%d", now.UnixMilli(), rand.Intn(1000)),
		UserID: user.ID,
		Name:   models.DefaultFolderName,
	}
	if err := s.folderRepo.Create(ctx, defaultFolder); err != nil {
		return nil, &ServiceError{Code: 1003, Message: "Database error.", Err: err}
	}

	token, _, err := s.generateAccessToken(user.ID)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	return &models.AuthResponse{
		UserID: user.ID,
		Token:  token,
	}, nil
}

// Login 用户登录
func (s *authService) Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error) {
	// 先按 account（手机/邮箱）查找
	user, err := s.userRepo.GetByAccount(ctx, req.Account)
	if err != nil {
		// account 未命中时尝试按 username 查找
		if errors.Is(err, sql.ErrNoRows) {
			user, err = s.userRepo.GetByUsername(ctx, req.Account)
		}
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, &ServiceError{Code: 2005, Message: "User not found."}
			}
			return nil, &ServiceError{Code: 1003, Message: "Database error.", Err: err}
		}
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, &ServiceError{Code: 2003, Message: "Account or password error."}
	}

	token, expiresAt, err := s.generateAccessToken(user.ID)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	refreshToken, _, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	profile := user.ToProfile()
	return &models.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    int(time.Until(expiresAt).Seconds()),
		User:         profile,
	}, nil
}

// GetProfile 获取用户资料
func (s *authService) GetProfile(ctx context.Context, userID string) (*models.UserProfile, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: 2005, Message: "User not found."}
	}
	profile := user.ToProfile()
	return &profile, nil
}

// UpdateProfile 更新用户资料（全量更新）
func (s *authService) UpdateProfile(ctx context.Context, userID string, req *models.UpdateProfileRequest) (*models.UserProfile, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: 2005, Message: "User not found."}
	}

	user.Account = req.Account
	user.Username = req.Username
	user.AvatarURL = &req.Avatar

	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, &ServiceError{Code: 1003, Message: "Database error.", Err: err}
	}

	profile := user.ToProfile()
	return &profile, nil
}

// UploadAvatar 上传头像
func (s *authService) UploadAvatar(ctx context.Context, userID string, fileHeader *multipart.FileHeader) (*models.UploadAvatarResponse, error) {
	// 校验文件类型
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowedExts := map[string]bool{
		".jpg": true, ".jpeg": true, ".jpe": true, ".jfif": true,
		".png": true, ".gif": true, ".webp": true, ".bmp": true, ".dib": true,
		".svg": true, ".svgz": true, ".tiff": true, ".tif": true, ".avif": true,
		".heic": true, ".heif": true, ".ico": true,
	}
	if !allowedExts[ext] {
		return nil, &ServiceError{Code: 1002, Message: "Unsupported image format. 不支持的图片文件格式。"}
	}

	// 校验文件大小（5MB）
	maxSize := 5 * 1024 * 1024
	if fileHeader.Size > int64(maxSize) {
		return nil, &ServiceError{Code: 1002, Message: "Image file too large. 图片文件过大。"}
	}

	// 路径格式: avatars/{user_id}/{timestamp}_{filename}
	fileName := strings.ReplaceAll(fileHeader.Filename, " ", "_")
	key := fmt.Sprintf("avatars/%s/%d_%s", userID, time.Now().Unix(), fileName)

	if err := s.storage.Upload(ctx, key, fileHeader); err != nil {
		return nil, &ServiceError{Code: 1004, Message: "OSS uploaded failed.", Err: err}
	}

	// 生成访问 URL
	url, err := s.storage.GetSignedURL(ctx, key, 0)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	// 更新用户头像
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, &ServiceError{Code: 2005, Message: "User not found."}
	}
	user.AvatarURL = &url
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, &ServiceError{Code: 1003, Message: "Database error.", Err: err}
	}

	return &models.UploadAvatarResponse{AvatarURL: url}, nil
}

// Logout 退出登录（无状态 JWT，直接返回成功）
func (s *authService) Logout(_ context.Context, _ string) error {
	return nil
}

// CheckToken 校验令牌有效性
func (s *authService) CheckToken(_ context.Context, tokenString string) (*models.CheckTokenResponse, error) {
	claims, err := s.parseAccessToken(tokenString)
	if err != nil {
		return nil, &ServiceError{Code: 2002, Message: "Token invalid or expired."}
	}

	// 签发新 token（续期）
	newToken, _, err := s.generateAccessToken(claims.UserID)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	return &models.CheckTokenResponse{
		UserID: claims.UserID,
		Token:  newToken,
	}, nil
}

// generateAccessToken 生成 JWT 访问令牌，返回 token 和过期时间
func (s *authService) generateAccessToken(userID string) (string, time.Time, error) {
	ttl := time.Duration(s.cfg.TokenTTLHours) * time.Hour
	now := time.Now()
	expiresAt := now.Add(ttl)

	claims := accessTokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "city-trace",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

// parseAccessToken 解析并验证 JWT 访问令牌
func (s *authService) parseAccessToken(tokenString string) (*accessTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &accessTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.cfg.JWTSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*accessTokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid token claims")
	}

	return claims, nil
}

// generateRefreshToken 生成刷新令牌
func (s *authService) generateRefreshToken(userID string) (string, time.Time, error) {
	ttl := time.Duration(s.cfg.RefreshTTLDays) * 24 * time.Hour
	now := time.Now()
	expiresAt := now.Add(ttl)

	claims := refreshTokenClaims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(now),
			Issuer:    "city-trace",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.RefreshSecret))
	if err != nil {
		return "", time.Time{}, err
	}
	return signed, expiresAt, nil
}

// parseRefreshToken 解析并验证刷新令牌
func (s *authService) parseRefreshToken(tokenString string) (*refreshTokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &refreshTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.cfg.RefreshSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*refreshTokenClaims)
	if !ok || !token.Valid {
		return nil, fmt.Errorf("invalid refresh token claims")
	}

	return claims, nil
}

// RefreshToken 刷新访问令牌
func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*models.LoginResponse, error) {
	claims, err := s.parseRefreshToken(refreshToken)
	if err != nil {
		return nil, &ServiceError{Code: 2002, Message: "Refresh token invalid or expired."}
	}

	user, err := s.userRepo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, &ServiceError{Code: 2005, Message: "User not found."}
	}

	newToken, expiresAt, err := s.generateAccessToken(user.ID)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	newRefreshToken, _, err := s.generateRefreshToken(user.ID)
	if err != nil {
		return nil, &ServiceError{Code: 1001, Message: "Internal error.", Err: err}
	}

	profile := user.ToProfile()
	return &models.LoginResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int(time.Until(expiresAt).Seconds()),
		User:         profile,
	}, nil
}

// ParseToken 公开方法，供中间件等外部调用解析 token
func (s *authService) ParseToken(tokenString string) (string, error) {
	claims, err := s.parseAccessToken(tokenString)
	if err != nil {
		return "", err
	}
	return claims.UserID, nil
}
