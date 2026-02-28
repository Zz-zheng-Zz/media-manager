# 媒体管理器应用 - Go + MySQL + Docker 版本

一个完整的媒体文件管理系统，支持图片和视频的上传、浏览、下载和删除功能。本版本使用Go语言开发后端，MySQL作为数据库，并支持Docker部署。

## 主要功能

- 📤 文件上传：支持上传图片和视频文件，大小限制为1GB
- 📁 文件浏览：以网格或列表视图浏览您的媒体文件
- 📥 文件下载：下载存储在服务器上的文件
- 🗑️ 文件删除：删除不需要的媒体文件
- 🎨 主题切换：支持浅色和深色主题
- 📊 数据统计：查看总文件数、照片数和视频数

## 技术栈

- **后端**：Go (Gin Web框架)
- **数据库**：MySQL 8.0 (支持SQLite作为后备方案)
- **前端**：HTML, CSS, JavaScript (内嵌在Go应用中)
- **容器化**：Docker, Docker Compose
- **代理服务器**：Nginx

## 部署说明

请参阅 [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md) 文件，了解如何使用Docker将应用部署到ECS服务器。

## 本地开发

### 前置条件

- Go 1.21+
- MySQL 8.0或SQLite
- Docker和Docker Compose (可选)

### 运行应用（使用Docker）

```bash
# 克隆仓库后进入目录
cd media-manager

# 使用Docker Compose启动应用
docker-compose up -d --build
```

### 运行应用（不使用Docker）

1. 确保MySQL数据库已运行并创建了`media_manager`数据库
2. 设置环境变量：
   ```bash
   export DB_TYPE=mysql
   export DB_HOST=localhost
   export DB_PORT=3306
   export DB_USER=media_user
   export DB_PASSWORD=your_password
   export DB_NAME=media_manager
   ```
3. 运行应用：
   ```bash
   go run App.go
   ```

## 许可证

MIT

- 📤 **文件上传**：支持上传图片和视频文件，大小限制为1GB
- 📁 **文件浏览**：以网格或列表视图浏览您的媒体文件
- 📥 **文件下载**：下载存储在服务器上的文件
- 🗑️ **文件删除**：删除不需要的媒体文件
- 🎨 **主题切换**：支持浅色和深色主题
- 📊 **数据统计**：查看总文件数、照片数和视频数

## 技术栈

- **Go语言**：1.21+
- **Web框架**：Gin
- **数据库**：SQLite
- **前端技术**：Go模板引擎、Tailwind CSS、Font Awesome
- **存储**：本地文件系统（可部署到ECS服务器）

## 部署指南

请查看 [DEPLOYMENT_GUIDE.md](DEPLOYMENT_GUIDE.md) 文件获取详细的部署步骤。

## 使用说明

1. 部署应用到ECS服务器
2. 通过浏览器访问应用（默认端口8080）
3. 使用今天的认证码进行上传验证（格式：MMDDzzt，如2月27日为0227zzt）
4. 上传、浏览、下载和管理您的媒体文件

## 安全性说明

- 默认采用简单的日期认证码机制，在生产环境中建议增强认证安全性
- 所有文件存储在ECS服务器的本地文件系统中
- 建议配置HTTPS加密访问（部署指南中有详细说明）

## 注意事项

- 视频文件大小限制为1GB
- 支持的媒体类型：常见图片格式（JPG、PNG、GIF等）和视频格式（MP4等）
- 应用会在首次运行时自动创建必要的目录和数据库

## 扩展功能建议

- 用户认证和权限管理系统
- 文件分类和标签功能
- 视频缩略图生成
- 集成对象存储服务
- 媒体文件在线预览
- 批量操作功能