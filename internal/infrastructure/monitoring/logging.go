package monitoring

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	"city-trace/pkg/config"
)

// Logger 结构化日志记录器
type Logger struct {
	*log.Logger
	cfg *config.MonitoringConfig
}

// NewLogger 创建结构化日志记录器
func NewLogger(cfg *config.MonitoringConfig) (*Logger, error) {
	logger := log.New(os.Stdout, "[CityTrace] ", log.LstdFlags|log.Lshortfile)

	return &Logger{
		Logger: logger,
		cfg:    cfg,
	}, nil
}

// WithContext 返回带有上下文信息的日志记录器
func (l *Logger) WithContext(ctx context.Context) *Logger {
	return l
}

// LogHTTPRequest 记录HTTP请求
func (l *Logger) LogHTTPRequest(ctx context.Context, method, path, userAgent, clientIP string, status int, duration time.Duration, userID string) {
	level := "INFO"
	if status >= 500 {
		level = "ERROR"
	} else if status >= 400 {
		level = "WARN"
	}

	logEntry := fmt.Sprintf("[%s] HTTP %s %s %d %v", level, method, path, status, duration)
	if userID != "" {
		logEntry += fmt.Sprintf(" user=%s", userID)
	}
	logEntry += fmt.Sprintf(" ip=%s", clientIP)

	l.Println(logEntry)
}

// LogDBOperation 记录数据库操作
func (l *Logger) LogDBOperation(ctx context.Context, operation, table string, duration time.Duration, err error) {
	level := "DEBUG"
	if err != nil {
		level = "ERROR"
	}

	logEntry := fmt.Sprintf("[%s] DB %s %s %v", level, operation, table, duration)
	if err != nil {
		logEntry += fmt.Sprintf(" error=%v", err)
	}

	l.Println(logEntry)
}

// LogAIRequest 记录AI服务请求
func (l *Logger) LogAIRequest(ctx context.Context, operation string, duration time.Duration, err error) {
	level := "INFO"
	if err != nil {
		level = "ERROR"
	}

	logEntry := fmt.Sprintf("[%s] AI %s %v", level, operation, duration)
	if err != nil {
		logEntry += fmt.Sprintf(" error=%v", err)
	}

	l.Println(logEntry)
}

// LogBusinessEvent 记录业务事件
func (l *Logger) LogBusinessEvent(ctx context.Context, eventType string, details map[string]interface{}) {
	logEntry := fmt.Sprintf("[INFO] Business event: %s", eventType)
	for k, v := range details {
		logEntry += fmt.Sprintf(" %s=%v", k, v)
	}

	l.Println(logEntry)
}

// LogSecurityEvent 记录安全事件
func (l *Logger) LogSecurityEvent(ctx context.Context, eventType, severity string, details map[string]interface{}) {
	logEntry := fmt.Sprintf("[%s] Security event: %s", severity, eventType)
	for k, v := range details {
		logEntry += fmt.Sprintf(" %s=%v", k, v)
	}

	l.Println(logEntry)
}

// LogPerformanceIssue 记录性能问题
func (l *Logger) LogPerformanceIssue(ctx context.Context, issueType string, threshold, actual float64, details map[string]interface{}) {
	logEntry := fmt.Sprintf("[WARN] Performance issue: %s threshold=%.2f actual=%.2f",
		issueType, threshold, actual)
	for k, v := range details {
		logEntry += fmt.Sprintf(" %s=%v", k, v)
	}

	l.Println(logEntry)
}

// LogSystemHealth 记录系统健康状态
func (l *Logger) LogSystemHealth(ctx context.Context, component string, status string, metrics map[string]interface{}) {
	logEntry := fmt.Sprintf("[INFO] Health check: %s status=%s", component, status)
	for k, v := range metrics {
		logEntry += fmt.Sprintf(" %s=%v", k, v)
	}

	l.Println(logEntry)
}

// GinLogger Gin中间件 - 请求日志记录
func (l *Logger) GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 处理请求
		c.Next()

		// 记录请求结束
		end := time.Now()
		latency := end.Sub(start)

		if raw != "" {
			path = path + "?" + raw
		}

		// 获取用户信息 - 使用当前项目约定的键名 "userID"
		userID, _ := c.Get("userID")
		userIDStr := ""
		if userID != nil {
			userIDStr = userID.(string)
		}

		// 记录HTTP请求
		l.LogHTTPRequest(
			c.Request.Context(),
			c.Request.Method,
			path,
			c.Request.UserAgent(),
			c.ClientIP(),
			c.Writer.Status(),
			latency,
			userIDStr,
		)
	}
}

// GinRecovery Gin中间件 - 错误恢复和日志记录
func (l *Logger) GinRecovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(os.Stderr, func(c *gin.Context, err interface{}) {
		l.WithContext(c.Request.Context()).Printf("[ERROR] Panic recovered: %v url=%s method=%s ip=%s",
			err, c.Request.URL.String(), c.Request.Method, c.ClientIP())

		c.AbortWithStatusJSON(500, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_SERVER_ERROR",
				"message": "Internal server error",
			},
		})
	})
}

// GetTraceID 从上下文获取追踪ID
func GetTraceID(ctx context.Context) string {
	if value := ctx.Value("trace_id"); value != nil {
		if traceID, ok := value.(string); ok {
			return traceID
		}
	}
	return ""
}

// GetSpanID 从上下文获取Span ID
func GetSpanID(ctx context.Context) string {
	if value := ctx.Value("span_id"); value != nil {
		if spanID, ok := value.(string); ok {
			return spanID
		}
	}
	return ""
}

// GetUserID 从上下文获取用户ID
func GetUserID(ctx context.Context) string {
	if value := ctx.Value("user_id"); value != nil {
		if userID, ok := value.(string); ok {
			return userID
		}
	}
	return ""
}
