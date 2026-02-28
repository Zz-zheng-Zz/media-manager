package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// CORS Middleware
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}

func renderMainPage(c *gin.Context) {
	// 获取所有媒体文件
	mediaFiles, err := getAllMediaFiles()
	if err != nil {
		log.Printf("Error loading media files: %v", err)
		c.HTML(http.StatusInternalServerError, "index.html", gin.H{
			"Error": "加载媒体文件失败",
		})
		return
	}

	// 分离图片和视频
	var images, videos []MediaFile
	for _, file := range mediaFiles {
		file.IsImage = strings.HasPrefix(file.Type, "image/")
		file.IsVideo = strings.HasPrefix(file.Type, "video/")
		file.FormattedSize = formatFileSize(file.Size)
		file.FormattedDate = formatDate(file.UploadedAt)
		// 对于非示例文件，使用实际存储路径
		if !strings.HasPrefix(file.ID, "sample") {
			file.URL = "/storage/" + filepath.Base(file.Path)

			if file.ThumbnailPath != "" {
				file.ThumbnailPath = "/storage/thumbnails/" + filepath.Base(file.ThumbnailPath)
			}
		}

		// 处理示例数据
		if strings.HasPrefix(file.ID, "sample") {
			// 示例图片使用随机生成的图片URL
			if file.IsImage {
				// 使用不同的提示词生成不同的示例图片
				prompt := "Beautiful landscape photography"
				if file.ID == "sample1" {
					prompt = "Mountain lake scenery with clear blue water"
				} else if file.ID == "sample2" {
					prompt = "Forest river flowing through autumn trees"
				}
				file.URL = fmt.Sprintf("https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=%25s&sign=9e0d43819c415560b1a7f9fd9ead0156", prompt)
			}
			// 示例视频使用缩略图
			if file.IsVideo {
				prompt := "Video thumbnail placeholder"
				if file.ID == "sample3" {
					prompt = "Nature documentary footage thumbnail"
				} else if file.ID == "sample4" {
					prompt = "Urban cityscape video thumbnail"
				}
				file.ThumbnailPath = fmt.Sprintf("https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=%25s&sign=9e0d43819c415560b1a7f9fd9ead0156", prompt)
			}
		}

		if file.IsImage {
			images = append(images, file)
		} else if file.IsVideo {
			videos = append(videos, file)
		}
	}

	// 生成今天的认证码（不显示给用户）
	today := time.Now()
	month := fmt.Sprintf("%02d", today.Month())
	day := fmt.Sprintf("%02d", today.Day())
	todayAuthCode := month + day + "zzt"

	// 认证状态
	_, err = c.Cookie("isAuthenticated")
	isAuthenticated := err == nil

	c.HTML(http.StatusOK, "index.html", gin.H{
		"TotalCount":      len(mediaFiles),
		"FreeSpace":       getDiskUsage(storageDir),
		"ImageCount":      len(images),
		"VideoCount":      len(videos),
		"Images":          images,
		"Videos":          videos,
		"CurrentYear":     time.Now().Year(),
		"TodayAuthCode":   todayAuthCode,
		"IsAuthenticated": isAuthenticated,
	})
}

