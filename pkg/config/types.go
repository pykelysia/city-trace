// Package config 配置管理
// 使用 Viper 加载 YAML 配置，支持 ${ENV_VAR} 环境变量替换和默认值兜底。
package config

import "time"

// Config 应用总配置，按模块拆分为子配置块
type Config struct {
	Server        ServerConfig        `mapstructure:"server"`
	Database      DatabaseConfig      `mapstructure:"database"`
	Redis         RedisConfig         `mapstructure:"redis"`
	Auth          AuthConfig          `mapstructure:"auth"`
	Storage       StorageConfig       `mapstructure:"storage"`
	AI            AIConfig            `mapstructure:"ai"`
	Geocoding  GeocodingConfig  `mapstructure:"geocoding"`
	Weather    WeatherConfig    `mapstructure:"weather"`
	Monitoring MonitoringConfig `mapstructure:"monitoring"`
	RateLimit  RateLimitConfig  `mapstructure:"rate_limiting"`
	AIQueue    AIQueueConfig    `mapstructure:"ai_queue"`
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Env             string `mapstructure:"env"`              // dev / prod
	ReadTimeout     string `mapstructure:"read_timeout"`     // e.g. "30s"
	WriteTimeout    string `mapstructure:"write_timeout"`
	ShutdownTimeout string `mapstructure:"shutdown_timeout"` // 优雅关闭等待时间
}

// DatabaseConfig PostgreSQL 连接池配置
type DatabaseConfig struct {
	Host                string `mapstructure:"host"`
	Port                int    `mapstructure:"port"`
	User                string `mapstructure:"user"`
	Password            string `mapstructure:"password"`
	Name                string `mapstructure:"name"`
	SSLMode             string `mapstructure:"sslmode"`
	MaxOpenConns        int    `mapstructure:"max_open_conns"`
	MaxIdleConns        int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetimeMins int    `mapstructure:"conn_max_lifetime_minutes"`
}

// RedisConfig 缓存客户端配置
type RedisConfig struct {
	Addr         string `mapstructure:"addr"`
	Password     string `mapstructure:"password"`
	DB           int    `mapstructure:"db"`
	PoolSize     int    `mapstructure:"pool_size"`
	MinIdleConns int    `mapstructure:"min_idle_conns"`
}

// AuthConfig JWT 令牌和密码加密配置
type AuthConfig struct {
	JWTSecret      string `mapstructure:"jwt_secret"`      // 至少 32 字符
	RefreshSecret  string `mapstructure:"refresh_secret"`  // 刷新令牌密钥
	TokenTTLHours  int    `mapstructure:"token_ttl_hours"`
	RefreshTTLDays int    `mapstructure:"refresh_ttl_days"`
	BcryptCost     int    `mapstructure:"bcrypt_cost"`     // bcrypt 迭代成本
}

// StorageConfig 文件存储配置（本地文件 / 阿里云 OSS / MinIO）
type StorageConfig struct {
	Type          string `mapstructure:"type"`
	Endpoint      string `mapstructure:"endpoint"`
	Bucket        string `mapstructure:"bucket"`
	AccessKey     string `mapstructure:"access_key"`
	SecretKey     string `mapstructure:"secret_key"`
	UseSSL        bool   `mapstructure:"use_ssl"`
	Region        string `mapstructure:"region"`
	Domain        string `mapstructure:"domain"`         // CDN 域名
	MaxFileSizeMB int    `mapstructure:"max_file_size_mb"`
}

// AIConfig AI 服务连接配置
type AIConfig struct {
	Endpoint  string `mapstructure:"endpoint"`
	AuthToken string `mapstructure:"auth_token"`
}

// GeocodingConfig 地理编码（高德/百度地图）API 配置
type GeocodingConfig struct {
	Provider        string              `mapstructure:"provider"`
	APIKey          string              `mapstructure:"api_key"`
	BaseURL         string              `mapstructure:"base_url"`
	TimeoutSeconds  int                 `mapstructure:"timeout_seconds"`
	CacheTTLMins    int                 `mapstructure:"cache_ttl_minutes"`
	CacheConfig     GeocodingCacheConfig `mapstructure:"cache"`
}

// GeocodingCacheConfig 地理编码各类型缓存过期时间
type GeocodingCacheConfig struct {
	GeocodeTTL        time.Duration `mapstructure:"geocode_ttl"`         // 正向编码
	ReverseGeocodeTTL time.Duration `mapstructure:"reverse_geocode_ttl"` // 逆编码
	DirectionsTTL     time.Duration `mapstructure:"directions_ttl"`      // 路径规划
}

// WeatherConfig 天气 API 配置
type WeatherConfig struct {
	Provider       string `mapstructure:"provider"`
	APIKey         string `mapstructure:"api_key"`
	BaseURL        string `mapstructure:"base_url"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
	CacheTTLMins   int    `mapstructure:"cache_ttl_minutes"`
}

// MonitoringConfig 监控和日志配置
type MonitoringConfig struct {
	LogLevel string `mapstructure:"log_level"`
	LogFile  string `mapstructure:"log_file"` // 日志文件路径，为空则输出到 stdout
}

// RateLimitConfig API 速率限制配置
type RateLimitConfig struct {
	RequestsPerMinute int    `mapstructure:"requests_per_minute"`
	WindowDuration    string `mapstructure:"window_duration"`
}

// AIQueueConfig AI 异步任务队列配置
type AIQueueConfig struct {
	TaskTimeout         string `mapstructure:"task_timeout"`
	RetryDelay          string `mapstructure:"retry_delay"`
	HealthCheckInterval string `mapstructure:"health_check_interval"`
	BatchSize           int    `mapstructure:"batch_size"`
}

