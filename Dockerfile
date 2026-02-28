# 构建阶段
FROM golang:1.21-alpine AS builder

# 安装构建依赖
RUN apk add --no-cache gcc musl-dev

WORKDIR /app

# 复制源代码
COPY . .

# 设置Go代理
ENV GOPROXY=https://goproxy.cn,direct

# 设置CGO编译选项以解决sqlite3在Alpine上的编译问题
ENV CGO_CFLAGS="-D_LARGEFILE64_SOURCE"

# 生成 go.sum 并下载依赖
RUN go mod tidy && go mod download

# 构建应用
RUN go build -o media-manager App.go

# 运行阶段
FROM alpine:latest

WORKDIR /app

# 安装运行时依赖
RUN apk add --no-cache sqlite-libs ffmpeg

# 从构建阶段复制二进制文件
COPY --from=builder /app/media-manager .

# 创建必要的目录
RUN mkdir -p storage/thumbnails templates static

# 暴露端口
EXPOSE 8080

# 运行应用
CMD ["./media-manager"]
