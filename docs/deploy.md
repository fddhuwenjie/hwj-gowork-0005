# 部署说明

## 本地运行

### 环境要求
- Go 1.21 或更高版本（已在 1.26.5 验证）

### 启动服务

```bash
go run ./cmd/server
```

默认监听 `:8080`。

### 测试与检查

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 构建多架构二进制

支持 `linux/amd64` 和 `linux/arm64`：

```bash
# amd64
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/server-amd64 ./cmd/server

# arm64
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o bin/server-arm64 ./cmd/server
```

## Docker 部署

仓库已包含 `Dockerfile` 和 `benzhi.Dockerfile`（两者内容一致），构建脚本 `build_docker.sh` 与 `build_benzhi_docker.sh` 可用于构建镜像。具体构建及离线运行验收方式请参阅 `BENZHI_README.md`。

### 使用多架构构建

```bash
# 构建 amd64 镜像
./build_docker.sh

# 构建 arm64 镜像（使用 benzhi.Dockerfile）
./build_benzhi_docker.sh
```

运行容器：

```bash
docker run -p 8080:8080 opera-prop-repair:latest
```

无网络离线环境可使用已导出的镜像 tar 包加载后运行。
