#!/usr/bin/env python3
# -*- coding: utf-8 -*-

with open('App.go', 'r', encoding='utf-8') as f:
    content = f.read()

# 找到mainTemplate的开始和结束位置
start_marker = 'mainTemplate := `<!DOCTYPE html>'
end_marker = '`\n'

start_idx = content.find(start_marker)
if start_idx == -1:
    print("Could not find start marker")
    exit(1)

# 找到mainTemplate之后的结束位置
end_idx = content.find('`\n', start_idx + len(start_marker))
if end_idx == -1:
    print("Could not find end marker")
    exit(1)

# 重新构建一个正确的HTML模板
new_template = '''mainTemplate := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>媒体管理器 - Go实现</title>
    <link href="https://cdn.jsdelivr.net/npm/tailwindcss@2.2.19/dist/tailwind.min.css" rel="stylesheet">
    <link href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/6.7.2/css/all.min.css" rel="stylesheet">
    <link href="/static/css/style.css" rel="stylesheet">
    <script src="https://cdn.bootcdn.net/ajax/libs/Sortable/1.15.2/Sortable.min.js"></script>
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
                            支持 JPG, PNG, GIF, MP4 等格式，视频文件不超过10GB<br>
            文件将安全存储在您的火山引擎ECS服务器上
                        </p>
                        <button id="selectFileBtn" class="rounded-lg bg-blue-600 px-6 py-2 text-white shadow-md hover:bg-blue-700 transition-colors">
                            点击进行上传验证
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
                                    <img src="{{if .ThumbnailPath}}{{.ThumbnailPath}}{{else}}{{.URL}}{{end}}" alt="{{.Name}}" class="h-full w-full object-cover transition-transform duration-300 group-hover:scale-105">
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
                                    <img src="{{if .ThumbnailPath}}{{.ThumbnailPath}}{{else}}{{.URL}}{{end}}" alt="{{.Name}}" class="h-full w-full object-cover">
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
            <div class="mx-auto mb-6 flex h-16 w-16 items-center justify-center rounded-full bg-blue-100 text-blue-600">
                <i class="fa-solid fa-cloud-arrow-up text-2xl"></i>
            </div>
            <h2 class="mb-2 text-center text-2xl font-bold">上传验证</h2>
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
                    <p>请输入正确的上传指令</p>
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
    
    <!-- 图片查看模态框 -->
    <div id="imageModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/95 hidden transition-opacity duration-300 opacity-0" onclick="closeImageModal()">
        <button class="absolute top-4 right-4 text-white hover:text-gray-300 z-50 bg-black/50 rounded-full p-2 w-10 h-10 flex items-center justify-center">
            <i class="fa-solid fa-times text-xl"></i>
        </button>
        <img id="imagePreview" src="" class="max-h-[90vh] max-w-[90vw] object-contain shadow-2xl rounded-lg" alt="Preview" onclick="event.stopPropagation()">
    </div>

    <div id="videoModal" class="fixed inset-0 z-50 flex items-center justify-center bg-black/90 hidden">
        <button id="closeVideoModal" class="absolute top-4 right-4 text-white hover:text-red-500 z-50 bg-black/50 rounded-full w-12 h-12 flex items-center justify-center transition-colors shadow-lg border border-white/20">
            <i class="fa-solid fa-times text-3xl"></i>
        </button>
        <div class="w-full max-w-5xl aspect-video bg-black">
            <video id="videoPlayer" class="w-full h-full" controls>
                <source src="" type="video/mp4">
                您的浏览器不支持视频播放。
            </video>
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
</html>`
'''

# 替换原有的mainTemplate
new_content = content[:start_idx] + new_template + content[end_idx + 2:]

with open('App.go', 'w', encoding='utf-8') as f:
    f.write(new_content)

print("App.go template fixed successfully!")
