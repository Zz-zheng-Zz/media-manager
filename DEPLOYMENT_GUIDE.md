# 部署Go媒体管理器应用到火山引擎ECS服务器

本指南将帮助您将媒体管理器应用部署到火山引擎ECS服务器上。应用支持两种部署方式：传统部署和Docker容器化部署。

## 前置条件

1. 已购买的火山引擎ECS服务器（Linux系统）
2. 服务器已配置公网IP
3. 本地已安装SSH客户端
4. （Docker部署方式）本地已安装Docker

## 部署方式一：Docker容器化部署（推荐）

### 1. 准备Docker环境

在您的火山引擎ECS服务器上安装Docker：
```bash
# Ubuntu/Debian
apt update && apt install -y docker.io

# CentOS/RHEL
yum install -y docker
systemctl start docker
systemctl enable docker
```

### 2. 构建Docker镜像

有两种方式获取Docker镜像：

#### 方式A：本地构建并上传（推荐）

1. 在本地项目目录中创建Dockerfile（已创建）

2. 构建Docker镜像：
   ```bash
   docker build -t media-manager:latest .
   ```

3. 将镜像保存为tar文件：
   ```bash
   docker save -o media-manager.tar media-manager:latest
   ```

4. 将镜像上传到火山引擎ECS服务器：
   ```bash
   scp media-manager.tar root@xx.xx.xx.xx:/root/
   ```

5. 在火山引擎ECS服务器上加载镜像：
   ```bash
   docker load -i media-manager.tar
   ```

#### 方式B：直接在火山引擎ECS上构建

1. 将项目源码上传到火山引擎ECS服务器：
   ```bash
   scp -r . root@xx.xx.xx.xx:/root/media-manager/
   ```

2. 登录到火山引擎ECS服务器并构建镜像：
   ```bash
   ssh root@xx.xx.xx.xx
   cd /root/media-manager
   docker build -t media-manager:latest .
   ```

### 3. 运行Docker容器

1. 创建数据持久化目录：
   ```bash
   mkdir -p /opt/media-manager/storage /opt/media-manager/db
   ```

2. 运行Docker容器：
   ```bash
   docker run -d \
     --name media-manager \
     -p 8080:8080 \
     -v /opt/media-manager/storage:/app/storage \
     -v /opt/media-manager/db:/app \
     --restart unless-stopped \
     media-manager:latest
   ```

3. 检查容器运行状态：
   ```bash
   docker ps -a | grep media-manager
   ```

4. 查看容器日志：
   ```bash
   docker logs -f media-manager
   ```

### 4. 配置火山引擎安全组

确保您的火山引擎ECS服务器安全组已开放8080端口的访问权限。

### 5. 使用Nginx作为反向代理（推荐）

为了更好的性能和安全性，建议使用Nginx作为反向代理：

1. 安装Nginx：
   ```bash
   apt update && apt install -y nginx  # Ubuntu/Debian
   # 或
   yum install -y nginx  # CentOS/RHEL
   ```

2. 创建Nginx配置文件：
   ```bash
   vi /etc/nginx/sites-available/media-manager
   ```

3. 添加以下配置（替换xx.xx.xx.xx为您的火山引擎ECS公网IP或域名）：
   ```nginx
   server {
       listen 80;
       server_name xx.xx.xx.xx;  # 替换为您的火山引擎ECS公网IP或域名

       location / {
           proxy_pass http://localhost:8080;
           proxy_set_header Host $host;
           proxy_set_header X-Real-IP $remote_addr;
           proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
           proxy_set_header X-Forwarded-Proto $scheme;
       }
       
       # 直接提供媒体文件，提高性能
       location /storage/ {
           alias /opt/media-manager/storage/;
           expires 30d;
           add_header Cache-Control "public, max-age=2592000";
       }
   }
   ```

4. 创建符号链接并重启Nginx：
   ```bash
   ln -s /etc/nginx/sites-available/media-manager /etc/nginx/sites-enabled/
   nginx -t  # 检查配置是否正确
   systemctl restart nginx
   ```

### 6. 配置HTTPS（推荐）

为了安全起见，建议配置HTTPS：

1. 安装Certbot：
   ```bash
   apt update && apt install -y certbot python3-certbot-nginx  # Ubuntu/Debian
   # 或
   yum install -y certbot python3-certbot-nginx  # CentOS/RHEL
   ```

2. 获取SSL证书：
   ```bash
   certbot --nginx -d your-domain.com  # 替换为您的域名
   ```

3. 按照提示完成配置。Certbot会自动更新Nginx配置以启用HTTPS。

## 部署方式二：传统部署

### 1. 准备应用代码

