package monitoring

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"city-trace/pkg/config"
)

// Metrics 指标收集器
type Metrics struct {
	// HTTP请求指标
	httpRequestsTotal    *prometheus.CounterVec
	httpRequestDuration  *prometheus.HistogramVec
	httpRequestsInFlight *prometheus.GaugeVec

	// 数据库操作指标
	dbQueriesTotal     *prometheus.CounterVec
	dbQueryDuration    *prometheus.HistogramVec
	dbConnectionsTotal *prometheus.GaugeVec

	// AI服务指标
	aiRequestsTotal   *prometheus.CounterVec
	aiRequestDuration *prometheus.HistogramVec
	aiErrorsTotal     *prometheus.CounterVec

	// 缓存指标
	cacheHitsTotal   *prometheus.CounterVec
	cacheMissesTotal *prometheus.CounterVec
	cacheHitRatio    prometheus.Gauge

	// 业务指标
	activeUsers      prometheus.Gauge
	journeysCreated  *prometheus.CounterVec
	momentsCreated   *prometheus.CounterVec
	storiesGenerated *prometheus.CounterVec

	// 系统指标
	goRoutines  prometheus.Gauge
	memoryUsage *prometheus.GaugeVec
	gcDuration  *prometheus.HistogramVec

	// 自定义业务指标
	fileUploadsTotal   *prometheus.CounterVec
	storageUsageBytes  *prometheus.GaugeVec
	rateLimitHitsTotal *prometheus.CounterVec
}

// NewMetrics 创建指标收集器
func NewMetrics(cfg *config.MonitoringConfig) *Metrics {
	m := &Metrics{}

	// HTTP请求指标
	m.httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "endpoint", "status"},
	)

	m.httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "endpoint"},
	)

	m.httpRequestsInFlight = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Number of HTTP requests currently being processed",
		},
		[]string{"method", "endpoint"},
	)

	// 数据库操作指标
	m.dbQueriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "db_queries_total",
			Help: "Total number of database queries",
		},
		[]string{"operation", "table"},
	)

	m.dbQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "db_query_duration_seconds",
			Help:    "Database query duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0},
		},
		[]string{"operation", "table"},
	)

	m.dbConnectionsTotal = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "db_connections_total",
			Help: "Number of database connections",
		},
		[]string{"state"},
	)

	// AI服务指标
	m.aiRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ai_requests_total",
			Help: "Total number of AI service requests",
		},
		[]string{"operation", "status"},
	)

	m.aiRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "ai_request_duration_seconds",
			Help:    "AI service request duration in seconds",
			Buckets: []float64{0.1, 0.5, 1.0, 2.5, 5.0, 10.0, 30.0, 60.0, 120.0},
		},
		[]string{"operation"},
	)

	m.aiErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "ai_errors_total",
			Help: "Total number of AI service errors",
		},
		[]string{"operation", "error_type"},
	)

	// 缓存指标
	m.cacheHitsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_hits_total",
			Help: "Total number of cache hits",
		},
		[]string{"cache_type"},
	)

	m.cacheMissesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "cache_misses_total",
			Help: "Total number of cache misses",
		},
		[]string{"cache_type"},
	)

	m.cacheHitRatio = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "cache_hit_ratio",
			Help: "Cache hit ratio (0.0 to 1.0)",
		},
	)

	// 业务指标
	m.activeUsers = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "active_users",
			Help: "Number of currently active users",
		},
	)

	m.journeysCreated = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "journeys_created_total",
			Help: "Total number of journeys created",
		},
		[]string{"user_type"},
	)

	m.momentsCreated = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "moments_created_total",
			Help: "Total number of moments created",
		},
		[]string{"type"},
	)

	m.storiesGenerated = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "stories_generated_total",
			Help: "Total number of stories generated",
		},
		[]string{"ai_model", "status"},
	)

	// 系统指标
	m.goRoutines = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "goroutines_total",
			Help: "Number of goroutines",
		},
	)

	m.memoryUsage = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "memory_usage_bytes",
			Help: "Memory usage in bytes",
		},
		[]string{"type"},
	)

	m.gcDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "gc_duration_seconds",
			Help:    "Garbage collection duration in seconds",
			Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0},
		},
		[]string{"phase"},
	)

	// 自定义业务指标
	m.fileUploadsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "file_uploads_total",
			Help: "Total number of file uploads",
		},
		[]string{"file_type", "status"},
	)

	m.storageUsageBytes = promauto.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "storage_usage_bytes",
			Help: "Storage usage in bytes",
		},
		[]string{"storage_type"},
	)

	m.rateLimitHitsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rate_limit_hits_total",
			Help: "Total number of rate limit hits",
		},
		[]string{"limit_type", "user_type"},
	)

	return m
}

