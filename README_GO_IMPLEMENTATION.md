# Go后端实现方案

## 概述

本方案提供了使用Go语言重构媒体管理器应用后端的完整指南。当前应用是纯前端实现，所有媒体文件数据存储在浏览器的localStorage中。通过Go后端实现，您可以获得更可靠的数据存储、多设备访问支持以及更好的性能和安全性。

## 项目结构

```
media-manager/
├── frontend/           # 现有的React前端代码
├── backend/
│   ├── cmd/
│   │   └── server/     # 应用入口点
│   ├── internal/
│   │   ├── config/     # 配置管理
│   │   ├── handler/    # HTTP处理器
│   │   ├── model/      # 数据模型
│   │   ├── repository/ # 数据访问层
│   │   └── service/    # 业务逻辑层
│   ├── pkg/            # 可重用的公共包
│   ├── storage/        # 媒体文件存储目录
│   └── go.mod          # Go模块定义
└── README.md           # 项目文档
```

## 核心技术栈

- **Go语言**: 1.21+
- **Web框架**: Gin (用于处理HTTP请求)
- **数据库**: SQLite (轻量级，适合小型应用) 或 PostgreSQL (更强大的生产环境选择)
- **文件存储**: 本地文件系统或对象存储服务 (如AWS S3)
- **认证**: JWT (JSON Web Tokens)

## Go后端实现步骤

### 1. 初始化项目

```bash
# 创建后端目录
mkdir -p media-manager/backend
cd media-manager/backend

# 初始化Go模块
go mod init github.com/yourusername/media-manager
```

### 2. 安装必要的依赖

```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/sqlite
go get github.com/golang-jwt/jwt/v5
go get github.com/google/uuid
```

### 3. 数据模型设计

创建 `internal/model/media.go` 文件:

```go
package model

import (
    "time"
)

// MediaFile 表示媒体文件的元数据
type MediaFile struct {
    ID          string    `json:"id" gorm:"primaryKey"`
    Name        string    `json:"name"`
    Type        string    `json:"type"`
    Size        int64     `json:"size"`
    Path        string    `json:"path"`        // 文件在服务器上的存储路径
    ThumbnailPath string  `json:"thumbnail_path,omitempty"` // 缩略图路径
    UploadedAt  time.Time `json:"uploaded_at"`
}
```

### 4. 数据库连接

创建 `internal/config/database.go` 文件:

```go
package config

import (
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
    "log"
)

func InitDB() (*gorm.DB, error) {
    // 使用SQLite数据库
    db, err := gorm.Open(sqlite.Open("media.db"), &gorm.Config{})
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
        return nil, err
    }
    
    return db, nil
}
```

### 5. 存储库实现

创建 `internal/repository/media_repository.go` 文件:

```go
package repository

import (
    "gorm.io/gorm"
    "yourusername/media-manager/internal/model"
)

type MediaRepository struct {
    db *gorm.DB
}

func NewMediaRepository(db *gorm.DB) *MediaRepository {
    return &MediaRepository{db: db}
}

// Create 添加新的媒体文件记录
func (r *MediaRepository) Create(media *model.MediaFile) error {
    return r.db.Create(media).Error
}

// GetAll 获取所有媒体文件
func (r *MediaRepository) GetAll() ([]model.MediaFile, error) {
    var mediaFiles []model.MediaFile
    err := r.db.Find(&mediaFiles).Error
    return mediaFiles, err
}

// GetByID 根据ID获取媒体文件
func (r *MediaRepository) GetByID(id string) (*model.MediaFile, error) {
    var media model.MediaFile
    err := r.db.First(&media, "id = ?", id).Error
    return &media, err
}

// Delete 删除媒体文件记录
func (r *MediaRepository) Delete(id string) error {
    return r.db.Delete(&model.MediaFile{}, "id = ?", id).Error
}

// GetByType 根据类型获取媒体文件
func (r *MediaRepository) GetByType(mediaType string) ([]model.MediaFile, error) {
    var mediaFiles []model.MediaFile
    err := r.db.Where("type LIKE ?", mediaType+"%").Find(&mediaFiles).Error
    return mediaFiles, err
}
```

