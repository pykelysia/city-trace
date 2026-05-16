// Package monitoring 监控组件：结构化日志和 Prometheus 指标收集
package monitoring

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"city-trace/pkg/config"
)

// Logger 结构化日志记录器，包装标准 log.Logger
type Logger struct {
	*log.Logger
	cfg *config.MonitoringConfig
}

// NewLogger 创建日志记录器，输出到 stdout
func NewLogger(cfg *config.MonitoringConfig) (*Logger, error) {
	logger := log.New(os.Stdout, "[CityTrace] ", log.LstdFlags|log.Lshortfile)
	return &Logger{Logger: logger, cfg: cfg}, nil
}

// LogHTTPRequest 记录单次 HTTP 请求的方法、路径、状态码、耗时
func (l *Logger) LogHTTPRequest(method, path, userAgent, clientIP string, status int, duration time.Duration, userID string) {
	level := "INFO"
	if status >= 500 {
		level = "ERROR"
	} else if status >= 400 {
		level = "WARN"
	}
	entry := fmt.Sprintf("[%s] HTTP %s %s %d %v", level, method, path, status, duration)
	if userID != "" {
		entry += fmt.Sprintf(" user=%s", userID)
	}
	entry += fmt.Sprintf(" ip=%s", clientIP)
	l.Println(entry)
}

// GinLogger Gin 中间件：自动记录每个请求的访问日志
func (l *Logger) GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery
		c.Next()
		latency := time.Since(start)
		if raw != "" {
			path = path + "?" + raw
		}
		userID, _ := c.Get("user_id")
		userIDStr := ""
		if userID != nil {
			userIDStr = userID.(string)
		}
		l.LogHTTPRequest(c.Request.Method, path, c.Request.UserAgent(), c.ClientIP(), c.Writer.Status(), latency, userIDStr)
	}
}

// GinRecovery Gin 中间件：捕获 panic，记录堆栈后返回 500
func (l *Logger) GinRecovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(os.Stderr, func(c *gin.Context, err interface{}) {
		l.Printf("[ERROR] Panic recovered: %v url=%s method=%s ip=%s", err, c.Request.URL.String(), c.Request.Method, c.ClientIP())
		c.AbortWithStatusJSON(500, gin.H{"code": 1001, "msg": "服务器内部错误。"})
	})
}
