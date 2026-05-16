package models

import "time"

// FileRecord 文件元数据，记录上传文件的基本信息
type FileRecord struct {
	ID        string    `json:"fileId" db:"file_id"`
	UserID    string    `json:"userId" db:"user_id"`
	FileType  string    `json:"type" db:"file_type"`
	URL       string    `json:"url" db:"url"`
	Size      int64     `json:"size" db:"size"`
	MimeType  string    `json:"mimeType" db:"mime_type"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}
