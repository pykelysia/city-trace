// Package database PostgreSQL 数据库连接管理
// 使用 sqlx 建立连接池，支持连接数、超时等参数从配置读取。
package database

import (
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"city-trace/pkg/config"
)

// DB 包装 sqlx.DB，对外暴露连接和基本操作
type DB struct {
	*sqlx.DB
	cfg *config.DatabaseConfig
}

// NewPostgresDB 根据配置创建并验证 PostgreSQL 连接池
func NewPostgresDB(cfg *config.DatabaseConfig) (*DB, error) {
	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%d sslmode=%s",
		cfg.Host, cfg.User, cfg.Password, cfg.Name, cfg.Port, cfg.SSLMode,
	)

	db, err := sqlx.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetimeMins) * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &DB{DB: db, cfg: cfg}, nil
}

// Ping 检测数据库连接是否存活
func (d *DB) Ping() error {
	return d.DB.Ping()
}

// Close 关闭数据库连接池
func (d *DB) Close() error {
	return d.DB.Close()
}
