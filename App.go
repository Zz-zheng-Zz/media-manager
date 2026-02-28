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
	"syscall"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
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

var db *sql.DB
var storageDir string
var thumbnailDir string

func main() {
	// 初始化数据库
	initDB()

	// 创建存储目录
	storageDir = "./storage"
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		log.Fatalf("Failed to create storage directory: %v", err)
	}

	// 创建缩略图目录
	thumbnailDir = filepath.Join(storageDir, "thumbnails")
	if err := os.MkdirAll(thumbnailDir, 0755); err != nil {
		log.Fatalf("Failed to create thumbnail directory: %v", err)
	}

	// 创建模板目录
	templateDir := "./templates"
	if err := os.MkdirAll(templateDir, 0755); err != nil {
		log.Fatalf("Failed to create template directory: %v", err)
	}

	// 创建静态资源目录
	staticDir := "./static"
	if err := os.MkdirAll(staticDir, 0755); err != nil {
		log.Fatalf("Failed to create static directory: %v", err)
	}

	// 创建并写入模板文件
	createTemplateFiles(templateDir)

	// 读取认证后缀配置
	uploadSuffix := os.Getenv("UPLOAD_SUFFIX")
	if uploadSuffix == "" {
		uploadSuffix = "upload" // Default for backward compatibility if env not set
	}
	downloadSuffix := os.Getenv("DOWNLOAD_SUFFIX")
	if downloadSuffix == "" {
		downloadSuffix = "download"
	}
	deleteSuffix := os.Getenv("DELETE_SUFFIX")
	if deleteSuffix == "" {
		deleteSuffix = "delete"
	}

	// 创建并写入静态资源文件
	createStaticFiles(staticDir, uploadSuffix, downloadSuffix, deleteSuffix)

	// 设置Gin路由器
	router := gin.Default()

	// 加载HTML模板
	router.LoadHTMLGlob("./templates/*")

	// 静态文件路由
	router.Static("/static", "./static")

	// 媒体文件和缩略图的静态访问
	router.Static("/storage", "./storage")

	// 允许跨域
	router.Use(corsMiddleware())

	// 主页面路由
	router.GET("/", renderMainPage)

	// 注册API路由
	api := router.Group("/api/media")
	{
		api.POST("/upload", uploadFile)
		api.POST("/reorder", reorderFiles)
		api.GET("/", getAllFiles)
		api.GET("/:id", getFileByID)
		api.DELETE("/:id", deleteFile)
		api.GET("/file/:id", serveFile)
	}

	// 启动服务器
	fmt.Println("Starting server on :8080...")
	if err := router.Run(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

// 创建模板文件
func createTemplateFiles(templateDir string) {
	// 主页面模板
	mainTemplate := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>媒体管理器 - Go实现</title>
    <link href="https://cdn.jsdelivr.net/npm/tailwindcss@2.2.19/dist/tailwind.min.css" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.7.2/css/all.min.css" rel="stylesheet">
    <link href="/static/css/style.css" rel="stylesheet">
    <script src="https://cdn.bootcdn.net/ajax/libs/Sortable/1.15.2/Sortable.min.js"></script>
    <link href="https://cdnjs.cloudflare.com/ajax/libs/viewerjs/1.11.6/viewer.min.css" rel="stylesheet">
    <script src="https://cdnjs.cloudflare.com/ajax/libs/viewerjs/1.11.6/viewer.min.js"></script>
</head>
<body class="bg-gray-50 text-gray-800 min-h-screen flex flex-col">
    <!-- 顶部导航栏 -->
    <header class="sticky top-0 z-10 backdrop-blur-sm bg-white/80 border-b border-gray-200 shadow-sm">
        <div class="container mx-auto px-4 py-4 flex items-center justify-between">
            <div class="flex items-center gap-2">
                <i class="fa-solid fa-photo-film text-2xl text-blue-600"></i>
                <h1 class="text-xl font-bold">媒体管理器</h1>
            </div>
            <div class="flex items-center gap-4">
                
            <div class="flex items-center gap-4">
                <div class="hidden md:flex items-center gap-2 text-sm font-medium text-gray-600 bg-gray-100 px-3 py-1 rounded-full">
                    <i class="fa-solid fa-hard-drive"></i>
                    <span>剩余空间: {{.FreeSpace}}</span>
                </div>
                <!-- 视图缩放滑块 -->
                <div class="flex items-center gap-2 mr-4 bg-white p-2 rounded-lg border border-gray-200 shadow-sm">
                    <i class="fa-solid fa-magnifying-glass-minus text-gray-400 text-xs"></i>
                    <input type="range" id="zoomSlider" min="1" max="6" value="4" class="w-24 h-2 bg-gray-200 rounded-lg appearance-none cursor-pointer">
                    <i class="fa-solid fa-magnifying-glass-plus text-gray-400 text-xs"></i>
                </div>

                <button id="themeToggle" class="p-2 rounded-full bg-gray-100 text-gray-700 hover:bg-gray-200 transition-colors" aria-label="切换主题">
                    <i class="fa-solid fa-moon"></i>
                </button>
            </div>
        </div>
    </header>
    
    <!-- 主内容区域 -->
    <main class="flex-1 container mx-auto px-4 py-8">
        <div class="max-w-7xl mx-auto space-y-12 animate-fade-in">
            <!-- 页面标题和上传区域 -->
            <section class="space-y-8">
                <div class="text-center">
                    <h2 class="text-3xl font-bold mb-2">照片和视频管理</h2>
                    <p class="text-gray-600 max-w-2xl mx-auto">
            上传、查看、下载和管理您的照片和视频文件。所有文件将安全存储在您的火山引擎ECS服务器上。
                    </p>
                </div>
                
                <!-- 上传区域 -->
                <div class="relative">
                    <div id="uploadArea" class="relative group cursor-pointer rounded-xl border-2 border-dashed transition-all duration-300 overflow-hidden flex flex-col items-center justify-center p-8 text-center border-gray-300 hover:border-blue-500 hover:bg-blue-50">
                        <input type="file" id="fileInput" accept="image/*,video/*" multiple class="hidden">
                        <div class="mb-4 animate-bounce">
                            <i class="fa-solid fa-cloud-arrow-up text-4xl text-gray-500 group-hover:text-blue-600 transition-colors"></i>
                        </div>
                        <h3 class="mb-2 text-lg font-semibold">上传照片或视频</h3>
                        <p class="mb-4 text-sm text-gray-500">
                            拖放文件到此处，或点击选择文件<br>
                            支持 JPG, PNG, GIF, MP4 等格式，视频文件不超过1GB<br>
            文件将安全存储在您的火山引擎ECS服务器上
                        </p>
                        <button id="selectFileBtn" class="rounded-lg bg-blue-600 px-6 py-2 text-white shadow-md hover:bg-blue-700 transition-colors">
                            点击上传文件
                        </button>
                        
                        
                        <div class="mt-4 flex items-center justify-center gap-2 text-sm text-gray-600">
                            <label for="compressionSelect">大于1GB视频:</label>
                            <select id="compressionSelect" class="bg-white border border-gray-300 rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-blue-500">
                                <option value="original">保持原画</option>
                                <option value="1080p">压缩至 1080p</option>
                                <option value="720p">压缩至 720p</option>
                            </select>
                        </div>

                        <div id="uploadStatus" class="hidden mt-4 flex items-center gap-2 text-sm text-gray-600"></div>
                        <!-- 进度条组件 -->
                        <div id="uploadProgressContainer" class="hidden w-full max-w-md mt-6 animate-fade-in">
                            <div class="flex justify-between text-xs text-gray-500 mb-1">
                                <span id="uploadProgressText">准备上传...</span>
                                <span id="uploadSpeed">0 MB/s</span>
                            </div>
                            <div class="w-full bg-gray-100 rounded-full h-3 overflow-hidden shadow-inner border border-gray-200">
                                <div id="uploadProgressBar" class="bg-gradient-to-r from-blue-500 to-blue-600 h-full rounded-full transition-all duration-300 ease-out" style="width: 0%"></div>
                            </div>
                        </div>

                        <div class="absolute -bottom-20 -right-20 h-40 w-40 rounded-full bg-blue-50 animate-pulse"></div>
                    </div>
                </div>
            </section>
            
            <!-- 媒体统计卡片 -->
            <section class="grid grid-cols-1 md:grid-cols-3 gap-4">
                <div class="bg-white rounded-xl p-6 shadow-md border border-gray-200 hover:shadow-lg transition-shadow transform hover:-translate-y-1">
                    <div class="flex items-center gap-3">
                        <div class="h-10 w-10 rounded-full bg-blue-100 flex items-center justify-center text-blue-600">
                            <i class="fa-solid fa-file"></i>
                        </div>
                        <div>
                            <p class="text-sm text-gray-500">总文件数</p>
                            <p class="text-2xl font-bold">{{.TotalCount}}</p>
                        </div>
                    </div>
                </div>
                <div class="bg-white rounded-xl p-6 shadow-md border border-gray-200 hover:shadow-lg transition-shadow transform hover:-translate-y-1">
                    <div class="flex items-center gap-3">
                        <div class="h-10 w-10 rounded-full bg-green-100 flex items-center justify-center text-green-600">
                            <i class="fa-solid fa-image"></i>
                        </div>
                        <div>
                            <p class="text-sm text-gray-500">照片数量</p>
                            <p class="text-2xl font-bold">{{.ImageCount}}</p>
                        </div>
                    </div>
                </div>
                <div class="bg-white rounded-xl p-6 shadow-md border border-gray-200 hover:shadow-lg transition-shadow transform hover:-translate-y-1">
                    <div class="flex items-center gap-3">
                        <div class="h-10 w-10 rounded-full bg-purple-100 flex items-center justify-center text-purple-600">
                            <i class="fa-solid fa-video"></i>
                        </div>
                        <div>
                            <p class="text-sm text-gray-500">视频数量</p>
                            <p class="text-2xl font-bold">{{.VideoCount}}</p>
                        </div>
                    </div>
                </div>
            </section>
            
            <!-- 照片区域 -->
            <section>
                <div class="mb-6 flex items-center justify-between">
                    <h2 class="text-2xl font-bold flex items-center gap-2"><i class="fa-solid fa-image text-green-500"></i>
                        照片
                    </h2>
                    <span class="text-sm px-3 py-1 rounded-full bg-green-100 text-green-700">
                        {{.ImageCount}} 个文件
                    </span>
                </div>
                {{if .Images}}
                <div class="space-y-6">
                    <div class="flex items-center justify-between mb-4">
                        <div>
                            <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-blue-100 text-blue-600">
                                <i class="fa-solid fa-image mr-1"></i>
                                照片文件
                            </span>
                        </div>
                        <div class="flex items-center gap-2">
                            <span class="text-sm text-gray-500">视图：</span>
                            <div class="inline-flex rounded-md border border-gray-300">
                                <button class="gridViewBtn flex h-9 w-9 items-center justify-center text-sm bg-blue-600 text-white">
                                    <i class="fa-solid fa-th-large"></i>
                                </button>
                                <button class="listViewBtn flex h-9 w-9 items-center justify-center text-sm text-gray-600 hover:bg-gray-100">
                                    <i class="fa-solid fa-list"></i>
                                </button>
                            </div>
                        </div>
                    </div>
                    <div class="gridView">
                        <div id="photoGrid" class="grid grid-cols-2 gap-3 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
                            {{range .Images}}
                            <div class="group relative rounded-xl overflow-hidden bg-white shadow-md hover:shadow-lg transition-all">
                                <div class="relative aspect-video overflow-hidden bg-gray-100">
                                    <img src="{{if .ThumbnailPath}}{{.ThumbnailPath}}{{else}}{{.URL}}{{end}}" data-original="{{.URL}}" alt="{{.Name}}" class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105 cursor-pointer">
                                </div>
                                <div class="p-3">
                                    <h4 class="truncate text-sm font-medium">{{.Name}}</h4>
                                    <div class="mt-2 space-y-1 text-xs text-gray-500">
                                        <div class="flex justify-between">
                                            <span>图片</span>
                                            <span>{{.FormattedSize}}</span>
                                        </div>
                                        <div class="flex justify-between">
                                            <span>上传时间</span>
                                            <span>{{.FormattedDate}}</span>
                                        </div>
                                    </div>
                                    <div class="mt-2 flex justify-between">
                                        <button class="downloadBtn rounded-full bg-blue-500 p-2 text-white hover:bg-blue-600 transition-colors" data-id="{{.ID}}">
                                            <i class="fa-solid fa-download"></i>
                                        </button>
                                        <button class="deleteBtn rounded-full bg-red-500 p-2 text-white hover:bg-red-600 transition-colors" data-id="{{.ID}}">
                                            <i class="fa-solid fa-trash"></i>
                                        </button>
                                    </div>
                                </div>
                            </div>
                            {{end}}
                        </div>
                    </div>
                    <div class="listView hidden">
                        <div class="space-y-4">
                            {{range .Images}}
                            <div class="flex flex-wrap items-center gap-4 rounded-lg border border-gray-200 bg-white p-4 shadow-sm transition-all hover:shadow-md">
                                <div class="h-20 w-32 flex-shrink-0 overflow-hidden rounded-md bg-gray-100">
                                    <img src="{{if .ThumbnailPath}}{{.ThumbnailPath}}{{else}}{{.URL}}{{end}}" data-original="{{.URL}}" alt="{{.Name}}" class="h-full w-full object-cover cursor-pointer">
                                </div>
                                <div class="flex-1 min-w-0">
                                    <h4 class="truncate text-sm font-medium">{{.Name}}</h4>
                                    <div class="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-gray-500">
                                        <span>图片</span>
                                        <span>{{.FormattedSize}}</span>
                                        <span>{{.FormattedDate}}</span>
                                    </div>
                                </div>
                                <div class="flex items-center gap-2">
                                    <button class="downloadBtn rounded-full bg-blue-500 p-2 text-white hover:bg-blue-600 transition-colors" data-id="{{.ID}}">
                                        <i class="fa-solid fa-download"></i>
                                    </button>
                                    <button class="deleteBtn rounded-full bg-red-500 p-2 text-white hover:bg-red-600 transition-colors" data-id="{{.ID}}">
                                        <i class="fa-solid fa-trash"></i>
                                    </button>
                                </div>
                            </div>
                            {{end}}
                        </div>
                    </div>
                    <div class="rounded-lg bg-gray-50 p-4 text-sm text-gray-600">
                        <p>共 {{.ImageCount}} 个照片文件</p>
                    </div>
                </div>
                {{else}}
                <div class="rounded-xl bg-white p-8 text-center shadow-md">
                    <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 text-gray-400">
                        <i class="fa-solid fa-image text-2xl"></i>
                    </div>
                    <h3 class="mb-2 text-lg font-medium">暂无图片文件</h3>
                    <p class="text-sm text-gray-500">上传您的第一张图片，开始创建您的照片集</p>
                </div>
                {{end}}
            </section>
            
            <!-- 视频区域 -->
            <section>
                <div class="mb-6 flex items-center justify-between">
                    <h2 class="text-2xl font-bold flex items-center gap-2">
                        <i class="fa-solid fa-video text-purple-500"></i>
                        视频
                    </h2>
                    <span class="text-sm px-3 py-1 rounded-full bg-purple-100 text-purple-700">
                        {{.VideoCount}} 个文件
                    </span>
                </div>
                {{if .Videos}}
                <div class="space-y-6">
                    <div class="flex items-center justify-between mb-4">
                        <div>
                            <span class="inline-flex items-center px-3 py-1 rounded-full text-sm font-medium bg-purple-100 text-purple-600">
                                <i class="fa-solid fa-video mr-1"></i>
                                视频文件
                            </span>
                        </div>
                        <div class="flex items-center gap-2">
                            <span class="text-sm text-gray-500">视图：</span>
                            <div class="inline-flex rounded-md border border-gray-300">
                                <button class="gridViewBtn flex h-9 w-9 items-center justify-center text-sm bg-blue-600 text-white">
                                    <i class="fa-solid fa-th-large"></i>
                                </button>
                                <button class="listViewBtn flex h-9 w-9 items-center justify-center text-sm text-gray-600 hover:bg-gray-100">
                                    <i class="fa-solid fa-list"></i>
                                </button>
                            </div>
                        </div>
                    </div>
                    <div class="gridView">
                        <div class="grid grid-cols-2 gap-3 sm:grid-cols-2 md:grid-cols-3 lg:grid-cols-4">
                            {{range .Videos}}
                            <div class="group relative rounded-xl overflow-hidden bg-white shadow-md hover:shadow-lg transition-all">
                                <div class="relative aspect-video overflow-hidden bg-gray-100">
                                    <img src="{{if .ThumbnailPath}}{{.ThumbnailPath}}{{else}}https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=Video%20thumbnail%20placeholder&sign=8f7dc158d231e34ee58cf68119c61936{{end}}" alt="{{.Name}} thumbnail" class="h-full w-full object-cover">
                                    <div class="absolute inset-0 flex items-center justify-center bg-black/20 opacity-0 group-hover:opacity-100 transition-opacity">
                                        <div class="flex h-16 w-16 items-center justify-center rounded-full bg-blue-600/90 text-white">
                                            <i class="fa-solid fa-play"></i>
                                        </div>
                                    </div>
                                </div>
                                <div class="p-3">
                                    <h4 class="truncate text-sm font-medium">{{.Name}}</h4>
                                    <div class="mt-2 space-y-1 text-xs text-gray-500">
                                        <div class="flex justify-between">
                                            <span>视频</span>
                                            <span>{{.FormattedSize}}</span>
                                        </div>
                                        <div class="flex justify-between">
                                            <span>上传时间</span>
                                            <span>{{.FormattedDate}}</span>
                                        </div>
                                    </div>
                                    <div class="mt-2 flex justify-between">
                                        <button class="downloadBtn rounded-full bg-blue-500 p-2 text-white hover:bg-blue-600 transition-colors" data-id="{{.ID}}">
                                            <i class="fa-solid fa-download"></i>
                                        </button>
                                        <button class="deleteBtn rounded-full bg-red-500 p-2 text-white hover:bg-red-600 transition-colors" data-id="{{.ID}}">
                                            <i class="fa-solid fa-trash"></i>
                                        </button>
                                    </div>
                                </div>
                            </div>
                            {{end}}
                        </div>
                    </div>
                    <div class="listView hidden">
                        <div class="space-y-4">
                            {{range .Videos}}
                            <div class="flex flex-wrap items-center gap-4 rounded-lg border border-gray-200 bg-white p-4 shadow-sm transition-all hover:shadow-md">
                                <div class="h-20 w-32 flex-shrink-0 overflow-hidden rounded-md bg-gray-100">
                                    <div class="relative h-full w-full">
                                        <img src="{{if .ThumbnailPath}}{{.ThumbnailPath}}{{else}}https://space.coze.cn/api/coze_space/gen_image?image_size=landscape_16_9&prompt=Video%20thumbnail%20placeholder&sign=8f7dc158d231e34ee58cf68119c61936{{end}}" alt="{{.Name}} thumbnail" class="h-full w-full object-cover">
                                        <div class="absolute inset-0 flex items-center justify-center bg-black/20">
                                            <div class="flex h-8 w-8 items-center justify-center rounded-full bg-blue-600/90 text-white">
                                                <i class="fa-solid fa-play text-xs"></i>
                                            </div>
                                        </div>
                                    </div>
                                </div>
                                <div class="flex-1 min-w-0">
                                    <h4 class="truncate text-sm font-medium">{{.Name}}</h4>
                                    <div class="mt-1 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs text-gray-500">
                                        <span>视频</span>
                                        <span>{{.FormattedSize}}</span>
                                        <span>{{.FormattedDate}}</span>
                                    </div>
                                </div>
                                <div class="flex items-center gap-2">
                                    <button class="downloadBtn rounded-full bg-blue-500 p-2 text-white hover:bg-blue-600 transition-colors" data-id="{{.ID}}">
                                        <i class="fa-solid fa-download"></i>
                                    </button>
                                    <button class="deleteBtn rounded-full bg-red-500 p-2 text-white hover:bg-red-600 transition-colors" data-id="{{.ID}}">
                                        <i class="fa-solid fa-trash"></i>
                                    </button>
                                </div>
                            </div>
                            {{end}}
                        </div>
                    </div>
                    <div class="rounded-lg bg-gray-50 p-4 text-sm text-gray-600">
                        <p>共 {{.VideoCount}} 个视频文件</p>
                    </div>
                </div>
                {{else}}
                <div class="rounded-xl bg-white p-8 text-center shadow-md">
                    <div class="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-gray-100 text-gray-400">
                        <i class="fa-solid fa-video text-2xl"></i>
                    </div>
                    <h3 class="mb-2 text-lg font-medium">暂无视频文件</h3>
                    <p class="text-sm text-gray-500">上传您的第一个视频文件，开始构建您的视频库</p>
                </div>
                {{end}}
            </section>
        </div>
    </main>
    
    <!-- 页脚 -->
    <footer class="border-t border-gray-200 bg-white py-6">
        <div class="container mx-auto px-4 text-center text-gray-500 text-sm">
       <p>© {{.CurrentYear}} 媒体管理器 | 所有文件均存储在您的火山引擎ECS服务器上</p>
        </div>
    </footer>
    
    <!-- 认证弹窗 -->
    <div id="authModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/50 backdrop-blur-sm hidden">
        <div class="relative z-30 mx-auto w-full max-w-md rounded-2xl bg-white p-8 shadow-2xl">
            <button id="closeAuthModal" class="absolute right-4 top-4 rounded-full p-2 text-gray-500 hover:bg-gray-100 transition-colors" aria-label="关闭">
                <i class="fa-solid fa-times"></i>
            </button>
            <div class="mx-auto mb-6 flex h-16 w-16 items-center justify-center rounded-full bg-blue-10 text-blue-600">
                <i class="fa-solid fa-cloud-arrow-up text-2xl"></i>
            </div>
            <h2 class="mb-2 text-center text-2xl font-bold">安全验证</h2>
            <p class="mb-6 text-center text-sm text-gray-500">请输入今天的上传指令以解锁此功能</p>
            <form id="authForm" class="space-y-4">
                <div>
                    <label for="authCode" class="mb-1 block text-sm font-medium text-gray-700">认证指令</label>
                    <div class="relative">
                        <span class="absolute left-3 top-1/2 -translate-y-1/2 text-gray-500">
                            <i class="fa-solid fa-key"></i>
                        </span>
        <input id="authCode" type="text" placeholder="" class="w-full rounded-lg border px-10 py-3 text-gray-700 focus:border-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-200">
                    </div>
                </div>
                <button type="submit" class="w-full rounded-lg bg-blue-600 px-6 py-3 text-white shadow-lg hover:bg-blue-700 focus:outline-none focus:ring-2 focus:ring-blue-500">
                    <div class="flex items-center justify-center gap-2">
                        <i class="fa-solid fa-right-to-bracket"></i>
                        <span>验证指令</span>
                    </div>
                </button>
                     <div class="text-center text-xs text-gray-500">
                         <p>请输入验证指令</p>
                     </div>
            </form>
        </div>
    </div>
    
    <!-- Toast通知组件 -->
    <div id="toast" class="fixed bottom-6 right-6 z-50 px-4 py-3 rounded-lg shadow-lg transform transition-all duration-300 translate-y-10 opacity-0 bg-gray-800 text-white">
        <div class="flex items-center gap-2">
            <i id="toastIcon" class="fa-solid"></i>
            <span id="toastMessage"></span>
        </div>
    </div>
    
    <!-- JavaScript -->
    <script src="/static/js/app.js"></script>

    <!-- 视频播放模态框 -->
    
    <div id="videoModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/90 hidden">
        <button id="closeVideoModal" class="absolute top-4 right-4 text-white hover:text-red-500 z-50 bg-black/50 rounded-full w-12 h-12 flex items-center justify-center transition-colors shadow-lg border border-white/20">
            <i class="fa-solid fa-times text-3xl"></i>
        </button>
        <div class="w-full max-w-5xl">
            <div class="flex justify-between items-center mb-4 px-4">
                <span class="text-white text-lg font-semibold">视频播放</span>
                <div class="flex items-center gap-2">
                    <label class="text-white text-sm">分辨率:</label>
                    <select id="resolutionSelect" class="bg-gray-800 text-white border border-gray-600 rounded px-3 py-1 text-sm focus:outline-none focus:ring-1 focus:ring-blue-500">
                        <option value="original">原画</option>
                        <option value="1080p">1080p</option>
                        <option value="720p">720p</option>
                        <option value="480p">480p</option>
                    </select>
                </div>
            </div>
            <div class="aspect-video bg-black">
                <video id="videoPlayer" class="w-full h-full" controls>
                    <source src="" type="video/mp4">
                    您的浏览器不支持视频播放。
                </video>
            </div>
        </div>
    </div>

    <!-- 全局访问认证模态框 -->
    <div id="siteAuthModal" class="fixed inset-0 z-[100] flex items-center justify-center bg-gray-900 transition-opacity duration-500">
        <div class="w-full max-w-md p-8 bg-white rounded-2xl shadow-2xl transform transition-all scale-100">
            <div class="text-center mb-8">
                <div class="mx-auto w-16 h-16 bg-blue-100 rounded-full flex items-center justify-center mb-4 text-blue-600">
                    <i class="fa-solid fa-shield-halved text-3xl"></i>
                </div>
                <h2 class="text-2xl font-bold text-gray-800">访问验证</h2>
                <p class="text-gray-500 mt-2">郑泽涛帅不帅？</p>
            </div>
            <form id="siteAuthForm" class="space-y-6">
                <div>
                    <label class="block text-sm font-medium text-gray-700 mb-2">请输入验证指令</label>
                    <input type="text" id="siteAuthInput" class="w-full px-4 py-3 rounded-lg border border-gray-300 focus:ring-2 focus:ring-blue-500 focus:border-blue-500 transition-colors text-center text-lg tracking-widest" placeholder="输入指令" autocomplete="off">
                </div>
                <button type="submit" class="w-full py-3 px-4 bg-blue-600 hover:bg-blue-700 text-white font-medium rounded-lg shadow-lg hover:shadow-xl transition-all duration-200 transform hover:-translate-y-0.5">
                    确认进入
                </button>
            </form>
            <p id="siteAuthError" class="mt-4 text-center text-red-500 text-sm hidden"></p>
        </div>
    </div>
</body>
</html>
`

	// 写入主页面模板
	if err := os.WriteFile(filepath.Join(templateDir, "index.html"), []byte(mainTemplate), 0644); err != nil {
		log.Fatalf("Failed to create main template: %v", err)
	}
}

// 创建静态资源文件
func createStaticFiles(staticDir, uploadSuffix, downloadSuffix, deleteSuffix string) {
	// 创建CSS目录
	cssDir := filepath.Join(staticDir, "css")
	if err := os.MkdirAll(cssDir, 0755); err != nil {
		log.Fatalf("Failed to create CSS directory: %v", err)
	}

	// 创建JS目录
	jsDir := filepath.Join(staticDir, "js")
	if err := os.MkdirAll(jsDir, 0755); err != nil {
		log.Fatalf("Failed to create JS directory: %v", err)
	}

	// CSS样式文件
	cssContent := `/* 自定义样式 - Go媒体管理器 */
@keyframes fadeIn {
    from { opacity: 0; }
    to { opacity: 1; }
}

@keyframes slideUp {
    from { transform: translateY(20px); opacity: 0; }
    to { transform: translateY(0); opacity: 1; }
}

@keyframes pulse {
    0%, 100% { transform: scale(1); opacity: 0.5; }
    50% { transform: scale(1.1); opacity: 0.3; }
}

@keyframes bounce {
    0%, 100% { transform: translateY(0); }
    50% { transform: translateY(-5px); }
}

.animate-fade-in {
    animation: fadeIn 0.5s ease-in-out;
}

.animate-slide-up {
    animation: slideUp 0.4s ease-out;
}

.animate-pulse {
    animation: pulse 8s ease-in-out infinite;
}

.animate-bounce {
    animation: bounce 2s ease-in-out infinite;
}

/* 自定义滚动条 */
::-webkit-scrollbar {
    width: 8px;
    height: 8px;
}

::-webkit-scrollbar-track {
    background: #f1f1f1;
    border-radius: 4px;
}

::-webkit-scrollbar-thumb {
    background: #c1c1c1;
    border-radius: 4px;
}

::-webkit-scrollbar-thumb:hover {
    background: #a1a1a1;
}

/* 深色模式支持 */
.dark {
    color-scheme: dark;
}

.dark body {
    background-color: #111827;
    color: #f9fafb;
}

.dark header {
    background-color: rgba(17, 24, 39, 0.8);
    border-color: #374151;
}

.dark .bg-white {
    background-color: #1f2937;
}

.dark .border-gray-200 {
    border-color: #374151;
}

.dark .text-gray-800 {
    color: #f9fafb;
}

.dark .text-gray-600 {
    color: #d1d5db;
}

.dark .text-gray-500 {
    color: #9ca3af;
}

.dark .hover:bg-gray-200 {
    --tw-hover-bg-opacity: 1;
    background-color: rgba(55, 65, 81, var(--tw-hover-bg-opacity));
}

.dark .bg-gray-100 {
    background-color: #374151;
}

.dark .text-gray-700 {
    color: #e5e7eb;
}

.dark .bg-gray-50 {
    background-color: #1f2937;
}

.dark .bg-blue-50 {
    background-color: rgba(59, 130, 246, 0.1);
}

.dark .hover:bg-blue-600 {
    --tw-hover-bg-opacity: 1;
    background-color: rgba(37, 99, 235, var(--tw-hover-bg-opacity));
}

.dark .hover:bg-red-600 {
    --tw-hover-bg-opacity: 1;
    background-color: rgba(220, 38, 38, var(--tw-hover-bg-opacity));
}

.dark .backdrop-blur-sm {
    backdrop-filter: blur(4px);
}

.dark .hover:shadow-lg {
    box-shadow: 0 10px 15px -3px rgba(0, 0, 0, 0.1), 0 4px 6px -2px rgba(0, 0, 0, 0.05);
}

/* 深色模式滚动条 */
.dark ::-webkit-scrollbar-track {
    background: #1f2937;
}

.dark ::-webkit-scrollbar-thumb {
    background: #4b5563;
}

.dark ::-webkit-scrollbar-thumb:hover {
    background: #6b7280;
}

/* 移动端优化 */
@media (max-width: 640px) {
    /* 减小顶部导航栏的高度和间距 */
    header .container {
        padding-top: 0.75rem !important;
        padding-bottom: 0.75rem !important;
    }
    
    header h1 {
        font-size: 1.125rem !important;
    }
    
    /* 减小主内容区域的间距 */
    main {
        padding-top: 1.5rem !important;
        padding-bottom: 1.5rem !important;
    }
    
    /* 减小上传区域的内边距 */
    #uploadArea {
        padding: 1.5rem !important;
    }
    
    #uploadArea h3 {
        font-size: 1rem !important;
    }
    
    #uploadArea p {
        font-size: 0.875rem !important;
    }
    
    /* 统计卡片优化 */
    section.grid .rounded-xl {
        padding: 1rem !important;
    }
    
    section.grid .text-2xl {
        font-size: 1.5rem !important;
    }
    
    /* 媒体网格优化 */
    .gridView .grid {
        gap: 0.75rem !important;
    }
    
    .gridView .group .p-3 {
        padding: 0.75rem !important;
    }
    
    .gridView .group h4 {
        font-size: 0.875rem !important;
    }
    
    /* 列表视图优化 */
    .listView .flex-wrap {
        padding: 0.75rem !important;
    }
    
    .listView .h-20 {
        height: 4rem !important;
    }
    
    .listView .w-32 {
        width: 6rem !important;
    }
    
    /* 按钮优化 */
    button.p-2 {
        padding: 0.5rem !important;
    }
    
    /* 隐藏不必要的元素 */
    .hidden.md-flex {
        display: none !important;
    }
    
    /* 调整缩放滑块宽度 */
    #zoomSlider {
        width: 4rem !important;
    }
}`

	// JavaScript文件
	jsContent := `// 主应用逻辑 - Go媒体管理器
