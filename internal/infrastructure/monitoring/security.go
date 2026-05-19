package monitoring

import (
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// SecurityMonitor 请求安全中间件，检测常见恶意模式
type SecurityMonitor struct {
	mu             sync.RWMutex
	blockedIPs     map[string]time.Time
	maxBodySize    int64
	sensitivePaths []string
}

// NewSecurityMonitor 创建安全监控
func NewSecurityMonitor() *SecurityMonitor {
	return &SecurityMonitor{
		blockedIPs:     make(map[string]time.Time),
		maxBodySize:    10 << 20, // 10MB
		sensitivePaths: []string{"/etc/passwd", "../../", "..\\", ".env"},
	}
}

// Middleware Gin 安全中间件
func (m *SecurityMonitor) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查请求体大小
		if c.Request.ContentLength > m.maxBodySize {
			c.AbortWithStatusJSON(413, gin.H{"error": "Request body too large"})
			return
		}

		// 检查路径穿越
		for _, pattern := range m.sensitivePaths {
			if strings.Contains(c.Request.URL.Path, pattern) {
				c.AbortWithStatusJSON(400, gin.H{"error": "Invalid request path"})
				return
			}
		}

		c.Next()
	}
}

// MiddlewareChain 返回安全相关的中间件链
func SecurityMiddleware() gin.HandlerFunc {
	m := NewSecurityMonitor()
	return m.Middleware()
}
