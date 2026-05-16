// Package pagination 分页工具
// 提供统一的分页参数解析、SQL LIMIT/OFFSET 生成和分页响应构建。
package pagination

import (
	"math"
	"strconv"
)

// PageRequest 前端传入的分页请求参数
type PageRequest struct {
	Page    int `json:"page" form:"page"`
	Size    int `json:"size" form:"size"`
	Offset  int `json:"offset"`
	MaxSize int `json:"max_size,omitempty"`
}

// PageResponse 统一分页响应结构
type PageResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	Size       int         `json:"size"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
	HasNext    bool        `json:"has_next"`
	HasPrev    bool        `json:"has_prev"`
}

// Paginator 分页器，封装分页计算逻辑
type Paginator struct {
	page    int
	size    int
	total   int64
	maxSize int
}

// PaginationConfig 分页参数约束
type PaginationConfig struct {
	DefaultPageSize int
	MaxPageSize     int
}

// 包级别默认分页配置
var defaultPaginationConfig = PaginationConfig{
	DefaultPageSize: 10,
	MaxPageSize:     1000,
}

// SetDefaultPaginationConfig 覆盖包级别默认分页配置（在 main 中初始化时调用）
func SetDefaultPaginationConfig(config PaginationConfig) {
	defaultPaginationConfig = config
}

// NewPaginator 使用默认配置创建分页器
func NewPaginator(page, size int, total int64) *Paginator {
	return NewPaginatorWithConfig(page, size, total, PaginationConfig{
		DefaultPageSize: 10,
		MaxPageSize:     1000,
	})
}

// NewPaginatorWithConfig 使用自定义配置创建分页器（校验并修正非法参数）
func NewPaginatorWithConfig(page, size int, total int64, config PaginationConfig) *Paginator {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = config.DefaultPageSize
	}
	if size > config.MaxPageSize {
		size = config.MaxPageSize
	}
	return &Paginator{
		page:    page,
		size:    size,
		total:   total,
		maxSize: config.MaxPageSize,
	}
}

func (p *Paginator) GetPage() int      { return p.page }
func (p *Paginator) GetSize() int      { return p.size }
func (p *Paginator) GetTotal() int64   { return p.total }
func (p *Paginator) GetOffset() int    { return (p.page - 1) * p.size }
func (p *Paginator) GetLimit() int     { return p.size }

// GetTotalPages 计算总页数
func (p *Paginator) GetTotalPages() int {
	if p.size == 0 {
		return 0
	}
	return int(math.Ceil(float64(p.total) / float64(p.size)))
}

func (p *Paginator) HasNext() bool { return int64(p.page*p.size) < p.total }
func (p *Paginator) HasPrev() bool { return p.page > 1 }
func (p *Paginator) IsValid() bool { return p.page >= 1 && p.size >= 1 && p.size <= p.maxSize }

// ToResponse 将 data 列表包装为分页响应
func (p *Paginator) ToResponse(data interface{}) *PageResponse {
	return &PageResponse{
		Data:       data,
		Page:       p.page,
		Size:       p.size,
		Total:      p.total,
		TotalPages: p.GetTotalPages(),
		HasNext:    p.HasNext(),
		HasPrev:    p.HasPrev(),
	}
}

// BuildPageSQL 在基础 SQL 后追加 LIMIT / OFFSET（使用 ? 占位符）
func (p *Paginator) BuildPageSQL(baseSQL string) string {
	return baseSQL + " LIMIT ? OFFSET ?"
}

// GetPageSQLArgs 返回 LIMIT / OFFSET 参数值
func (p *Paginator) GetPageSQLArgs() []interface{} {
	return []interface{}{p.size, p.GetOffset()}
}

// ParsePageRequest 从查询字符串解析分页参数
func ParsePageRequest(pageStr, sizeStr string) *PageRequest {
	return ParsePageRequestWithConfig(pageStr, sizeStr, PaginationConfig{
		DefaultPageSize: 10,
		MaxPageSize:     1000,
	})
}

// ParsePageRequestWithConfig 使用配置从查询字符串解析分页参数
func ParsePageRequestWithConfig(pageStr, sizeStr string, config PaginationConfig) *PageRequest {
	page := 1
	size := config.DefaultPageSize
	if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
		page = p
	}
	if s, err := strconv.Atoi(sizeStr); err == nil && s > 0 {
		size = s
		if size > config.MaxPageSize {
			size = config.MaxPageSize
		}
	}
	return &PageRequest{
		Page:    page,
		Size:    size,
		MaxSize: config.MaxPageSize,
	}
}

// ValidatePageParams 校验并修正分页参数
func ValidatePageParams(page, size int) (int, int) {
	return ValidatePageParamsWithConfig(page, size, defaultPaginationConfig)
}

func ValidatePageParamsWithConfig(page, size int, config PaginationConfig) (int, int) {
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = config.DefaultPageSize
	}
	if size > config.MaxPageSize {
		size = config.MaxPageSize
	}
	return page, size
}