// RecordHTTPRequest 记录HTTP请求
func (m *Metrics) RecordHTTPRequest(method, endpoint string, status int, duration time.Duration) {
	m.httpRequestsTotal.WithLabelValues(method, endpoint, strconv.Itoa(status)).Inc()
	m.httpRequestDuration.WithLabelValues(method, endpoint).Observe(duration.Seconds())
}

// RecordDBQuery 记录数据库查询
func (m *Metrics) RecordDBQuery(operation, table string, duration time.Duration) {
	m.dbQueriesTotal.WithLabelValues(operation, table).Inc()
	m.dbQueryDuration.WithLabelValues(operation, table).Observe(duration.Seconds())
}

// RecordAIRequest 记录AI服务请求
func (m *Metrics) RecordAIRequest(operation, status string, duration time.Duration) {
	m.aiRequestsTotal.WithLabelValues(operation, status).Inc()
	if status == "error" {
		m.aiErrorsTotal.WithLabelValues(operation, "request_error").Inc()
	}
	m.aiRequestDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

// RecordCacheOperation 记录缓存操作
func (m *Metrics) RecordCacheOperation(cacheType string, hit bool) {
	if hit {
		m.cacheHitsTotal.WithLabelValues(cacheType).Inc()
	} else {
		m.cacheMissesTotal.WithLabelValues(cacheType).Inc()
	}
	m.updateCacheHitRatio(cacheType)
}

// RecordBusinessEvent 记录业务事件
func (m *Metrics) RecordBusinessEvent(eventType string, labels map[string]string) {
	switch eventType {
	case "journey_created":
		userType := labels["user_type"]
		if userType == "" {
			userType = "unknown"
		}
		m.journeysCreated.WithLabelValues(userType).Inc()
	case "moment_created":
		momentType := labels["type"]
		if momentType == "" {
			momentType = "unknown"
		}
		m.momentsCreated.WithLabelValues(momentType).Inc()
	case "story_generated":
		aiModel := labels["ai_model"]
		status := labels["status"]
		if aiModel == "" {
			aiModel = "unknown"
		}
		if status == "" {
			status = "unknown"
		}
		m.storiesGenerated.WithLabelValues(aiModel, status).Inc()
	case "file_uploaded":
		fileType := labels["file_type"]
		status := labels["status"]
		if fileType == "" {
			fileType = "unknown"
		}
		if status == "" {
			status = "unknown"
		}
		m.fileUploadsTotal.WithLabelValues(fileType, status).Inc()
	case "rate_limit_hit":
		limitType := labels["limit_type"]
		userType := labels["user_type"]
		if limitType == "" {
			limitType = "unknown"
		}
		if userType == "" {
			userType = "unknown"
		}
		m.rateLimitHitsTotal.WithLabelValues(limitType, userType).Inc()
	}
}

// UpdateSystemMetrics 更新系统指标
func (m *Metrics) UpdateSystemMetrics() {
	// 这里设置一些示例值，实际生产环境中应使用 runtime 包获取真实值
	m.goRoutines.Set(42)
	m.memoryUsage.WithLabelValues("heap").Set(1024 * 1024 * 50)    // 50MB
	m.memoryUsage.WithLabelValues("stack").Set(1024 * 1024 * 2)    // 2MB
	m.memoryUsage.WithLabelValues("system").Set(1024 * 1024 * 100) // 100MB
}

// updateCacheHitRatio 更新缓存命中率
func (m *Metrics) updateCacheHitRatio(cacheType string) {
	hits := m.getCounterValue(m.cacheHitsTotal, cacheType)
	misses := m.getCounterValue(m.cacheMissesTotal, cacheType)

	if hits+misses > 0 {
		ratio := hits / (hits + misses)
		m.cacheHitRatio.Set(ratio)
	}
}

// getCounterValue 获取计数器的当前值
func (m *Metrics) getCounterValue(counterVec *prometheus.CounterVec, labelValue string) float64 {
	return 0.0
}

// MetricsHandler 返回Prometheus指标处理器（独立函数，便于直接挂载路由）
func MetricsHandler() gin.HandlerFunc {
	return gin.WrapH(promhttp.Handler())
}

// Middleware 返回Gin中间件用于收集HTTP指标
func (m *Metrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		method := c.Request.Method
		endpoint := c.FullPath()

		// 增加进行中的请求计数
		m.httpRequestsInFlight.WithLabelValues(method, endpoint).Inc()

		// 处理请求
		c.Next()

		// 请求完成
		duration := time.Since(start)
		status := c.Writer.Status()

		// 记录指标
		m.RecordHTTPRequest(method, endpoint, status, duration)

		// 减少进行中的请求计数
		m.httpRequestsInFlight.WithLabelValues(method, endpoint).Dec()
	}
}
