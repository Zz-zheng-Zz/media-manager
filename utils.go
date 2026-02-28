package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// 检查是否支持的媒体类型
func isSupportedMediaType(fileType string) bool {
	return strings.HasPrefix(fileType, "image/") || strings.HasPrefix(fileType, "video/")
}

// 检查是否为视频文件
func isVideo(fileType string) bool {
	return strings.HasPrefix(fileType, "video/")
}

// 检查是否为图片文件
func isImage(fileType string) bool {
	return strings.HasPrefix(fileType, "image/")
}

// 格式化文件大小
func formatFileSize(bytes int64) string {
	if bytes == 0 {
		return "0 Bytes"
	}
	const k = 1024
	sizes := []string{"Bytes", "KB", "MB", "GB"}
	i := 0
	size := float64(bytes)

	for size >= k && i < len(sizes)-1 {
		size /= k
		i++
	}

	return fmt.Sprintf("%.2f %s", size, sizes[i])
}

// 格式化日期
func formatDate(date time.Time) string {
	return date.Format("2006-01-02 15:04")
}

func getDiskUsage(path string) string {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return "未知"
	}
	free := uint64(stat.Bavail) * uint64(stat.Bsize)
	displayFree := float64(free)
	
	if displayFree > 1024*1024*1024 {
		return fmt.Sprintf("%.2f GB", displayFree/(1024*1024*1024))
	}
	return fmt.Sprintf("%.2f MB", displayFree/(1024*1024))
}

func compressVideo(inputPath string, resolution string) (int64, error) {
	scale := "scale=-2:1080"
	if resolution == "720p" {
		scale = "scale=-2:720"
	}

	outputPath := inputPath + ".temp.mp4"
	// Use ffmpeg to compress
	cmd := exec.Command("ffmpeg", "-i", inputPath, "-vf", scale, "-c:v", "libx264", "-crf", "23", "-c:a", "copy", outputPath)
	if err := cmd.Run(); err != nil {
		return 0, err
	}

	// Get new size
	info, err := os.Stat(outputPath)
	if err != nil {
		return 0, err
	}
	newSize := info.Size()

	// Replace original
	if err := os.Rename(outputPath, inputPath); err != nil {
		return 0, err
	}

	return newSize, nil
}
