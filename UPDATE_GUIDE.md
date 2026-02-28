# 项目更新与重新部署指南

本文档基于之前的部署经验，指导您如何在修改代码后将更新部署到火山引擎ECS服务器（YOUR_SERVER_IP）。

## 1. 准备工作

在进行部署前，请确保您已经在本地完成了代码修改，并且代码可以正常运行（如果本地有环境的话）。

主要涉及的文件通常是：
- `App.go`：后端逻辑和内嵌模板
- `go.mod` / `go.sum`：依赖定义
- `Dockerfile`：构建配置（如果修改了构建流程）
- `docker-compose.yml`：服务配置

## 2. 快速更新流程

我们推荐使用以下步骤进行快速更新：

### 第一步：上传修改后的文件

使用 `scp` 命令将修改后的文件上传到服务器。

**Windows (PowerShell) / macOS / Linux:**

```bash
# 替换为您实际修改的文件
scp App.go go.mod Dockerfile docker-compose.yml root@YOUR_SERVER_IP:/root/media-manager/
```

> **注意**：如果涉及静态资源（如 `static/` 目录）或模板文件（如果从内嵌改为外置），请使用 `-r` 参数上传目录：
> ```bash
> scp -r static templates root@YOUR_SERVER_IP:/root/media-manager/
> ```

### 第二步：登录服务器并重构应用

登录到服务器：

```bash
ssh root@YOUR_SERVER_IP
# 密码：YOUR_PASSWORD
```

在服务器上执行更新命令：

```bash
cd /root/media-manager

# 重新构建并启动容器（-d 后台运行，--build 强制重新构建镜像）
docker compose up -d --build
```

Docker 会自动检测文件变化，重新编译 Go 应用，并平滑替换正在运行的容器。

### 第三步：验证更新

1. **查看运行日志**（确认没有启动错误）：
   ```bash
   docker compose logs -f --tail=50
   ```
   按 `Ctrl+C` 退出日志查看。

2. **浏览器访问**：
   打开 http://YOUR_SERVER_IP:8080 验证新功能。

## 3. 自动化更新脚本

为了简化操作，您可以在本地保存一个名为 `update.sh` 的脚本（如果是 Windows 则为 `update.bat`），一键完成上传和部署。

**update.sh (macOS/Linux):**

```bash
#!/bin/bash
SERVER="root@YOUR_SERVER_IP"
DIR="/root/media-manager"

echo "📤 正在上传文件..."
scp App.go go.mod Dockerfile docker-compose.yml $SERVER:$DIR/

echo "🚀 正在服务器上重新构建..."
ssh $SERVER "cd $DIR && docker compose up -d --build"

echo "✅ 更新完成！"
```

## 4. 常见问题处理

### 数据库相关
如果您修改了数据库结构（例如在 `App.go` 的 `initDB` 中添加了新表），应用启动时会自动处理（如果是 `CREATE TABLE IF NOT EXISTS`）。
如果需要**重置数据库**（警告：会丢失所有数据），可以在服务器上执行：
```bash
cd /root/media-manager
docker compose down
rm media.db
touch media.db  # 必须创建空文件，否则Docker会将其作为目录挂载
docker compose up -d
```

### 构建缓慢或失败
如果构建过程中下载依赖很慢，请检查 `Dockerfile` 中是否保留了代理配置：
```dockerfile
ENV GOPROXY=https://goproxy.cn,direct
```

### 端口冲突
如果提示端口被占用，确保没有其他服务占用 8080 端口，或者检查是否旧容器没有成功停止：
```bash
docker rm -f media-manager
```

## 5. 项目文件结构（服务器端）

服务器上的 `/root/media-manager/` 目录结构如下：

```text
/root/media-manager/
├── App.go              # 主程序代码
├── Dockerfile          # 构建文件
├── docker-compose.yml  # 编排文件
├── go.mod              # 依赖文件
├── media.db            # SQLite数据库文件（持久化）
└── storage/            # 媒体文件存储目录（持久化）
    └── thumbnails/     # 视频缩略图
```

`media.db` 和 `storage/` 目录通过 Docker Volume 挂载，**重新部署不会丢失其中的数据**。
