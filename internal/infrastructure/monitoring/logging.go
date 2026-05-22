package monitoring

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"city-trace/pkg/config"
)

// logWriter 管理日志输出目标，支持文件截断
type logWriter struct {
	file *os.File
}

func (w *logWriter) Write(p []byte) (n int, err error) {
	if w.file != nil {
		return w.file.Write(p)
	}
	return os.Stdout.Write(p)
}

func (w *logWriter) Close() error {
	if w.file != nil {
		return w.file.Close()
	}
	return nil
}

// Logger 结构化日志记录器，基于 slog
type Logger struct {
	slog   *slog.Logger
	cfg    *config.MonitoringConfig
	env    string
	writer *logWriter
}

// NewLogger 创建结构化日志记录器
// env 参数用于选择输出格式：dev=TextHandler, prod/其他=JSONHandler
// 若 cfg.LogFile 不为空，则输出到该文件（每次启动清空）
func NewLogger(cfg *config.MonitoringConfig, env string) *Logger {
	level := parseLogLevel(cfg.LogLevel)

	opts := &slog.HandlerOptions{
		Level:     level,
		AddSource: true,
	}

	w := &logWriter{}
	if cfg.LogFile != "" {
		if dir := filepath.Dir(cfg.LogFile); dir != "." {
			os.MkdirAll(dir, 0755)
		}
		f, err := os.OpenFile(cfg.LogFile, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
		if err == nil {
			w.file = f
		}
	}

	var handler slog.Handler
	if env == "dev" {
		handler = slog.NewTextHandler(w, opts)
	} else {
		handler = slog.NewJSONHandler(w, opts)
	}

	return &Logger{
		slog:   slog.New(handler),
		cfg:    cfg,
		env:    env,
		writer: w,
	}
}

// NewTestLogger 创建丢弃输出的日志记录器，用于测试
func NewTestLogger() *Logger {
	handler := slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug})
	return &Logger{slog: slog.New(handler), cfg: &config.MonitoringConfig{LogLevel: "debug"}}
}

// parseLogLevel 将配置字符串转换为 slog.Level
func parseLogLevel(level string) slog.Level {
	switch level {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

// extractAttrs 从 context 提取 trace_id、span_id、user_id 作为 slog 参数
func extractAttrs(ctx context.Context) []any {
	var attrs []any
	if traceID := GetTraceID(ctx); traceID != "" {
		attrs = append(attrs, slog.String("trace_id", traceID))
	}
	if spanID := GetSpanID(ctx); spanID != "" {
		attrs = append(attrs, slog.String("span_id", spanID))
	}
	if userID := GetUserID(ctx); userID != "" {
		attrs = append(attrs, slog.String("user_id", userID))
	}
	return attrs
}

// WithContext 返回带有上下文信息的日志记录器
func (l *Logger) WithContext(ctx context.Context) *Logger {
	attrs := extractAttrs(ctx)
	if len(attrs) == 0 {
		return l
	}
	return &Logger{slog: l.slog.With(attrs...), cfg: l.cfg, env: l.env}
}

// Debug 记录 DEBUG 级别日志
func (l *Logger) Debug(ctx context.Context, msg string, args ...any) {
	l.WithContext(ctx).slog.Debug(msg, args...)
}

// Info 记录 INFO 级别日志
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.WithContext(ctx).slog.Info(msg, args...)
}

// Warn 记录 WARN 级别日志
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.WithContext(ctx).slog.Warn(msg, args...)
}

// Error 记录 ERROR 级别日志
func (l *Logger) Error(ctx context.Context, msg string, args ...any) {
	l.WithContext(ctx).slog.Error(msg, args...)
}

// maxBodyLogSize 记录请求体的最大字节数
const maxBodyLogSize = 1024

