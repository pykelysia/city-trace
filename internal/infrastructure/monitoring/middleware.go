package monitoring

import (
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
func NewMonitor(cfg *config.MonitoringConfig) (*Monitor, error) {
	metrics := NewMetrics(cfg)

	logger, err := NewLogger(cfg)
	if err != nil {
		return nil, err
	}

	return &Monitor{
		Metrics: metrics,
		Logger:  logger,
		Config:  cfg,
	}, nil
}

// MetricsHandler 返回Prometheus指标处理器
func (m *Monitor) MetricsHandler() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}

// MonitoringMiddleware 返回监控中间件集合
func (m *Monitor) MonitoringMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		start := time.Now()

		// 执行其他中间件和处理器
		c.Next()

		// 记录请求完成指标
		duration := time.Since(start)
		status := c.Writer.Status()
		method := c.Request.Method
		path := c.FullPath()

		// 记录HTTP指标
		m.Metrics.RecordHTTPRequest(method, path, status, duration)

		// 记录慢请求
		if duration > 5*time.Second {
			m.Logger.LogPerformanceIssue(c.Request.Context(), "slow_request",
				5000, float64(duration.Milliseconds()),
				map[string]interface{}{
					"method": method,
					"path":   path,
					"status": status,
				})
		}

		// 记录错误请求
		if status >= 400 {
			m.Logger.LogHTTPRequest(c.Request.Context(), method, path,
				c.Request.UserAgent(), c.ClientIP(), status, duration, "")
		}
	}
}

// HealthCheckMiddleware 健康检查中间件
func (m *Monitor) HealthCheckMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录健康检查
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
		// 监控可疑请求模式
		userAgent := c.Request.UserAgent()
		clientIP := c.ClientIP()

		// 检查可疑的User-Agent
		if len(userAgent) > 500 {
			m.Logger.LogSecurityEvent(c.Request.Context(), "suspicious_user_agent", "medium",
				map[string]interface{}{
					"user_agent": userAgent[:100] + "...",
					"client_ip":  clientIP,
				})
		}

		c.Next()

		// 检查异常响应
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
	// 定期更新系统指标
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