1. 在本地创建一个文件夹，将`App.go`和`go.mod`文件放入其中

2. 编译Go应用：
   ```bash
   go build -o media-manager App.go
   ```

### 2. 部署到火山引擎ECS

1. 通过SSH连接到您的火山引擎ECS服务器：
   ```bash
   ssh root@xx.xx.xx.xx  # 替换为您的火山引擎ECS公网IP
   ```

2. 在服务器上创建应用目录：
   ```bash
   mkdir -p /opt/media-manager
   cd /opt/media-manager
   ```

3. 上传编译好的应用程序和配置文件到服务器：
   ```bash
   # 在本地执行
   scp ./media-manager root@xx.xx.xx.xx:/opt/media-manager/
   scp ./go.mod root@xx.xx.xx.xx:/opt/media-manager/
   ```

4. 设置应用程序可执行权限：
   ```bash
   chmod +x /opt/media-manager/media-manager
   ```

### 3. 配置系统服务

1. 创建systemd服务文件，使应用可以作为系统服务运行：
   ```bash
   vi /etc/systemd/system/media-manager.service
   ```

2. 输入以下内容：
   ```ini
   [Unit]
   Description=Media Manager Application
   After=network.target
   
   [Service]
   Type=simple
   WorkingDirectory=/opt/media-manager
   ExecStart=/opt/media-manager/media-manager
   Restart=on-failure
   RestartSec=5s
   
   [Install]
   WantedBy=multi-user.target
   ```

3. 启动服务并设置开机自启：
   ```bash
   systemctl daemon-reload
   systemctl start media-manager
   systemctl enable media-manager
   ```

4. 检查服务状态：
   ```bash
   systemctl status media-manager
   ```

### 4. 后续步骤

请参考"部署方式一"中的步骤4-6完成安全组配置、Nginx反向代理和HTTPS配置。

## 访问应用

完成上述步骤后，您可以通过浏览器访问以下地址来使用媒体管理器应用：

- 如果直接使用Go服务：`http://xx.xx.xx.xx:8080`
- 如果配置了Nginx：`http://xx.xx.xx.xx`（或您的域名）
- 如果配置了HTTPS：`https://your-domain.com`

所有上传的文件将存储在火山引擎ECS服务器的`/opt/media-manager/storage/`目录中。

## 故障排除

### Docker部署方式

1. 查看容器状态和日志：
   ```bash
   docker ps -a | grep media-manager
   docker logs -f media-manager
   ```

2. 进入容器内部检查：
   ```bash
   docker exec -it media-manager /bin/sh
   ```

3. 检查端口映射：
   ```bash
   docker port media-manager
   ```

### 通用故障排除

1. 如果无法访问应用，请检查：
   - ECS安全组是否开放了相应端口
   - 应用服务是否正常运行
   - Nginx配置是否正确
   - 防火墙设置是否正确

2. 查看Nginx日志：
   ```bash
   tail -f /var/log/nginx/error.log
   ```

## 应用功能

部署完成后，您可以使用以下功能：

1. **文件上传**：支持上传图片和视频文件，大小限制为1GB
2. **文件浏览**：以网格或列表视图浏览您的媒体文件
3. **文件下载**：下载存储在服务器上的文件
4. **文件删除**：删除不需要的媒体文件
5. **主题切换**：支持浅色和深色主题
6. **数据统计**：查看总文件数、照片数和视频数

## 安全性考虑

对于生产环境，建议采取以下安全措施：

1. 配置HTTPS加密访问（已在步骤中说明）
2. 定期备份数据库文件（`media.db`）和存储目录
3. 考虑实现更强大的用户认证机制
4. 定期更新Go版本和依赖库
5. 配置适当的文件系统权限

## Docker部署的优势

使用Docker部署有以下优势：

1. **环境一致性**：确保开发、测试和生产环境一致
2. **简化部署**：一键部署，无需手动配置依赖
3. **隔离性好**：应用之间相互隔离，避免冲突
4. **易于扩展**：便于横向扩展和负载均衡
5. **版本管理**：方便管理应用版本，支持快速回滚
6. **资源占用小**：容器共享操作系统内核，资源占用比虚拟机小

## 应用架构说明

这个应用包含两种实现方式：

1. **Go后端实现**：
   - Gin Web框架处理HTTP请求
   - SQLite数据库存储文件元数据
   - 文件上传、下载、删除功能
   - RESTful API接口

2. **React前端实现**：
   - 使用React框架构建用户界面
   - 响应式设计，支持移动端和桌面端
   - 深色/浅色主题切换
   - 美观的动画和交互效果

Docker镜像同时包含了这两种实现，可以根据需要使用。