package models

import "time"

// Folder 文件夹 DB 模型（OpenAPI 中字段为 title，按设计变更改为 name）
type Folder struct {
	ID          string    `json:"folderId" db:"folder_id"`
	UserID      string    `json:"-" db:"user_id"`
	Name        string    `json:"title" db:"name"`
	Description *string   `json:"description,omitempty" db:"description"`
	CreateTime  time.Time `json:"createTime" db:"create_time"`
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
		CreateTime:  f.CreateTime,
	}
}
