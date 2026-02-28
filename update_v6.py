import re

with open('App.go', 'r', encoding='utf-8') as f:
    content = f.read()

# New uploadFile function (multi-file, 10GB limit, image compression)
new_upload_func = """func uploadFile(c *gin.Context) {
	// Parse multipart form
	if err := c.Request.ParseMultipartForm(100 << 20); err != nil { // 100MB in memory
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析表单失败"})
		return
	}

	form := c.Request.MultipartForm
	files := form.File["files"]
	compression := c.PostForm("compression")

	var uploadedFiles []MediaFile

	for _, header := range files {
		// Check file size (limit 10GB)
		const maxSize = 10 * 1024 * 1024 * 1024 // 10GB
		if header.Size > maxSize {
			continue
		}

		// Check file type
		fileType := header.Header.Get("Content-Type")
		if !isSupportedMediaType(fileType) {
			continue
		}

		// Open file
		file, err := header.Open()
		if err != nil {
			continue
		}
		defer file.Close()

		// Generate unique ID
		id := uuid.New().String()
		fileExt := filepath.Ext(header.Filename)
		filePath := filepath.Join(storageDir, id+fileExt)

		// Create target file
		out, err := os.Create(filePath)
		if err != nil {
			continue
		}
		defer out.Close()

		// Copy file content
		if _, err := io.Copy(out, file); err != nil {
			os.Remove(filePath)
			continue
		}

		var thumbnailPath string
		finalSize := header.Size

		// Image compression logic (>10MB)
		if isImage(fileType) && header.Size > 10*1024*1024 {
			compressedName := id + "_compressed" + fileExt
			compressedPath := filepath.Join(thumbnailDir, compressedName)
			cmd := exec.Command("ffmpeg", "-i", filePath, "-vf", "scale='min(1920,iw)':-1", "-q:v", "10", "-y", compressedPath)
			if err := cmd.Run(); err == nil {
				os.Remove(filePath)
				os.Rename(compressedPath, filePath)
				if info, err := os.Stat(filePath); err == nil {
					finalSize = info.Size()
				}
			}
		} else if isImage(fileType) {
			if header.Size > 1*1024*1024 {
				thumbName := id + "_thumb.jpg"
				thumbPath := filepath.Join(thumbnailDir, thumbName)
				cmd := exec.Command("ffmpeg", "-i", filePath, "-vf", "scale='min(400,iw)':-1", "-q:v", "15", "-y", thumbPath)
				if err := cmd.Run(); err == nil {
					thumbnailPath = thumbPath
				}
			}
		}

		if (compression == "1080p" || compression == "720p") && header.Size > 1024*1024*1024 && isVideo(fileType) {
			go func(path string, res string, fileId string) {
				newSize, err := compressVideo(path, res)
				if err == nil {
					db.Exec("UPDATE media_files SET size = ? WHERE id = ?", newSize, fileId)
				} else {
					log.Printf("Video compression failed: %v", err)
				}
			}(filePath, compression, id)
		}

		if isVideo(fileType) {
			thumbName := id + "_thumb.jpg"
			thumbPath := filepath.Join(thumbnailDir, thumbName)
			cmd := exec.Command("ffmpeg", "-i", filePath, "-ss", "00:00:01.000", "-vframes", "1", "-y", thumbPath)
			if err := cmd.Run(); err == nil {
				thumbnailPath = thumbPath
			}
		}

		uploadedAt := time.Now()
		_, err = db.Exec(
			"INSERT INTO media_files (id, name, type, size, path, thumbnail_path, uploaded_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
			id, header.Filename, fileType, finalSize, filePath, thumbnailPath, uploadedAt,
		)
		if err != nil {
			os.Remove(filePath)
			if thumbnailPath != "" {
				os.Remove(thumbnailPath)
			}
			continue
		}

		uploadedFiles = append(uploadedFiles, MediaFile{
			ID:            id,
			Name:          header.Filename,
			Type:          fileType,
			Size:          finalSize,
			Path:          filePath,
			ThumbnailPath: thumbnailPath,
			UploadedAt:    uploadedAt,
		})
	}

	if len(uploadedFiles) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "没有成功上传的文件"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"files": uploadedFiles})
}
"""

start_marker = "func uploadFile(c *gin.Context) {"
end_marker = "func getAllFiles(c *gin.Context) {"

start_idx = content.find(start_marker)
end_idx = content.find(end_marker)
comment_idx = content.find("// 获取所有文件")
if comment_idx != -1 and comment_idx < end_idx:
    end_idx = comment_idx

if start_idx != -1 and end_idx != -1:
    new_content = content[:start_idx] + new_upload_func + "\n\n" + content[end_idx:]
    with open('App.go', 'w', encoding='utf-8') as f:
        f.write(new_content)
    print("App.go updated successfully.")
else:
    print("Could not find boundaries.")