### 6. 服务层实现

创建 `internal/service/media_service.go` 文件:

```go
package service

import (
    "errors"
    "github.com/google/uuid"
    "os"
    "path/filepath"
    "time"
    "yourusername/media-manager/internal/model"
    "yourusername/media-manager/internal/repository"
)

type MediaService struct {
    repo          *repository.MediaRepository
    storageDir    string
    thumbnailDir  string
}

func NewMediaService(repo *repository.MediaRepository, storageDir string) *MediaService {
    thumbnailDir := filepath.Join(storageDir, "thumbnails")
    os.MkdirAll(thumbnailDir, 0755)
    
    return &MediaService{
        repo:         repo,
        storageDir:   storageDir,
        thumbnailDir: thumbnailDir,
    }
}

// UploadMedia 处理文件上传并保存媒体文件信息
func (s *MediaService) UploadMedia(fileName, fileType string, fileSize int64, fileData []byte) (*model.MediaFile, error) {
    // 生成唯一ID
    id := uuid.New().String()
    
    // 保存文件到存储目录
    filePath := filepath.Join(s.storageDir, id+filepath.Ext(fileName))
    err := os.WriteFile(filePath, fileData, 0644)
    if err != nil {
        return nil, err
    }
    
    // 处理视频文件的缩略图
    var thumbnailPath string
    if isVideo(fileType) {
        // 这里应该实现视频缩略图生成逻辑
        // 简化版示例：thumbnailPath = s.generateVideoThumbnail(filePath, id)
    }
    
    // 创建媒体文件记录
    media := &model.MediaFile{
        ID:           id,
        Name:         fileName,
        Type:         fileType,
        Size:         fileSize,
        Path:         filePath,
        ThumbnailPath: thumbnailPath,
        UploadedAt:   time.Now(),
    }
    
    // 保存记录到数据库
    err = s.repo.Create(media)
    if err != nil {
        // 如果数据库操作失败，删除已保存的文件
        os.Remove(filePath)
        if thumbnailPath != "" {
            os.Remove(thumbnailPath)
        }
        return nil, err
    }
    
    return media, nil
}

// GetAllMedia 获取所有媒体文件
func (s *MediaService) GetAllMedia() ([]model.MediaFile, error) {
    return s.repo.GetAll()
}

// GetMediaByID 根据ID获取媒体文件
func (s *MediaService) GetMediaByID(id string) (*model.MediaFile, error) {
    return s.repo.GetByID(id)
}

// DeleteMedia 删除媒体文件及其记录
func (s *MediaService) DeleteMedia(id string) error {
    media, err := s.repo.GetByID(id)
    if err != nil {
        return err
    }
    
    // 删除文件
    err = os.Remove(media.Path)
    if err != nil && !os.IsNotExist(err) {
        return err
    }
    
    // 删除缩略图
    if media.ThumbnailPath != "" {
        os.Remove(media.ThumbnailPath)
    }
    
    // 删除数据库记录
    return s.repo.Delete(id)
}

// GetMediaByType 根据类型获取媒体文件
func (s *MediaService) GetMediaByType(mediaType string) ([]model.MediaFile, error) {
    return s.repo.GetByType(mediaType)
}

// 辅助函数：检查是否为视频文件
func isVideo(fileType string) bool {
    return fileType == "video/mp4" || fileType == "video/avi" || fileType == "video/mov"
}
```

### 7. HTTP处理器实现

创建 `internal/handler/media_handler.go` 文件:

```go
package handler

import (
    "github.com/gin-gonic/gin"
    "net/http"
    "path/filepath"
    "yourusername/media-manager/internal/service"
)

type MediaHandler struct {
    service *service.MediaService
}

func NewMediaHandler(service *service.MediaService) *MediaHandler {
    return &MediaHandler{service: service}
}

// RegisterRoutes 注册媒体相关的路由
func (h *MediaHandler) RegisterRoutes(router *gin.Engine) {
    media := router.Group("/api/media")
    {
        media.POST("/upload", h.Upload)
        media.GET("/", h.GetAll)
        media.GET("/:id", h.GetByID)
        media.DELETE("/:id", h.Delete)
        media.GET("/type/:type", h.GetByType)
        media.GET("/file/:id", h.ServeFile)
    }
}

// Upload 处理文件上传
func (h *MediaHandler) Upload(c *gin.Context) {
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "文件上传失败"})
        return
    }
    
    // 读取文件内容
    fileData, err := file.Open()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "无法读取文件"})
        return
    }
    defer fileData.Close()
    
    // 检查文件大小（限制10GB）
    const maxSize = 10 * 1024 * 1024 * 1024 // 10GB
    if file.Size > maxSize {
        c.JSON(http.StatusBadRequest, gin.H{"error": "文件大小不能超过10GB"})
        return
    }
    
    // 检查文件类型
    fileType := file.Header.Get("Content-Type")
    if !isSupportedMediaType(fileType) {
        c.JSON(http.StatusBadRequest, gin.H{"error": "只支持图片和视频文件"})
        return
    }
    
    // 读取文件数据
    buffer := make([]byte, file.Size)
    if _, err := fileData.Read(buffer); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文件内容失败"})
        return
    }
    
    // 调用服务层处理上传
    media, err := h.service.UploadMedia(file.Filename, fileType, file.Size, buffer)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "上传失败: " + err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, media)
}

// GetAll 获取所有媒体文件
func (h *MediaHandler) GetAll(c *gin.Context) {
    mediaFiles, err := h.service.GetAllMedia()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件列表失败"})
        return
    }
    
    c.JSON(http.StatusOK, mediaFiles)
}

// GetByID 根据ID获取媒体文件
func (h *MediaHandler) GetByID(c *gin.Context) {
    id := c.Param("id")
    media, err := h.service.GetMediaByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
        return
    }
    
    c.JSON(http.StatusOK, media)
}

// Delete 删除媒体文件
func (h *MediaHandler) Delete(c *gin.Context) {
    id := c.Param("id")
    err := h.service.DeleteMedia(id)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "删除文件失败"})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{"message": "文件已删除"})
}

// GetByType 根据类型获取媒体文件
func (h *MediaHandler) GetByType(c *gin.Context) {
    mediaType := c.Param("type")
    mediaFiles, err := h.service.GetMediaByType(mediaType)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "获取文件列表失败"})
        return
    }
    
    c.JSON(http.StatusOK, mediaFiles)
}

// ServeFile 提供文件下载
func (h *MediaHandler) ServeFile(c *gin.Context) {
    id := c.Param("id")
    media, err := h.service.GetMediaByID(id)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "文件不存在"})
        return
    }
    
    // 设置下载头
    c.Header("Content-Disposition", "attachment; filename="+media.Name)
    c.File(media.Path)
}

// 辅助函数：检查是否支持的媒体类型
func isSupportedMediaType(fileType string) bool {
    return fileType == "image/jpeg" || 
           fileType == "image/png" || 
           fileType == "image/gif" || 
           fileType == "video/mp4" || 
           fileType == "video/avi" || 
           fileType == "video/mov"
}
```

### 8. 应用入口点

创建 `cmd/server/main.go` 文件:

