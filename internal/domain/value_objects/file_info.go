package value_objects

import "strings"

// FileInfo 文件元信息值对象，用于文件类型判断和元数据传递
type FileInfo struct {
	Name      string `json:"name"`
	Size      int64  `json:"size"`
	MimeType  string `json:"mimeType"`
	Extension string `json:"extension"`
}

func NewFileInfo(name string, size int64, mimeType string) *FileInfo {
	ext := ""
	if idx := strings.LastIndex(name, "."); idx != -1 {
		ext = name[idx:]
	}
	return &FileInfo{
		Name:      name,
		Size:      size,
		MimeType:  mimeType,
		Extension: ext,
	}
}

func (f *FileInfo) IsImage() bool {
	return strings.HasPrefix(f.MimeType, "image/")
}

func (f *FileInfo) IsAudio() bool {
	return strings.HasPrefix(f.MimeType, "audio/")
}
