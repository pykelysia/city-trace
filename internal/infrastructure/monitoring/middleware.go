package monitoring

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"city-trace/pkg/config"
)

// Monitor 监控组件集合
type Monitor struct {
	Metrics *Metrics
	Logger  *Logger
	Config  *config.MonitoringConfig
}

// NewMonitor 创建监控组件
func NewMonitor(cfg *config.MonitoringConfig, env string) *Monitor {
	metrics := NewMetrics(cfg)
	logger := NewLogger(cfg, env)
	return &Monitor{
		Metrics: metrics,
		Logger:  logger,
		Config:  cfg,
	}
}

// MetricsHandler 返回 Prometheus 指标处理器
func (m *Monitor) MetricsHandler() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}

// MonitoringMiddleware 返回监控中间件集合
func (m *Monitor) MonitoringMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		c.Next()

		duration := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.FullPath()

		m.Metrics.RecordHTTPRequest(method, path, status, duration)

		if duration > 5*time.Second {
			m.Logger.LogPerformanceIssue(c.Request.Context(), "slow_request",
				5000, float64(duration.Milliseconds()),
				map[string]interface{}{
					"method": method,
					"path":   path,
					"status": status,
				})
		}

		if status >= 400 {
			m.Logger.LogHTTPRequest(c.Request.Context(), method, path,
				c.Request.UserAgent(), c.ClientIP(), status, duration, "", "")
		}
	}
}

// HealthCheckMiddleware 健康检查中间件
func (m *Monitor) HealthCheckMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		m.Logger.LogSystemHealth(c.Request.Context(), "health_check", "checked",
			map[string]interface{}{
				"endpoint": c.Request.URL.Path,
				"method":   c.Request.Method,
			})

		c.Next()
	}
}

// SecurityMiddleware 安全监控中间件
func (m *Monitor) SecurityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userAgent := c.Request.UserAgent()
		clientIP := c.ClientIP()

		if len(userAgent) > 500 {
			m.Logger.LogSecurityEvent(c.Request.Context(), "suspicious_user_agent", "medium",
				map[string]interface{}{
					"user_agent": userAgent[:100] + "...",
					"client_ip":  clientIP,
				})
		}

		c.Next()

		if c.Writer.Status() == 401 || c.Writer.Status() == 403 {
			m.Logger.LogSecurityEvent(c.Request.Context(), "authentication_failure", "low",
				map[string]interface{}{
					"status":    c.Writer.Status(),
					"path":      c.Request.URL.Path,
					"client_ip": clientIP,
				})
		}
	}
}

// StartMetricsCollector 启动指标收集器
func (m *Monitor) StartMetricsCollector() {
	ticker := time.NewTicker(30 * time.Second)
	go func() {
		for range ticker.C {
			m.Metrics.UpdateSystemMetrics()
		}
	}()
}

// Close 关闭监控组件
func (m *Monitor) Close() error {
	return nil
}

// generateTraceID 生成 16 字节随机十六进制字符串作为 Trace ID
func generateTraceID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// TraceIDMiddleware Gin 中间件 - 请求追踪 ID 生成与传播
func TraceIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		traceID := c.GetHeader("X-Trace-ID")
		if traceID == "" {
			traceID = c.GetHeader("X-Request-ID")
		}
		if traceID == "" {
			traceID = generateTraceID()
		}

		c.Set("trace_id", traceID)
		ctx := context.WithValue(c.Request.Context(), "trace_id", traceID)
		c.Request = c.Request.WithContext(ctx)
		c.Header("X-Trace-ID", traceID)

		c.Next()
	}
}