```go
package main

import (
    "github.com/gin-gonic/gin"
    "log"
    "os"
    "path/filepath"
    "yourusername/media-manager/internal/config"
    "yourusername/media-manager/internal/handler"
    "yourusername/media-manager/internal/repository"
    "yourusername/media-manager/internal/service"
    "yourusername/media-manager/internal/model" // 添加这个导入
)

func main() {
    // 初始化数据库
    db, err := config.InitDB()
    if err != nil {
        log.Fatalf("Failed to initialize database: %v", err)
    }
    
    // 自动迁移数据库结构
    if err := db.AutoMigrate(&model.MediaFile{}); err != nil {
        log.Fatalf("Failed to migrate database: %v", err)
    }
    
    // 创建存储目录
    storageDir := filepath.Join(".", "storage")
    os.MkdirAll(storageDir, 0755)
    
    // 初始化存储库、服务和处理器
    mediaRepo := repository.NewMediaRepository(db)
    mediaService := service.NewMediaService(mediaRepo, storageDir)
    mediaHandler := handler.NewMediaHandler(mediaService)
    
    // 设置Gin路由器
    router := gin.Default()
    
    // 允许跨域
    router.Use(cors.New(cors.Config{
        AllowOrigins: []string{"*"},
        AllowMethods: []string{"GET", "POST", "PUT", "DELETE"},
        AllowHeaders: []string{"Origin", "Content-Type"},
    }))
    
    // 注册路由
    mediaHandler.RegisterRoutes(router)
    
    // 启动服务器
    log.Println("Starting server on :8080...")
    if err := router.Run(":8080"); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}
```

## 前端集成

要将现有的React前端与Go后端集成，需要修改前端代码中的数据操作部分，将localStorage操作替换为对Go后端API的调用。

### 修改 src/hooks/useMediaManager.ts 文件

```typescript
import { useState, useEffect } from 'react';
import { MediaFile } from '../types/media';
import { toast } from 'sonner';

const API_BASE_URL = 'http://localhost:8080/api/media';

export function useMediaManager() {
  const [mediaFiles, setMediaFiles] = useState<MediaFile[]>([]);
  const [isLoading, setIsLoading] = useState(true);

  // 从API加载媒体文件
  useEffect(() => {
    loadMediaFiles();
  }, []);

  const loadMediaFiles = async () => {
    try {
      setIsLoading(true);
      const response = await fetch(`${API_BASE_URL}/`);
      if (!response.ok) {
        throw new Error('Failed to load media files');
      }
      const files = await response.json() as MediaFile[];
      setMediaFiles(files);
    } catch (error) {
      toast.error('加载媒体文件失败');
      console.error('Failed to load media files:', error);
    } finally {
      setIsLoading(false);
    }
  };

  // 处理文件上传
  const handleUpload = async (file: File) => {
    // 检查文件大小（限制10GB）
    const MAX_FILE_SIZE = 10 * 1024 * 1024 * 1024; // 10GB
    if (file.size > MAX_FILE_SIZE) {
      toast.error('文件大小不能超过10GB');
      return false;
    }

    // 检查文件类型
    const isImage = file.type.startsWith('image/');
    const isVideo = file.type.startsWith('video/');
    
    if (!isImage && !isVideo) {
      toast.error('只支持图片和视频文件');
      return false;
    }

    try {
      setIsLoading(true);
      
      const formData = new FormData();
      formData.append('file', file);
      
      const response = await fetch(`${API_BASE_URL}/upload`, {
        method: 'POST',
        body: formData
      });
      
      if (!response.ok) {
        throw new Error('Failed to upload file');
      }
      
      await loadMediaFiles(); // 重新加载文件列表
      toast.success(`成功上传 ${file.name}`);
      return true;
    } catch (error) {
      toast.error('上传文件失败');
      console.error('Failed to upload file:', error);
      return false;
    } finally {
      setIsLoading(false);
    }
  };

  // 下载媒体文件
  const downloadMedia = async (media: MediaFile) => {
    try {
      // 直接通过API下载文件
      window.open(`${API_BASE_URL}/file/${media.id}`, '_blank');
      toast.success(`正在下载 ${media.name}`);
    } catch (error) {
      toast.error('下载文件失败');
      console.error('Failed to download media:', error);
    }
  };

  // 删除媒体文件
  const deleteMedia = async (id: string) => {
    try {
      const response = await fetch(`${API_BASE_URL}/${id}`, {
        method: 'DELETE'
      });
      
      if (!response.ok) {
        throw new Error('Failed to delete file');
      }
      
      await loadMediaFiles(); // 重新加载文件列表
      toast.success('文件已删除');
    } catch (error) {
      toast.error('删除文件失败');
      console.error('Failed to delete media:', error);
    }
  };

  // 分离视频和照片文件
  const imageFiles = mediaFiles.filter(file => file.type.startsWith('image/'));
  const videoFiles = mediaFiles.filter(file => file.type.startsWith('video/'));

  // 格式化文件大小
  const formatFileSize = (bytes: number): string => {
    if (bytes === 0) return '0 Bytes';
    const k = 1024;
    const sizes = ['Bytes', 'KB', 'MB', 'GB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  // 格式化日期
  const formatDate = (dateString: string): string => {
    const date = new Date(dateString);
    return new Intl.DateTimeFormat('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit',
      hour: '2-digit',
      minute: '2-digit'
    }).format(date);
  };

  return {
    allMedia: mediaFiles,
    imageFiles,
    videoFiles,
    isLoading,
    handleUpload,
    downloadMedia,
    deleteMedia,
    formatFileSize,
    formatDate
  };
}
```

