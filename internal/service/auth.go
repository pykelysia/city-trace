package service

import (
	"context"
	"mime/multipart"

	"city-trace/internal/domain/models"
)

// ServiceError 领域层错误，携带业务状态码供 Handler 转换 HTTP 响应
type ServiceError struct {
	Code    int
	Message string
	Err     error
}

func (e *ServiceError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *ServiceError) Unwrap() error {
	return e.Err
}

// AuthService 用户认证模块服务接口
type AuthService interface {
	Register(ctx context.Context, req *models.RegisterRequest) (*models.AuthResponse, error)
	Login(ctx context.Context, req *models.LoginRequest) (*models.LoginResponse, error)
	RefreshToken(ctx context.Context, refreshToken string) (*models.LoginResponse, error)
	GetProfile(ctx context.Context, userID string) (*models.UserProfile, error)
	UpdateProfile(ctx context.Context, userID string, req *models.UpdateProfileRequest) (*models.UserProfile, error)
	UploadAvatar(ctx context.Context, userID string, fileHeader *multipart.FileHeader) (*models.UploadAvatarResponse, error)
	Logout(ctx context.Context, userID string) error
	CheckToken(ctx context.Context, tokenString string) (*models.CheckTokenResponse, error)
	ParseToken(tokenString string) (string, error)
}

// NewGeoError 创建地理错误（3051）
func NewGeoError(err error) *ServiceError {
	return &ServiceError{Code: 3051, Message: "Geo location error.", Err: err}
}

// NewWeatherError 创建天气错误（3052）
func NewWeatherError(err error) *ServiceError {
	return &ServiceError{Code: 3052, Message: "No weather results.", Err: err}
}