func processSingleFile(c *gin.Context, fileHeader *multipart.FileHeader, compression string) (*MediaFile, error) {
	file, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// 检查文件大小（限制10GB）
	const maxSize = 10 * 1024 * 1024 * 1024 // 10GB
	if fileHeader.Size > maxSize {
		return nil, fmt.Errorf("文件大小不能超过10GB")
	}

	// 检查文件类型
	fileType := fileHeader.Header.Get("Content-Type")
	if !isSupportedMediaType(fileType) {
		return nil, fmt.Errorf("只支持图片和视频文件")
	}

	// 生成唯一ID
	id := uuid.New().String()

	// 保存文件到存储目录
	fileExt := filepath.Ext(fileHeader.Filename)
	filePath := filepath.Join(storageDir, id+fileExt)

	// 创建目标文件
	out, err := os.Create(filePath)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	// 复制文件内容
	if _, err := io.Copy(out, file); err != nil {
		os.Remove(filePath)
		return nil, err
	}

	// 视频压缩处理 (大于1GB且选择了压缩)
	if (compression == "1080p" || compression == "720p") && fileHeader.Size > 1024*1024*1024 && strings.HasPrefix(fileType, "video/") {
		go func(path string, res string, fileId string) {
			newSize, err := compressVideo(path, res)
			if err == nil {
				db.Exec("UPDATE media_files SET size = ? WHERE id = ?", newSize, fileId)
			} else {
				log.Printf("Video compression failed: %v", err)
			}
		}(filePath, compression, id)
	}

	// 处理缩略图
	var thumbnailPath string
	if isVideo(fileType) {
		thumbName := id + "_thumb.jpg"
		thumbPath := filepath.Join(thumbnailDir, thumbName)
		cmd := exec.Command("ffmpeg", "-i", filePath, "-ss", "00:00:01.000", "-vframes", "1", "-y", thumbPath)
		if err := cmd.Run(); err == nil {
			thumbnailPath = thumbPath
		}
	} else if isImage(fileType) {
		// 为所有图片生成缩略图，优化移动端展示（800px宽度）
		thumbName := id + "_thumb.jpg"
		thumbPath := filepath.Join(thumbnailDir, thumbName)
		cmd := exec.Command("ffmpeg", "-i", filePath, "-vf", "scale='min(800,iw)':-1", "-q:v", "8", "-y", thumbPath)
		if err := cmd.Run(); err == nil {
			thumbnailPath = thumbPath
		}
		
		// 对于大于10MB的图片，压缩原图
		if fileHeader.Size > 10*1024*1024 {
			compressedOrigName := id + "_orig_compressed" + fileExt
			compressedOrigPath := filepath.Join(storageDir, compressedOrigName)
			cmdCompress := exec.Command("ffmpeg", "-i", filePath, "-vf", "scale='min(1920,iw)':-1", "-q:v", "10", "-y", compressedOrigPath)
			if err := cmdCompress.Run(); err == nil {
				// 替换原图
				os.Remove(filePath)
				os.Rename(compressedOrigPath, filePath)
				// 更新文件大小
				if info, err := os.Stat(filePath); err == nil {
					fileHeader.Size = info.Size()
				}
			}
		}
	}

	// 保存记录
	uploadedAt := time.Now()
	_, err = db.Exec(
		"INSERT INTO media_files (id, name, type, size, path, thumbnail_path, uploaded_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		id, fileHeader.Filename, fileType, fileHeader.Size, filePath, thumbnailPath, uploadedAt,
	)
	if err != nil {
		os.Remove(filePath)
		if thumbnailPath != "" {
			os.Remove(thumbnailPath)
		}
		return nil, err
	}

	mediaFile := MediaFile{
		ID:            id,
		Name:          fileHeader.Filename,
		Type:          fileType,
		Size:          fileHeader.Size,
		Path:          filePath,
		ThumbnailPath: thumbnailPath,
		UploadedAt:    uploadedAt,
	}

	return &mediaFile, nil
}

func uploadFile(c *gin.Context) {
	// 解析多部分表单
	err := c.Request.ParseMultipartForm(32 << 20) // 32MB内存限制
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析表单失败"})
		return
	}

	files := c.Request.MultipartForm.File["files"]
	if len(files) == 0 {
		// 兼容旧的单文件上传方式
		files = c.Request.MultipartForm.File["file"]
		if len(files) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "没有上传文件"})
			return
		}
	}

	compression := c.PostForm("compression")
	var uploadedFiles []MediaFile
	var errors []string

	for _, fileHeader := range files {
		mediaFile, err := processSingleFile(c, fileHeader, compression)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", fileHeader.Filename, err))
			continue
		}
		uploadedFiles = append(uploadedFiles, *mediaFile)
	}

	if len(uploadedFiles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "所有文件上传失败", "details": errors})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"uploaded": uploadedFiles,
		"errors": errors,
	})
}

func getAllFiles(c *gin.Context) {
	rows, err := db.Query("SELECT id, name, type, size, path, thumbnail_path, uploaded_at FROM media_files ORDER BY sort_order ASC, uploaded_at DESC")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件列表失败"})
		return
	}
	defer rows.Close()

	var mediaFiles []MediaFile
	for rows.Next() {
		var mf MediaFile
		var thumbnailPath sql.NullString

		if err := rows.Scan(&mf.ID, &mf.Name, &mf.Type, &mf.Size, &mf.Path, &thumbnailPath, &mf.UploadedAt); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "解析文件数据失败"})
			return
		}

		if thumbnailPath.Valid {
			mf.ThumbnailPath = thumbnailPath.String
		}

		mediaFiles = append(mediaFiles, mf)
	}

	if err := rows.Err(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文件数据失败"})
		return
	}

	c.JSON(http.StatusOK, mediaFiles)
}

