package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/cache"
)

const (
	fileCachePrefix     = "file:"
	fileCacheTTL        = 24 * time.Hour
	userFileListPrefix  = "user_files:"
	userFileListTTL     = 72 * time.Hour
)

// FileCache 文件元数据缓存
type FileCache struct {
	client *cache.RedisClient
}

func NewFileCache(client *cache.RedisClient) *FileCache {
	return &FileCache{client: client}
}

func fileCacheKey(fileID string) string {
	return fileCachePrefix + fileID
}

func userFileListKey(userID string) string {
	return userFileListPrefix + userID
}

// Set 缓存文件记录
func (c *FileCache) Set(ctx context.Context, record *models.FileRecord) error {
	data, err := json.Marshal(record)
	if err != nil {
		return fmt.Errorf("marshal file record: %w", err)
	}
	pipe := c.client.TxPipeline()
	pipe.Set(ctx, fileCacheKey(record.ID), data, fileCacheTTL)
	pipe.SAdd(ctx, userFileListKey(record.UserID), record.ID)
	pipe.Expire(ctx, userFileListKey(record.UserID), userFileListTTL)
	_, err = pipe.Exec(ctx)
	return err
}

// Get 获取缓存的文件记录
func (c *FileCache) Get(ctx context.Context, fileID string) (*models.FileRecord, error) {
	data, err := c.client.Get(ctx, fileCacheKey(fileID)).Bytes()
	if err != nil {
		return nil, fmt.Errorf("get file cache: %w", err)
	}
	var record models.FileRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return nil, fmt.Errorf("unmarshal file record: %w", err)
	}
	return &record, nil
}

// Delete 删除文件缓存和用户列表中的引用
func (c *FileCache) Delete(ctx context.Context, userID, fileID string) error {
	pipe := c.client.TxPipeline()
	pipe.Del(ctx, fileCacheKey(fileID))
	pipe.SRem(ctx, userFileListKey(userID), fileID)
	_, err := pipe.Exec(ctx)
	return err
}

// GetUserFileIDs 获取用户的所有文件ID列表
func (c *FileCache) GetUserFileIDs(ctx context.Context, userID string) ([]string, error) {
	ids, err := c.client.SMembers(ctx, userFileListKey(userID)).Result()
	if err != nil {
		return nil, fmt.Errorf("get user file ids: %w", err)
	}
	return ids, nil
}