// LogHTTPRequest 记录 HTTP 请求
func (l *Logger) LogHTTPRequest(ctx context.Context, method, path, userAgent, clientIP string, status int, duration time.Duration, userID string, body string) {
	attrs := []slog.Attr{
		slog.String("http_method", method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.Duration("duration", duration),
		slog.String("client_ip", clientIP),
		slog.String("user_agent", userAgent),
	}
	if userID != "" {
		attrs = append(attrs, slog.String("user_id", userID))
	}
	if body != "" {
		attrs = append(attrs, slog.String("request_body", body))
	}

	level := slog.LevelInfo
	if status >= 500 {
		level = slog.LevelError
	} else if status >= 400 {
		level = slog.LevelWarn
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, level, "HTTP request", attrs...)
}

// LogDBOperation 记录数据库操作
func (l *Logger) LogDBOperation(ctx context.Context, operation, table string, duration time.Duration, err error) {
	attrs := []slog.Attr{
		slog.String("db_operation", operation),
		slog.String("table", table),
		slog.Duration("duration", duration),
	}
	if err != nil {
		attrs = append(attrs, slog.Any("error", err))
	}

	level := slog.LevelDebug
	if err != nil {
		level = slog.LevelError
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, level, "DB operation", attrs...)
}

// LogAIRequest 记录 AI 服务请求
func (l *Logger) LogAIRequest(ctx context.Context, operation string, duration time.Duration, err error) {
	attrs := []slog.Attr{
		slog.String("ai_operation", operation),
		slog.Duration("duration", duration),
	}
	if err != nil {
		attrs = append(attrs, slog.Any("error", err))
	}

	level := slog.LevelInfo
	if err != nil {
		level = slog.LevelError
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, level, "AI request", attrs...)
}

// LogBusinessEvent 记录业务事件
func (l *Logger) LogBusinessEvent(ctx context.Context, eventType string, details map[string]interface{}) {
	attrs := make([]slog.Attr, 0, 1+len(details))
	attrs = append(attrs, slog.String("event_type", eventType))
	for k, v := range details {
		attrs = append(attrs, slog.Any(k, v))
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, slog.LevelInfo, "Business event", attrs...)
}

// LogSecurityEvent 记录安全事件
func (l *Logger) LogSecurityEvent(ctx context.Context, eventType, severity string, details map[string]interface{}) {
	attrs := make([]slog.Attr, 0, 2+len(details))
	attrs = append(attrs, slog.String("event_type", eventType))
	attrs = append(attrs, slog.String("severity", severity))
	for k, v := range details {
		attrs = append(attrs, slog.Any(k, v))
	}

	level := slog.LevelWarn
	if severity == "high" || severity == "critical" {
		level = slog.LevelError
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, level, "Security event", attrs...)
}

// LogPerformanceIssue 记录性能问题
func (l *Logger) LogPerformanceIssue(ctx context.Context, issueType string, threshold, actual float64, details map[string]interface{}) {
	attrs := make([]slog.Attr, 0, 3+len(details))
	attrs = append(attrs, slog.String("issue_type", issueType))
	attrs = append(attrs, slog.Float64("threshold", threshold))
	attrs = append(attrs, slog.Float64("actual", actual))
	for k, v := range details {
		attrs = append(attrs, slog.Any(k, v))
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, slog.LevelWarn, "Performance issue", attrs...)
}

// LogSystemHealth 记录系统健康状态
func (l *Logger) LogSystemHealth(ctx context.Context, component string, status string, metrics map[string]interface{}) {
	attrs := make([]slog.Attr, 0, 2+len(metrics))
	attrs = append(attrs, slog.String("component", component))
	attrs = append(attrs, slog.String("status", status))
	for k, v := range metrics {
		attrs = append(attrs, slog.Any(k, v))
	}

	l.WithContext(ctx).slog.LogAttrs(ctx, slog.LevelInfo, "Health check", attrs...)
}

// GinLogger Gin 中间件 - 请求日志记录（含请求体）
func (l *Logger) GinLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		// 读取并缓存请求体（不影响后续 handler 读取）
		reqBody := captureRequestBody(c.Request)

		c.Next()

		latency := time.Since(start)

		if raw != "" {
			path = path + "?" + raw
		}

		userID, _ := c.Get("userID")
		userIDStr := ""
		if userID != nil {
			userIDStr = userID.(string)
		}

		l.LogHTTPRequest(
			c.Request.Context(),
			c.Request.Method,
			path,
			c.Request.UserAgent(),
			c.ClientIP(),
			c.Writer.Status(),
			latency,
			userIDStr,
			reqBody,
		)
	}
}

// shouldLogBody 判断是否应该记录请求体
func shouldLogBody(r *http.Request) bool {
	// 只记录可能包含文本数据的 method
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return false
	}
	return true
}

// captureBody 安全读取请求体，按文本判断截断，返回适合日志的字符串
func captureRequestBody(r *http.Request) string {
	if !shouldLogBody(r) {
		return ""
	}

	// 检查 Content-Type，只记录文本类型
	ct := r.Header.Get("Content-Type")
	if ct != "" {
		mediaType, _, _ := mime.ParseMediaType(ct)
		if !strings.HasPrefix(mediaType, "text/") &&
			mediaType != "application/json" &&
			mediaType != "application/x-www-form-urlencoded" &&
			mediaType != "application/xml" &&
			mediaType != "application/yaml" {
			return ""
		}
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		return ""
	}
	r.Body = io.NopCloser(bytes.NewReader(body)) // 恢复 body，让 handler 能继续读取

	if len(body) == 0 {
		return ""
	}

	if len(body) > maxBodyLogSize {
		return string(body[:maxBodyLogSize]) + "..."
	}
	return string(body)
}

// GinRecovery Gin 中间件 - 错误恢复和日志记录
func (l *Logger) GinRecovery() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(os.Stderr, func(c *gin.Context, err interface{}) {
		l.WithContext(c.Request.Context()).Error(c.Request.Context(), "Panic recovered",
			"error", fmt.Sprint(err),
			"url", c.Request.URL.String(),
			"method", c.Request.Method,
			"ip", c.ClientIP(),
		)

		c.AbortWithStatusJSON(500, gin.H{
			"error": gin.H{
				"code":    "INTERNAL_SERVER_ERROR",
				"message": "Internal server error",
			},
		})
	})
}

// GetTraceID 从上下文获取追踪 ID
func GetTraceID(ctx context.Context) string {
	if value := ctx.Value("trace_id"); value != nil {
		if traceID, ok := value.(string); ok {
			return traceID
		}
	}
	return ""
}

// GetSpanID 从上下文获取 Span ID
func GetSpanID(ctx context.Context) string {
	if value := ctx.Value("span_id"); value != nil {
		if spanID, ok := value.(string); ok {
			return spanID
		}
	}
	return ""
}

// GetUserID 从上下文获取用户 ID
func GetUserID(ctx context.Context) string {
	if value := ctx.Value("user_id"); value != nil {
		if userID, ok := value.(string); ok {
			return userID
		}
	}
	return ""
}

