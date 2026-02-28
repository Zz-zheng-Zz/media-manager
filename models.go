package main

import (
	"time"
)

// MediaFile 表示媒体文件的元数据
type MediaFile struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	Type          string    `json:"type"`
	Size          int64     `json:"size"`
	Path          string    `json:"path"`                     // 文件在服务器上的存储路径
	ThumbnailPath string    `json:"thumbnail_path,omitempty"` // 缩略图路径
	UploadedAt    time.Time `json:"uploaded_at"`
	IsImage       bool      `json:"is_image"`
	IsVideo       bool      `json:"is_video"`
	FormattedSize string    `json:"formatted_size"`
	FormattedDate string    `json:"formatted_date"`
	URL           string    `json:"url"` // 用于前端访问的URL
}

type ReorderRequest struct {
	IDs []string `json:"ids"`
}