func getFileByID(c *gin.Context) {
	id := c.Param("id")

	var mf MediaFile
	var thumbnailPath sql.NullString

	err := db.QueryRow("SELECT id, name, type, size, path, thumbnail_path, uploaded_at FROM media_files WHERE id = ?", id).
		Scan(&mf.ID, &mf.Name, &mf.Type, &mf.Size, &mf.Path, &thumbnailPath, &mf.UploadedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件信息失败"})
		return
	}

	if thumbnailPath.Valid {
		mf.ThumbnailPath = thumbnailPath.String
	}

	c.JSON(http.StatusOK, mf)
}

func deleteFile(c *gin.Context) {
	id := c.Param("id")

	// 先获取文件信息
	var filePath string
	var thumbnailPath sql.NullString
	var fileName string

	err := db.QueryRow("SELECT name, path, thumbnail_path FROM media_files WHERE id = ?", id).
		Scan(&fileName, &filePath, &thumbnailPath)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件信息失败"})
		return
	}

	// 删除数据库记录
	_, err = db.Exec("DELETE FROM media_files WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文件记录失败"})
		return
	}

	// 删除文件
	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		log.Printf("Warning: Failed to delete file %s: %v", filePath, err)
	}

	// 删除缩略图
	if thumbnailPath.Valid {
		if err := os.Remove(thumbnailPath.String); err != nil && !os.IsNotExist(err) {
			log.Printf("Warning: Failed to delete thumbnail %s: %v", thumbnailPath.String, err)
		}
	}

	// 删除所有压缩版本的视频文件
	fileExt := filepath.Ext(fileName)
	compressedDir := filepath.Join(storageDir, "compressed")
	resolutions := []string{"1080p", "720p", "480p"}
	for _, res := range resolutions {
		compressedFileName := fmt.Sprintf("%s_%s%s", id, res, fileExt)
		compressedFilePath := filepath.Join(compressedDir, compressedFileName)
		if err := os.Remove(compressedFilePath); err != nil && !os.IsNotExist(err) {
			log.Printf("Warning: Failed to delete compressed file %s: %v", compressedFilePath, err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "文件已删除"})
}

func serveFile(c *gin.Context) {
	id := c.Param("id")
	resolution := c.Query("res")

	var fileName, filePath string
	var fileType string

	err := db.QueryRow("SELECT name, path, type FROM media_files WHERE id = ?", id).
		Scan(&fileName, &filePath, &fileType)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件信息失败"})
		return
	}

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
		return
	}

	// 如果是视频且请求了特定分辨率
	if strings.HasPrefix(fileType, "video/") && resolution != "" && resolution != "original" {
		// 创建压缩目录
		compressedDir := filepath.Join(storageDir, "compressed")
		os.MkdirAll(compressedDir, 0755)

		// 生成压缩文件路径
		fileExt := filepath.Ext(fileName)
		compressedFileName := fmt.Sprintf("%s_%s%s", id, resolution, fileExt)
		compressedFilePath := filepath.Join(compressedDir, compressedFileName)

		// 检查压缩文件是否已存在
		if _, err := os.Stat(compressedFilePath); os.IsNotExist(err) {
			// 压缩视频
			scale := "scale=-2:1080"
			if resolution == "720p" {
				scale = "scale=-2:720"
			} else if resolution == "480p" {
				scale = "scale=-2:480"
			}

			cmd := exec.Command("ffmpeg", "-i", filePath, "-vf", scale, "-c:v", "libx264", "-crf", "23", "-c:a", "copy", "-y", compressedFilePath)
			if err := cmd.Run(); err != nil {
				log.Printf("Video compression failed: %v", err)
			}
		}

		// 如果压缩文件存在，使用它
		if _, err := os.Stat(compressedFilePath); err == nil {
			c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%s", strings.TrimSuffix(fileName, fileExt)+"_"+resolution+fileExt))
			c.File(compressedFilePath)
			return
		}
	}

	// 设置下载头
	if strings.HasPrefix(fileType, "video/") {
		c.Header("Content-Disposition", fmt.Sprintf("inline; filename=%s", fileName))
	} else {
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", fileName))
	}
	c.File(filePath)
}

func reorderFiles(c *gin.Context) {
	var req ReorderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	tx, err := db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Transaction failed"})
		return
	}

	stmt, err := tx.Prepare("UPDATE media_files SET sort_order = ? WHERE id = ?")
	if err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Prepare statement failed"})
		return
	}
	defer stmt.Close()

	for i, id := range req.IDs {
		if _, err := stmt.Exec(i, id); err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Update failed"})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Commit failed"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order updated"})
}
