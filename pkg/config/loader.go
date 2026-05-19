// Package config 配置管理
// 使用 Viper 加载 YAML 配置，支持 ${ENV_VAR} 环境变量替换和默认值兜底。
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// LoadConfig 根据环境名称加载配置（dev / docker / prod）
// 优先读取 config/{env}.yaml，文件不存在则从环境变量加载
func LoadConfig(env string) (*Config, error) {
	configPath := filepath.Join("config", env+".yaml")

	viper.SetConfigFile(configPath)

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Printf("Config file %s not found, loading from environment variables\n", configPath)
		viper.AutomaticEnv()
	} else {
		if err := viper.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	setDefaults()
	replaceEnvVars()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// replaceEnvVars 替换配置中敏感字段的环境变量占位符
// 支持格式：${ENV_VAR} 或 ${ENV_VAR:default_value}
func replaceEnvVars() {
	sensitiveKeys := []string{
		"database.password",
		"redis.password",
		"auth.jwt_secret",
		"auth.refresh_secret",
		"storage.access_key",
		"storage.secret_key",
		"ai.auth_token",
		"geocoding.api_key",
		"weather.api_key",
	}

	for _, key := range sensitiveKeys {
		value := viper.GetString(key)
		if value != "" {
			viper.Set(key, expandEnvVar(value))
		}
	}
}

// expandEnvVar 展开单个 ${ENV_VAR} 或 ${ENV_VAR:default} 占位符
func expandEnvVar(value string) string {
	if strings.HasPrefix(value, "${") && strings.HasSuffix(value, "}") {
		envExpr := value[2 : len(value)-1]
		parts := strings.SplitN(envExpr, ":", 2)
		envName := parts[0]
		defaultValue := ""
		if len(parts) > 1 {
			defaultValue = parts[1]
		}
		envValue := os.Getenv(envName)
		if envValue != "" {
			return envValue
		}
		if defaultValue != "" {
			return defaultValue
		}
		fmt.Printf("Warning: Environment variable %s not set and no default value provided\n", envName)
		return ""
	}
	return value
}

// setDefaults 为所有配置项设置合理的默认值
func setDefaults() {
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.env", "dev")
	viper.SetDefault("server.read_timeout", "30s")
	viper.SetDefault("server.write_timeout", "30s")
	viper.SetDefault("server.shutdown_timeout", "30s")

	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 5432)
	viper.SetDefault("database.user", "postgres")
	viper.SetDefault("database.name", "city_trace")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("database.conn_max_lifetime_minutes", 30)

	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)
	viper.SetDefault("redis.min_idle_conns", 2)

	viper.SetDefault("auth.token_ttl_hours", 72)
	viper.SetDefault("auth.refresh_ttl_days", 7)
	viper.SetDefault("auth.bcrypt_cost", 12)

	viper.SetDefault("storage.type", "local")
	viper.SetDefault("storage.use_ssl", false)
	viper.SetDefault("storage.max_file_size_mb", 10)

	viper.SetDefault("ai.timeout_seconds", 30)
	viper.SetDefault("ai.max_retries", 3)

	viper.SetDefault("geocoding.cache_ttl_minutes", 60)
	viper.SetDefault("geocoding.cache.geocode_ttl", 60*time.Minute)
	viper.SetDefault("geocoding.cache.reverse_geocode_ttl", 60*time.Minute)
	viper.SetDefault("geocoding.cache.directions_ttl", 30*time.Minute)
	viper.SetDefault("geo_calculator.earth_radius_km", 6371.0)
	viper.SetDefault("geo_calculator.default_search_radius_km", 5.0)

	viper.SetDefault("weather.cache_ttl_minutes", 30)

	viper.SetDefault("monitoring.log_level", "info")

	viper.SetDefault("rate_limiting.requests_per_minute", 100)
	viper.SetDefault("rate_limiting.window_duration", "1m")

	viper.SetDefault("pagination.default_page_size", 10)
	viper.SetDefault("pagination.max_page_size", 1000)

	viper.SetDefault("websocket.read_buffer_size", 1024)
	viper.SetDefault("websocket.write_buffer_size", 1024)
	viper.SetDefault("websocket.cleanup_interval", "30s")
	viper.SetDefault("websocket.heartbeat_timeout", "60s")
	viper.SetDefault("websocket.heartbeat_interval", "30s")

	viper.SetDefault("geo_hotspots.default_radius_km", 5.0)
	viper.SetDefault("geo_hotspots.max_results", 50)
	viper.SetDefault("geo_hotspots.cache_ttl", "30m")
	viper.SetDefault("geo_hotspots.recommendation_weights.distance", 0.4)
	viper.SetDefault("geo_hotspots.recommendation_weights.popularity", 0.3)
	viper.SetDefault("geo_hotspots.recommendation_weights.rating", 0.2)
	viper.SetDefault("geo_hotspots.recommendation_weights.category", 0.1)

	viper.SetDefault("trajectory.stop_detection.min_duration", "5m")
	viper.SetDefault("trajectory.stop_detection.max_radius_meters", 100.0)
	viper.SetDefault("trajectory.simplification.douglas_peucker_epsilon", 0.0001)
	viper.SetDefault("trajectory.batch_upload.max_batch_size", 1000)
	viper.SetDefault("trajectory.batch_upload.min_batch_size", 2)
	viper.SetDefault("trajectory.batch_upload.max_accuracy_meters", 50.0)
	viper.SetDefault("trajectory.batch_upload.max_speed_mps", 100.0)
	viper.SetDefault("trajectory.batch_upload.max_timestamp_age_days", 7)
	viper.SetDefault("trajectory.batch_upload.async_stats_update", true)
	viper.SetDefault("trajectory.processing.kalman_filter_enabled", true)
	viper.SetDefault("trajectory.processing.kalman_max_deviation_meters", 100.0)
	viper.SetDefault("trajectory.processing.outlier_detection_enabled", true)
	viper.SetDefault("trajectory.processing.max_angle_diff_degrees", 60.0)
	viper.SetDefault("trajectory.processing.max_speed_diff_mps", 50.0)
	viper.SetDefault("trajectory.processing.max_distance_ratio", 10.0)

	viper.SetDefault("ai_queue.task_timeout", "5m")
	viper.SetDefault("ai_queue.retry_delay", "30s")
	viper.SetDefault("ai_queue.health_check_interval", "30s")
	viper.SetDefault("ai_queue.batch_size", 10)

	viper.SetDefault("user_behavior.scoring.base_score", 1.0)
	viper.SetDefault("user_behavior.scoring.extended_score", 0.5)
	viper.SetDefault("user_behavior.scoring.duration_threshold", "5m")
	viper.SetDefault("user_behavior.query_limits.user_history_limit", 20)
	viper.SetDefault("user_behavior.query_limits.popular_hotspots_limit", 50)
	viper.SetDefault("user_behavior.query_limits.max_query_limit", 100)

	viper.SetDefault("features.enable_story_moment_link", false)
}

// validateConfig 校验必需配置项是否存在且合法
func validateConfig(cfg *Config) error {
	if cfg.Server.Port <= 0 || cfg.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", cfg.Server.Port)
	}
	if cfg.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if cfg.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if cfg.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}
	if len(cfg.Auth.JWTSecret) < 32 {
		return fmt.Errorf("JWT secret must be at least 32 characters long")
	}
	if len(cfg.Auth.RefreshSecret) < 32 {
		return fmt.Errorf("refresh secret must be at least 32 characters long")
	}
	return nil
}
