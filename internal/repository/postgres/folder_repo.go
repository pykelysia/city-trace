package postgres

import (
	"context"
	"fmt"

	"city-trace/internal/domain/models"
	"city-trace/internal/infrastructure/database"
)

// FolderRepository 文件夹数据访问层
type FolderRepository struct {
	db *database.DB
}

func NewFolderRepository(db *database.DB) *FolderRepository {
	return &FolderRepository{db: db}
}

// Create 创建文件夹
func (r *FolderRepository) Create(ctx context.Context, f *models.Folder) error {
	query := `INSERT INTO folders (id, user_id, name, description)
	          VALUES ($1, $2, $3, $4)
	          RETURNING created_at, updated_at`
	err := r.db.QueryRowContext(ctx, query,
		f.ID, f.UserID, f.Name, f.Description,
	).Scan(&f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create folder: %w", err)
	}
	return nil
}

// GetByID 按 ID 查询文件夹
func (r *FolderRepository) GetByID(ctx context.Context, id string) (*models.Folder, error) {
	var f models.Folder
	err := r.db.GetContext(ctx, &f, "SELECT * FROM folders WHERE id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("get folder by id: %w", err)
	}
	return &f, nil
}

// GetByUserAndName 按用户和名称查询文件夹
func (r *FolderRepository) GetByUserAndName(ctx context.Context, userID, name string) (*models.Folder, error) {
	var f models.Folder
	err := r.db.GetContext(ctx, &f, "SELECT * FROM folders WHERE user_id = $1 AND name = $2", userID, name)
	if err != nil {
		return nil, fmt.Errorf("get folder by user and name: %w", err)
	}
	return &f, nil
}

// GetDefaultByUserID 获取用户的默认文件夹
func (r *FolderRepository) GetDefaultByUserID(ctx context.Context, userID string) (*models.Folder, error) {
	return r.GetByUserAndName(ctx, userID, models.DefaultFolderName)
}

// GetListByUser 获取用户所有文件夹
func (r *FolderRepository) GetListByUser(ctx context.Context, userID string) ([]models.Folder, error) {
	var folders []models.Folder
	err := r.db.SelectContext(ctx, &folders,
		"SELECT * FROM folders WHERE user_id = $1 ORDER BY created_at ASC", userID)
	if err != nil {
		return nil, fmt.Errorf("list folders: %w", err)
	}
	return folders, nil
}

// CountJourneysByFolder 统计文件夹中的行程数
func (r *FolderRepository) CountJourneysByFolder(ctx context.Context, folderID string) (int, error) {
	var count int
	err := r.db.GetContext(ctx, &count,
		"SELECT COUNT(*) FROM journeys WHERE folder_id = $1", folderID)
	if err != nil {
		return 0, fmt.Errorf("count journeys in folder: %w", err)
	}
	return count, nil
}

// Update 更新文件夹
func (r *FolderRepository) Update(ctx context.Context, f *models.Folder) error {
	query := `UPDATE folders SET name = $1, description = $2, updated_at = CURRENT_TIMESTAMP
	          WHERE id = $3
	          RETURNING updated_at`
	err := r.db.QueryRowContext(ctx, query, f.Name, f.Description, f.ID).Scan(&f.UpdatedAt)
	if err != nil {
		return fmt.Errorf("update folder: %w", err)
	}
	return nil
}

// Delete 删除文件夹
func (r *FolderRepository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM folders WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("delete folder: %w", err)
	}
	return nil
}

// MoveJourneyIn 将行程移入文件夹
func (r *FolderRepository) MoveJourneyIn(ctx context.Context, folderID, journeyID string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE journeys SET folder_id = $1, updated_at = CURRENT_TIMESTAMP WHERE id = $2",
		folderID, journeyID)
	if err != nil {
		return fmt.Errorf("move journey into folder: %w", err)
	}
	return nil
}

// MoveJourneyOut 将行程移出文件夹
func (r *FolderRepository) MoveJourneyOut(ctx context.Context, journeyID string) error {
	_, err := r.db.ExecContext(ctx,
		"UPDATE journeys SET folder_id = NULL, updated_at = CURRENT_TIMESTAMP WHERE id = $1",
		journeyID)
	if err != nil {
		return fmt.Errorf("move journey out of folder: %w", err)
	}
	return nil
}
