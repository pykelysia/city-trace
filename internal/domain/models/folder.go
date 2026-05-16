package models

import "time"

// DefaultFolderName 默认文件夹的内部名称，对用户不可见、不可删除
const DefaultFolderName = "__default__"

// Folder 文件夹 DB 模型
type Folder struct {
	ID          string    `json:"folderId" db:"id"`
	UserID      string    `json:"-" db:"user_id"`
	Name        string    `json:"title" db:"name"`
	Description *string   `json:"description,omitempty" db:"description"`
	CreatedAt   time.Time `json:"createTime" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// FolderInfo 文件夹详情
type FolderInfo struct {
	FolderID    string    `json:"folderId"`
	Name        string    `json:"title"`
	Description *string   `json:"description,omitempty"`
	CreateTime  time.Time `json:"createTime"`
	Journeys    []string  `json:"journeys"`
}

// FolderListItem 文件夹列表项（含行程计数）
type FolderListItem struct {
	FolderID     string `json:"folderId"`
	Name         string `json:"title"`
	JourneyCount int    `json:"journeyCount"`
}

// FolderListResponse 文件夹列表
type FolderListResponse struct {
	Folders []FolderListItem `json:"folders"`
}

// FolderDetail 文件夹详情（含分页行程列表）
type FolderDetail struct {
	Total       int           `json:"total"`
	Page        int           `json:"page"`
	Size        int           `json:"size"`
	FolderID    string        `json:"folderId"`
	Title       string        `json:"title"`
	Description *string       `json:"description,omitempty"`
	CreateTime  time.Time     `json:"createTime"`
	Journeys    []JourneyInfo `json:"journeys"`
}

func (f *Folder) ToInfo() FolderInfo {
	return FolderInfo{
		FolderID:    f.ID,
		Name:        f.Name,
		Description: f.Description,
		CreateTime:  f.CreatedAt,
	}
}