## 部署说明

1. **构建前端应用**:
   ```bash
   cd frontend
   npm install
   npm run build
   ```

2. **构建Go后端**:
   ```bash
   cd ../backend
   go build -o media-server cmd/server/main.go
   ```

3. **运行应用**:
   ```bash
   ./media-server
   ```

4. **部署到生产环境**:
   - 将前端构建产物部署到Web服务器（如Nginx）
   - 将Go后端服务部署到服务器并配置为系统服务
   - 配置域名和HTTPS
   - 考虑使用对象存储服务（如AWS S3、阿里云OSS）替代本地文件存储

## 安全性考虑

1. 添加JWT认证中间件保护API接口
2. 实现文件类型验证和内容扫描以防止恶意文件上传
3. 设置适当的文件权限和访问控制
4. 考虑使用HTTPS加密传输
5. 实现请求速率限制防止DoS攻击

## 扩展功能建议

1. 用户认证和权限管理
2. 媒体文件分类和标签系统
3. 媒体文件批量操作功能
4. 媒体文件在线预览功能
5. 媒体文件压缩和优化
6. 后台任务队列处理大文件上传和处理
7. 数据库备份和恢复机制

## 全Go实现方案说明

针对"是否可以全部用Go实现"的问题，这里提供一些额外的说明：

### 可能性

从技术上讲，**确实可以用Go语言实现整个应用程序**，包括前端界面。实现方式主要有以下几种：

1. **Go模板引擎**: 使用Go的`html/template`包直接生成HTML页面
2. **WebAssembly**: 将Go代码编译成WebAssembly在浏览器中运行
3. **Go前端框架**: 使用如GopherJS、Vecty等Go语言前端框架
4. **服务端渲染**: 完全在服务器端生成HTML页面并返回给浏览器

### 推荐方案

尽管技术上可行，但在实际项目中，我们通常推荐**前后端分离**的架构，主要原因如下：

1. **生态系统成熟度**: JavaScript生态系统提供了丰富的前端开发工具和库，如React、Vue等，这些在构建复杂交互界面时更加高效
2. **开发效率**: 专门的前端框架提供了更丰富的UI组件和交互体验
3. **团队分工**: 前后端分离便于团队协作和职责划分
4. **性能优化**: 客户端渲染可以减少服务器负载，提高用户体验

### 折中方案

如果您确实希望统一技术栈，可以考虑以下折中方案：

1. **保留React前端，使用Go实现后端**（推荐）: 这是最平衡的方案，既保持了良好的用户体验，又获得了Go后端的优势
2. **使用Go生成API，配合简单的前端模板**: 对于简单的应用，可以用Go直接生成HTML页面

这个Go后端实现方案提供了一个完整的框架，可以替代当前的localStorage存储方式，为您的媒体管理器应用提供更强大、更可靠的后端支持。如果您坚持全Go实现，可以参考上述全Go实现方案的说明进行进一步开发。