document.addEventListener('DOMContentLoaded', function() {

    // --- 1. 全局错误捕获 (优先) ---
    window.addEventListener('error', function(event) {
        if (event.message === 'ResizeObserver loop limit exceeded') return;
        showToast('系统错误: ' + event.message, 'error');
    });
    window.addEventListener('unhandledrejection', function(event) {
        showToast('异步错误: ' + (event.reason ? event.reason.message || event.reason : '未知错误'), 'error');
    });

    // --- 2. Toast 工具 ---
    const toast = document.getElementById('toast');
    const toastIcon = document.getElementById('toastIcon');
    const toastMessage = document.getElementById('toastMessage');

    window.showToast = function(type, message) {
        if (!toast) return;
        toastIcon.className = 'fa-solid';
        if (type === 'success') {
            toast.classList.add('bg-green-600');
            toast.classList.remove('bg-red-600', 'bg-yellow-600', 'bg-blue-600');
            toastIcon.classList.add('fa-check-circle');
        } else if (type === 'error') {
            toast.classList.add('bg-red-600');
            toast.classList.remove('bg-green-600', 'bg-yellow-600', 'bg-blue-600');
            toastIcon.classList.add('fa-exclamation-circle');
        } else {
            toast.classList.add('bg-blue-600');
            toast.classList.remove('bg-green-600', 'bg-red-600', 'bg-yellow-600');
            toastIcon.classList.add('fa-info-circle');
        }
        toastMessage.textContent = message;
        toast.classList.remove('translate-y-10', 'opacity-0');
        setTimeout(() => {
            toast.classList.add('translate-y-10', 'opacity-0');
        }, 3000);
    };

            // --- 2.5 操作验证逻辑 (Custom) ---
    let pendingAuthContext = null;

    function checkOpsAuth(type, callback) {
        const expiryKey = 'auth_expiry_' + type;
        const opsExpiry = localStorage.getItem(expiryKey);
        const now = Date.now();
        
        if (opsExpiry && now < parseInt(opsExpiry)) {
            callback();
            return;
        }
        
        pendingAuthContext = { type: type, callback: callback };
        const authModal = document.getElementById('authModal');
        if (authModal) {
            const titleEl = authModal.querySelector('h2');
            const titleMap = {
                'upload': '请输入上传指令',
                'download': '请输入下载指令',
                'delete': '请输入删除指令'
            };
            if (titleEl) titleEl.textContent = titleMap[type] || '安全验证';
            
            authModal.classList.remove('hidden');
            const codeInput = document.getElementById('authCode');
            if (codeInput) {
                codeInput.value = '';
                setTimeout(() => codeInput.focus(), 100);
            }
        }
    }

    function initAuthForm() {
        const authForm = document.getElementById('authForm');
        if (authForm) {
            const newForm = authForm.cloneNode(true);
            authForm.parentNode.replaceChild(newForm, authForm);
            
            newForm.addEventListener('submit', function(e) {
                e.preventDefault();
                const code = document.getElementById('authCode').value;
                const today = new Date();
                const mm = String(today.getMonth() + 1).padStart(2, '0');
                const dd = String(today.getDate()).padStart(2, '0');
                const dateStr = mm + dd;
                
                let correctCode = '';
                if (pendingAuthContext) {
                    switch (pendingAuthContext.type) {
                        case 'upload': correctCode = dateStr + '__UPLOAD_SUFFIX__'; break;
                        case 'download': correctCode = dateStr + '__DOWNLOAD_SUFFIX__'; break;
                        case 'delete': correctCode = dateStr + '__DELETE_SUFFIX__'; break;
                    }
                }
                
                if (code === correctCode) {
                    const expiry = Date.now() + 24 * 60 * 60 * 1000;
                    if (pendingAuthContext) {
                        localStorage.setItem('auth_expiry_' + pendingAuthContext.type, expiry);
                    }
                    
                    document.getElementById('authModal').classList.add('hidden');
                    if (typeof showToast === 'function') showToast('success', '验证成功');
                    
                    if (pendingAuthContext && pendingAuthContext.callback) {
                        pendingAuthContext.callback();
                        pendingAuthContext = null;
                    }
                } else {
                    if (typeof showToast === 'function') showToast('error', '指令错误');
                }
            });
        }
        
        const closeAuthModal = document.getElementById('closeAuthModal');
        if (closeAuthModal) {
            const newBtn = closeAuthModal.cloneNode(true);
            closeAuthModal.parentNode.replaceChild(newBtn, closeAuthModal);
            
            newBtn.addEventListener('click', () => {
                document.getElementById('authModal').classList.add('hidden');
                pendingAuthContext = null;
            });
        }
    }
    
    // Call init immediately
    initAuthForm();

    // --- 3. 全局认证逻辑 (关键) ---
    try {
        const siteAuthModal = document.getElementById('siteAuthModal');
        const siteAuthForm = document.getElementById('siteAuthForm');
        const siteAuthInput = document.getElementById('siteAuthInput');
        const siteAuthError = document.getElementById('siteAuthError');
        
        const authExpiry = localStorage.getItem('site_auth_expiry');
        const now = Date.now();
        let isAuthenticated = false;
        
        if (authExpiry && now < parseInt(authExpiry)) {
            isAuthenticated = true;
        }
        
        if (isAuthenticated) {
            if (siteAuthModal) siteAuthModal.classList.add('hidden');
            document.body.style.overflow = '';
        } else {
            if (siteAuthModal) siteAuthModal.classList.remove('hidden');
            document.body.style.overflow = 'hidden';
            if (siteAuthInput) setTimeout(() => siteAuthInput.focus(), 100);
        }
        
        if (siteAuthForm) {
            siteAuthForm.addEventListener('submit', function(e) {
                e.preventDefault();
                const val = siteAuthInput.value.trim();
                const today = new Date();
                const mm = String(today.getMonth() + 1).padStart(2, '0');
                const dd = String(today.getDate()).padStart(2, '0');
                const correctCode = mm + dd;
                
                if (val === correctCode) {
                    const expiry = Date.now() + 24 * 60 * 60 * 1000;
                    localStorage.setItem('site_auth_expiry', expiry);
                    
                    siteAuthModal.classList.add('opacity-0');
                    setTimeout(() => {
                        siteAuthModal.classList.add('hidden');
                        document.body.style.overflow = '';
                    }, 500);
                } else {
                    siteAuthError.innerText = '指令错误，请重新输入';
                    siteAuthError.classList.remove('hidden');
                    siteAuthInput.classList.add('border-red-500');
                    siteAuthInput.value = '';
                }
            });
            
            if (siteAuthInput) {
                siteAuthInput.addEventListener('input', () => {
                    siteAuthError.classList.add('hidden');
                    siteAuthInput.classList.remove('border-red-500');
                });
            }
        }
    } catch (e) {
        console.error('Auth logic error:', e);
    }

    // --- 4. 基础 UI 逻辑 ---
    try {
        // 主题切换
        const themeToggle = document.getElementById('themeToggle');
        function setTheme(theme) {
            document.documentElement.classList.remove('light', 'dark');
            document.documentElement.classList.add(theme);
            localStorage.setItem('theme', theme);
            if (themeToggle) {
                if (theme === 'dark') themeToggle.innerHTML = '<i class="fa-solid fa-sun"></i>';
                else themeToggle.innerHTML = '<i class="fa-solid fa-moon"></i>';
            }
        }
        const savedTheme = localStorage.getItem('theme');
        const prefersDark = window.matchMedia('(prefers-color-scheme: dark)').matches;
        setTheme(savedTheme || (prefersDark ? 'dark' : 'light'));
        
        if (themeToggle) {
            themeToggle.addEventListener('click', function() {
                const currentTheme = localStorage.getItem('theme') || (prefersDark ? 'dark' : 'light');
                setTheme(currentTheme === 'light' ? 'dark' : 'light');
            });
        }

        // 视图切换
        document.querySelectorAll('.gridViewBtn').forEach(btn => {
            btn.addEventListener('click', function() {
                const section = this.closest('section');
                section.querySelector('.gridView').classList.remove('hidden');
                section.querySelector('.listView').classList.add('hidden');
                
                const gridBtn = this.parentElement.querySelector('.gridViewBtn');
                const listBtn = this.parentElement.querySelector('.listViewBtn');
                gridBtn.classList.add('bg-blue-600', 'text-white');
                gridBtn.classList.remove('text-gray-600', 'hover:bg-gray-100');
                listBtn.classList.remove('bg-blue-600', 'text-white');
                listBtn.classList.add('text-gray-600', 'hover:bg-gray-100');
            });
        });
        document.querySelectorAll('.listViewBtn').forEach(btn => {
            btn.addEventListener('click', function() {
                const section = this.closest('section');
                section.querySelector('.gridView').classList.add('hidden');
                section.querySelector('.listView').classList.remove('hidden');
                
                const gridBtn = this.parentElement.querySelector('.gridViewBtn');
                const listBtn = this.parentElement.querySelector('.listViewBtn');
                gridBtn.classList.remove('bg-blue-600', 'text-white');
                gridBtn.classList.add('text-gray-600', 'hover:bg-gray-100');
                listBtn.classList.add('bg-blue-600', 'text-white');
                listBtn.classList.remove('text-gray-600', 'hover:bg-gray-100');
            });
        });

        // 缩放滑块
        const zoomSlider = document.getElementById('zoomSlider');
        if (zoomSlider) {
            zoomSlider.addEventListener('input', function(e) {
                const cols = e.target.value;
                document.querySelectorAll('.gridView .grid').forEach(grid => {
                    grid.className = 'grid grid-cols-1 gap-4';
                    grid.style.gridTemplateColumns = 'repeat(' + cols + ', minmax(0, 1fr))';
                });
            });
        }
    } catch (e) {
        console.error('UI logic error:', e);
    }

    // --- 5. 文件操作 (上传/下载/删除) ---
    try {
        // 下载
        document.querySelectorAll('.downloadBtn').forEach(btn => {
            btn.addEventListener('click', function() {
                const id = this.dataset.id;
                checkOpsAuth('download', () => {
                    window.open('/api/media/file/' + id, '_blank');
                });
            });
        });

        // 删除
        document.querySelectorAll('.deleteBtn').forEach(btn => {
            btn.addEventListener('click', function() {
                const id = this.dataset.id;
                checkOpsAuth('delete', () => {
                    if (confirm('确定要删除这个文件吗？')) {
                        fetch('/api/media/' + id, { method: 'DELETE' })
                        .then(res => {
                            if (!res.ok) throw new Error('删除失败');
                            showToast('success', '文件已删除');
                            setTimeout(() => window.location.reload(), 1000);
                        })
                        .catch(e => showToast('error', e.message));
                    }
                });
            });
        });

        // 上传 (包含压缩逻辑)
        const fileInput = document.getElementById('fileInput');
        const selectFileBtn = document.getElementById('selectFileBtn');
        const uploadArea = document.getElementById('uploadArea');
        const uploadStatus = document.getElementById('uploadStatus');
        const progressContainer = document.getElementById('uploadProgressContainer');
        const progressBar = document.getElementById('uploadProgressBar');
        const progressText = document.getElementById('uploadProgressText');
        const speedText = document.getElementById('uploadSpeed');

        if (selectFileBtn && fileInput) {
            selectFileBtn.addEventListener('click', () => checkOpsAuth('upload', () => fileInput.click()));
            fileInput.addEventListener('change', (e) => {
                if (e.target.files.length > 0) handleUpload(e.target.files);
            });
        }

        if (uploadArea) {
            ['dragenter', 'dragover', 'dragleave', 'drop'].forEach(eventName => {
                uploadArea.addEventListener(eventName, (e) => { e.preventDefault(); e.stopPropagation(); }, false);
            });
            ['dragenter', 'dragover'].forEach(eventName => {
                uploadArea.addEventListener(eventName, () => uploadArea.classList.add('border-blue-500', 'bg-blue-50'), false);
            });
            ['dragleave', 'drop'].forEach(eventName => {
                uploadArea.addEventListener(eventName, () => uploadArea.classList.remove('border-blue-500', 'bg-blue-50'), false);
            });
            uploadArea.addEventListener('drop', (e) => {
                e.preventDefault();
                const files = e.dataTransfer.files;
                if (files.length > 0) {
                    checkOpsAuth('upload', () => {
                        handleUpload(files);
                    });
                }
            }, false);
        }

        function handleUpload(files) {
            if (files.length === 0) return;
            
            const formData = new FormData();
            for (let i = 0; i < files.length; i++) {
                formData.append('files', files[i]);
            }

            const compressionSelect = document.getElementById('compressionSelect');
            if (compressionSelect) {
                formData.append('compression', compressionSelect.value);
            }

            if (progressContainer) {
                progressContainer.classList.remove('hidden');
                progressBar.style.width = '0%';
                progressText.innerText = '0%';
                speedText.innerText = '0 MB/s';
            }

            const xhr = new XMLHttpRequest();
            xhr.open('POST', '/api/media/upload', true);
            
            let startTime = Date.now();
            let startLoaded = 0;
            
            xhr.upload.onprogress = function(e) {
                if (e.lengthComputable && progressContainer) {
                    const percent = (e.loaded / e.total) * 100;
                    progressBar.style.width = percent + '%';
                    progressText.innerText = Math.round(percent) + '%';
                    
                    const currentTime = Date.now();
                    const deltaTime = (currentTime - startTime) / 1000;
                    if (deltaTime > 0.5) {
                        const deltaLoaded = e.loaded - startLoaded;
                        const speed = (deltaLoaded / deltaTime) / (1024 * 1024);
                        speedText.innerText = speed.toFixed(2) + ' MB/s';
                        startTime = currentTime;
                        startLoaded = e.loaded;
                    }
                }
            };
            
            xhr.onload = function() {
                if (xhr.status === 200) {
                    if (progressBar) progressBar.style.width = '100%';
                    if (progressText) progressText.innerText = '上传完成';
                    try {
                        const response = JSON.parse(xhr.responseText);
                        const count = response.uploaded ? response.uploaded.length : 1;
                        showToast('success', '成功上传 ' + count + ' 个文件');
                        if (response.errors && response.errors.length > 0) {
                            showToast('error', '部分文件上传失败');
                        }
                    } catch (e) {
                        showToast('success', '上传成功');
                    }
                    setTimeout(() => location.reload(), 1500);
                } else {
                    showToast('error', '上传失败: ' + xhr.statusText);
                    if (progressContainer) progressContainer.classList.add('hidden');
                }
            };
            
            xhr.onerror = function() {
                showToast('error', '网络错误');
                if (progressContainer) progressContainer.classList.add('hidden');
            };
            
            xhr.send(formData);
        }

    } catch (e) {
        console.error('File operation error:', e);
    }

    // --- 6. Lightbox & Video Player ---
    try {
        // Viewer.js for Grid View
        const photoGrid = document.getElementById('photoGrid');
        if (photoGrid && typeof Viewer !== 'undefined') {
            new Viewer(photoGrid, {
                url: 'data-original',
                toolbar: {
                    zoomIn: 1,
                    zoomOut: 1,
                    oneToOne: 1,
                    reset: 1,
                    prev: 1,
                    play: {
                        show: 1,
                        size: 'large',
                    },
                    next: 1,
                    rotateLeft: 1,
                    rotateRight: 1,
                    flipHorizontal: 1,
                    flipVertical: 1,
                },
                title: function (image) {
                    return image.alt;
                },
                transition: true,
                interval: 3000,
            });
        }

        // Viewer.js for List View
        const listViews = document.querySelectorAll('.listView .space-y-4');
        listViews.forEach(view => {
             if (view && typeof Viewer !== 'undefined') {
                new Viewer(view, {
                    url: 'data-original',
                    toolbar: {
                        zoomIn: 1,
                        zoomOut: 1,
                        oneToOne: 1,
                        reset: 1,
                        prev: 1,
                        play: {
                            show: 1,
                            size: 'large',
                        },
                        next: 1,
                        rotateLeft: 1,
                        rotateRight: 1,
                        flipHorizontal: 1,
                        flipVertical: 1,
                    },
                    title: function (image) {
                        return image.alt;
                    },
                });
             }
        });

        // Video Player
        const videoModal = document.getElementById('videoModal');
        const videoPlayer = document.getElementById('videoPlayer');
        const closeVideoModal = document.getElementById('closeVideoModal');
        const resolutionSelect = document.getElementById('resolutionSelect');
        
        let currentVideoId = null;
        let currentTime = 0;
        
        if (closeVideoModal) {
            closeVideoModal.addEventListener('click', () => {
                videoModal.classList.add('hidden');
                videoPlayer.pause();
                videoPlayer.src = '';
                currentVideoId = null;
                currentTime = 0;
                if (resolutionSelect) {
                    resolutionSelect.value = 'original';
                }
            });
        }
        
        if (videoModal) {
            videoModal.addEventListener('click', (e) => {
                if (e.target === videoModal) {
                    closeVideoModal.click();
                }
            });
        }
        
        if (resolutionSelect) {
            resolutionSelect.addEventListener('change', () => {
                if (currentVideoId) {
                    currentTime = videoPlayer.currentTime;
                    const isPaused = videoPlayer.paused;
                    loadVideo(currentVideoId, resolutionSelect.value, currentTime, isPaused);
                }
            });
        }
        
        function loadVideo(id, resolution, time = 0, autoPlay = true) {
            const baseUrl = '/api/media/file/' + id;
            let videoUrl = baseUrl;
            if (resolution !== 'original') {
                videoUrl = baseUrl + '?res=' + resolution;
            }
            videoPlayer.src = videoUrl;
            videoPlayer.currentTime = time;
            videoPlayer.muted = true; // Default muted for autoplay policy
            if (autoPlay) {
                const playPromise = videoPlayer.play();
                if (playPromise !== undefined) {
                    playPromise.catch(error => {
                        console.log('Auto play failed:', error);
                    });
                }
            }
        }
        
        // Bind click events for videos - Grid View
        document.querySelectorAll('.gridView .group').forEach(container => {
             const videoArea = container.querySelector('.aspect-video');
             const downloadBtn = container.querySelector('.downloadBtn');
             // Check if it's a video (has play button overlay)
             if (videoArea && downloadBtn && videoArea.querySelector('.fa-play')) {
                 videoArea.style.cursor = 'pointer';
                 videoArea.addEventListener('click', (e) => {
                    e.stopPropagation();
                    currentVideoId = downloadBtn.dataset.id;
                    if (resolutionSelect) resolutionSelect.value = 'original';
                    loadVideo(currentVideoId, 'original');
                    videoModal.classList.remove('hidden');
                 });
             }
        });
        
        // Bind click events for videos - List View
        document.querySelectorAll('.listView .rounded-lg').forEach(container => {
             const videoThumb = container.querySelector('.h-20');
             const downloadBtn = container.querySelector('.downloadBtn');
             // Check if it's a video (has play button overlay)
             if (videoThumb && downloadBtn && videoThumb.querySelector('.fa-play')) {
                 videoThumb.style.cursor = 'pointer';
                 videoThumb.addEventListener('click', (e) => {
                    e.stopPropagation();
                    currentVideoId = downloadBtn.dataset.id;
                    if (resolutionSelect) resolutionSelect.value = 'original';
                    loadVideo(currentVideoId, 'original');
                    videoModal.classList.remove('hidden');
                 });
             }
        });

    } catch (e) {
        console.error('Media viewer error:', e);
    }


    // --- 7. SortableJS (Optional) ---
    try {
        const photoGrid = document.getElementById('photoGrid');
        if (photoGrid && typeof Sortable !== 'undefined') {
            new Sortable(photoGrid, {
                animation: 150,
                handle: '.group',
                ghostClass: 'bg-blue-100',
                onEnd: function (evt) {
                    const ids = Array.from(photoGrid.querySelectorAll('.downloadBtn')).map(btn => btn.dataset.id);
                    fetch('/api/media/reorder', {
                        method: 'POST',
                        headers: { 'Content-Type': 'application/json' },
                        body: JSON.stringify({ ids: ids })
                    });
                }
            });
        }
    } catch (e) {
        console.warn('Sortable init failed:', e);
    }

});
`

	// 写入CSS文件
	if err := os.WriteFile(filepath.Join(cssDir, "style.css"), []byte(cssContent), 0644); err != nil {
		log.Fatalf("Failed to create CSS file: %v", err)
	}

	// 注入配置到JS
	jsContent = strings.Replace(jsContent, "__UPLOAD_SUFFIX__", uploadSuffix, 1)
	jsContent = strings.Replace(jsContent, "__DOWNLOAD_SUFFIX__", downloadSuffix, 1)
	jsContent = strings.Replace(jsContent, "__DELETE_SUFFIX__", deleteSuffix, 1)

	// 写入JS文件
	if err := os.WriteFile(filepath.Join(jsDir, "app.js"), []byte(jsContent), 0644); err != nil {
		log.Fatalf("Failed to create JS file: %v", err)
	}
}

// 初始化数据库
func initDB() {
	var err error
	db, err = sql.Open("sqlite3", "./media.db")
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// 创建表
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS media_files (
		id TEXT PRIMARY KEY,
		name TEXT NOT NULL,
		type TEXT NOT NULL,
		size INTEGER NOT NULL,
		path TEXT NOT NULL,
		thumbnail_path TEXT,
		uploaded_at TIMESTAMP NOT NULL
	);
	`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// 检查 sort_order 字段
	var colExists int
	_ = db.QueryRow("SELECT COUNT(*) FROM pragma_table_info('media_files') WHERE name='sort_order'").Scan(&colExists)
	if colExists == 0 {
		_, err = db.Exec("ALTER TABLE media_files ADD COLUMN sort_order INTEGER DEFAULT 0")
		if err != nil {
			log.Printf("Failed to add sort_order column: %v", err)
		}
	}

	// 检查是否已有数据，没有则插入示例数据
	count := 0
	err = db.QueryRow("SELECT COUNT(*) FROM media_files").Scan(&count)
	if err != nil {
		log.Printf("Failed to count media files: %v", err)
	}

	if count == 0 {
		// 插入示例照片
		_, err = db.Exec(`
			INSERT INTO media_files (id, name, type, size, path, thumbnail_path, uploaded_at)
			VALUES
				(?, ?, ?, ?, ?, ?, ?),
				(?, ?, ?, ?, ?, ?, ?),
				(?, ?, ?, ?, ?, ?, ?),
				(?, ?, ?, ?, ?, ?, ?)
		`,
			"sample1", "example-photo1.jpg", "image/jpeg", 2048000, "./storage/example-photo1.jpg", "", time.Now().Add(-24*time.Hour),
			"sample2", "example-photo2.jpg", "image/jpeg", 1536000, "./storage/example-photo2.jpg", "", time.Now().Add(-48*time.Hour),
			"sample3", "example-video1.mp4", "video/mp4", 10485760, "./storage/example-video1.mp4", "", time.Now().Add(-72*time.Hour),
			"sample4", "example-video2.mp4", "video/mp4", 8388608, "./storage/example-video2.mp4", "", time.Now().Add(-96*time.Hour),
		)

		if err != nil {
			log.Printf("Failed to insert sample data: %v", err)
		} else {
			log.Println("Sample data inserted successfully")
		}
	}
}

// 跨域中间件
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

// 渲染主页面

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

// 从数据库获取所有媒体文件
func getAllMediaFiles() ([]MediaFile, error) {
	rows, err := db.Query("SELECT id, name, type, size, path, thumbnail_path, uploaded_at FROM media_files ORDER BY sort_order ASC, uploaded_at DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var mediaFiles []MediaFile
	for rows.Next() {
		var mf MediaFile
		var thumbnailPath sql.NullString

		if err := rows.Scan(&mf.ID, &mf.Name, &mf.Type, &mf.Size, &mf.Path, &thumbnailPath, &mf.UploadedAt); err != nil {
			return nil, err
		}

		if thumbnailPath.Valid {
			mf.ThumbnailPath = thumbnailPath.String
		}

		mediaFiles = append(mediaFiles, mf)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return mediaFiles, nil
}

// 上传文件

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


// 获取所有文件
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

// 根据ID获取文件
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

// 删除文件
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

// 提供文件下载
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

type ReorderRequest struct {
	IDs []string `json:"ids"`
}

// 更新文件顺序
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
