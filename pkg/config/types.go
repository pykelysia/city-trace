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
	GeoCalculator GeoCalculatorConfig `mapstructure:"geo_calculator"`
	Geocoding     GeocodingConfig     `mapstructure:"geocoding"`
	Weather       WeatherConfig       `mapstructure:"weather"`
	Monitoring    MonitoringConfig    `mapstructure:"monitoring"`
	RateLimit     RateLimitConfig     `mapstructure:"rate_limiting"`
	WebSocket     WebSocketConfig     `mapstructure:"websocket"`
	GeoHotspots   GeoHotspotsConfig   `mapstructure:"geo_hotspots"`
	Pagination    PaginationConfig    `mapstructure:"pagination"`
	Trajectory    TrajectoryConfig    `mapstructure:"trajectory"`
	AIQueue       AIQueueConfig       `mapstructure:"ai_queue"`
	UserBehavior  UserBehaviorConfig  `mapstructure:"user_behavior"`
	Features      FeatureFlags        `mapstructure:"features"`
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
	Protocol       string `mapstructure:"protocol"`         // "grpc" 或 "http"（默认 http）
	Endpoint       string `mapstructure:"endpoint"`
	AuthToken      string `mapstructure:"auth_token"`
	TimeoutSeconds int    `mapstructure:"timeout_seconds"`
	MaxRetries     int    `mapstructure:"max_retries"`
	FallbackURL    string `mapstructure:"fallback_url"`
}

// GeoCalculatorConfig 地理计算（距离、方位等）配置
type GeoCalculatorConfig struct {
	EarthRadiusKm   float64 `mapstructure:"earth_radius_km"`
	DefaultSearchKm float64 `mapstructure:"default_search_radius_km"`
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
	TracingEndpoint string `mapstructure:"tracing_endpoint"`
	MetricsEndpoint string `mapstructure:"metrics_endpoint"`
	LogLevel        string `mapstructure:"log_level"`
}

// RateLimitConfig API 速率限制配置
type RateLimitConfig struct {
	RequestsPerMinute int    `mapstructure:"requests_per_minute"`
	WindowDuration    string `mapstructure:"window_duration"`
}

// WebSocketConfig 实时通信配置
type WebSocketConfig struct {
	ReadBufferSize    int    `mapstructure:"read_buffer_size"`
	WriteBufferSize   int    `mapstructure:"write_buffer_size"`
	CleanupInterval   string `mapstructure:"cleanup_interval"`   // 离线客户端清理
	HeartbeatTimeout  string `mapstructure:"heartbeat_timeout"`  // 心跳超时断开
	HeartbeatInterval string `mapstructure:"heartbeat_interval"` // 心跳发送间隔
}

// GeoHotspotsConfig 地理热点推荐配置
type GeoHotspotsConfig struct {
	DefaultRadiusKm       float64               `mapstructure:"default_radius_km"`
	MaxResults            int                   `mapstructure:"max_results"`
	CacheTTL              string                `mapstructure:"cache_ttl"`
	RecommendationWeights RecommendationWeights `mapstructure:"recommendation_weights"`
}

// RecommendationWeights 热点推荐分数权重
type RecommendationWeights struct {
	DistanceWeight   float64 `mapstructure:"distance"`
	PopularityWeight float64 `mapstructure:"popularity"`
	RatingWeight     float64 `mapstructure:"rating"`
	CategoryWeight   float64 `mapstructure:"category"`
}

// PaginationConfig 列表分页默认值配置
type PaginationConfig struct {
	DefaultPageSize int `mapstructure:"default_page_size"`
	MaxPageSize     int `mapstructure:"max_page_size"`
}

// TrajectoryConfig 轨迹处理全链路配置
type TrajectoryConfig struct {
	StopDetection   TrajectoryStopDetection   `mapstructure:"stop_detection"`
	Simplification  TrajectorySimplification  `mapstructure:"simplification"`  // DP 轨迹简化
	BatchUpload     TrajectoryBatchUpload     `mapstructure:"batch_upload"`
	Processing      TrajectoryProcessing      `mapstructure:"processing"`      // 滤波和异常检测
}

type TrajectoryStopDetection struct {
	MinDuration     string  `mapstructure:"min_duration"`      // 停留最小时长
	MaxRadiusMeters float64 `mapstructure:"max_radius_meters"` // 停留漂移半径
}

type TrajectorySimplification struct {
	DouglasPeuckerEpsilon float64 `mapstructure:"douglas_peucker_epsilon"`
}

type TrajectoryBatchUpload struct {
	MaxBatchSize        int     `mapstructure:"max_batch_size"`
	MinBatchSize        int     `mapstructure:"min_batch_size"`
	MaxAccuracyMeters   float64 `mapstructure:"max_accuracy_meters"`
	MaxSpeedMps         float64 `mapstructure:"max_speed_mps"`          // 异常速度过滤
	MaxTimestampAgeDays int     `mapstructure:"max_timestamp_age_days"` // 过期时间戳
	AsyncStatsUpdate    bool    `mapstructure:"async_stats_update"`
}

type TrajectoryProcessing struct {
	KalmanFilterEnabled      bool    `mapstructure:"kalman_filter_enabled"`
	KalmanMaxDeviationMeters float64 `mapstructure:"kalman_max_deviation_meters"`
	OutlierDetectionEnabled  bool    `mapstructure:"outlier_detection_enabled"`
	MaxAngleDiffDegrees      float64 `mapstructure:"max_angle_diff_degrees"`
	MaxSpeedDiffMps          float64 `mapstructure:"max_speed_diff_mps"`
	MaxDistanceRatio         float64 `mapstructure:"max_distance_ratio"`
}

// AIQueueConfig AI 异步任务队列配置
type AIQueueConfig struct {
	TaskTimeout         string `mapstructure:"task_timeout"`
	RetryDelay          string `mapstructure:"retry_delay"`
	HealthCheckInterval string `mapstructure:"health_check_interval"`
	BatchSize           int    `mapstructure:"batch_size"`
}

// UserBehaviorConfig 用户行为收集和热点评分配置
type UserBehaviorConfig struct {
	Scoring     UserBehaviorScoring     `mapstructure:"scoring"`
	QueryLimits UserBehaviorQueryLimits `mapstructure:"query_limits"`
}

type UserBehaviorScoring struct {
	BaseScore         float64 `mapstructure:"base_score"`
	ExtendedScore     float64 `mapstructure:"extended_score"`
	DurationThreshold string  `mapstructure:"duration_threshold"`
}

type UserBehaviorQueryLimits struct {
	UserHistoryLimit    int `mapstructure:"user_history_limit"`
	PopularHotspotsLimit int `mapstructure:"popular_hotspots_limit"`
	MaxQueryLimit       int `mapstructure:"max_query_limit"`
}

// FeatureFlags 功能开关，控制可选特性的启用状态
type FeatureFlags struct {
	EnableStoryMomentLink bool `mapstructure:"enable_story_moment_link"`
}
