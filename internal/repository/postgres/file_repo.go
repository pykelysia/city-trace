package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// FileRepository 文件元数据数据访问层
type FileRepository struct {
	db *database.DB
}

func NewFileRepository(db *database.DB) *FileRepository {
	return &FileRepository{db: db}
}

// Create 创建文件记录
func (r *FileRepository) Create(ctx context.Context, record *models.FileRecord) error {
	query := `INSERT INTO file_records (file_id, user_id, file_type, url, size, mime_type)
	          VALUES ($1, $2, $3, $4, $5, $6)
	          RETURNING created_at`
	err := r.db.QueryRowContext(ctx, query,
		record.ID, record.UserID, record.FileType,
		record.URL, record.Size, record.MimeType,
	).Scan(&record.CreatedAt)
	if err != nil {
		return fmt.Errorf("create file record: %w", err)
	}
	return nil
}

// GetByID 按文件 ID 查询
func (r *FileRepository) GetByID(ctx context.Context, id string) (*models.FileRecord, error) {
	var record models.FileRecord
	err := r.db.GetContext(ctx, &record,
		"SELECT * FROM file_records WHERE file_id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get file record: %w", err)
	}
	return &record, nil
}

// Delete 删除文件记录
func (r *FileRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx,
		"DELETE FROM file_records WHERE file_id = $1", id)
	if err != nil {
		return fmt.Errorf("delete file record: %w", err)
	}
	return nil
}

// ListByUser 按用户 ID 分页查询文件列表
func (r *FileRepository) ListByUser(ctx context.Context, userID, fileType string, limit, offset int) ([]models.FileRecord, int64, error) {
	var total int64
	countQuery := "SELECT COUNT(*) FROM file_records WHERE user_id = $1"
	args := []interface{}{userID}

	if fileType != "" {
		countQuery += " AND file_type = $2"
		args = append(args, fileType)
	}

	err := r.db.GetContext(ctx, &total, countQuery, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("count file records: %w", err)
	}

	if total == 0 {
		return []models.FileRecord{}, 0, nil
	}

	dataQuery := `SELECT file_id, user_id, file_type, url, size, mime_type, created_at
	               FROM file_records WHERE user_id = $1`
	dataArgs := []interface{}{userID}

	if fileType != "" {
		dataQuery += " AND file_type = $2"
		dataArgs = append(dataArgs, fileType)
	}

	dataQuery += " ORDER BY created_at DESC LIMIT $3 OFFSET $4"
	dataArgs = append(dataArgs, limit, offset)

	var records []models.FileRecord
	err = r.db.SelectContext(ctx, &records, dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list file records: %w", err)
	}

	return records, total, nil
}
