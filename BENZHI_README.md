# 本质评测环境说明

## 项目

- 项目编号：`hwj-gowork-0005`
- 项目名称：戏曲道具修护流转服务
- 项目说明：戏曲道具修护流转服务，采用标准库 HTTP JSON 接口和内存存储的中等偏下 Go 项目

## 固定环境

- Go toolchain：`go1.26.5`
- go.mod language version：`go 1.21`
- GOTOOLCHAIN：`local`
- 支持平台：`linux/amd64`、`linux/arm64`
- Docker 基础镜像：`golang:1.26.5-bookworm`
- Docker manifest：`golang@sha256:53eeac89074db483fdf0ab3be1df32bf6e47562263d2d0d6baa7f26acb4957dd`

## 构建

```bash
./build_benzhi_docker.sh hwj-gowork-0005:benzhi-amd64 linux/amd64
./build_benzhi_docker.sh hwj-gowork-0005:benzhi-arm64 linux/arm64
```

## 运行

```bash
docker run --rm -it --network none hwj-gowork-0005:benzhi-amd64 bash
```

## 容器内验证

```bash
go version
go env GOTOOLCHAIN GOPROXY GOMODCACHE GOCACHE
go test ./...
go vet ./...
go build ./...
```

---

# 项目 README 同步内容

# 戏曲道具修护流转服务

一个使用 Go 标准库实现的内存级 HTTP JSON 服务，用于管理戏曲道具的登记、借用、归还验收、修护工单及不可用道具查询。

## 功能特性

- 道具登记
- 演出借用
- 归还验收（可选择损坏情况，损坏自动转待修并生成修护工单）
- 创建修护工单
- 记录修护进度（工单状态按待处理 → 修护中 → 已完成顺序流转）
- 查询当前不可用道具
- 业务规则强制：
  - 借用中的道具不能送修
  - 存在未完成修护工单的道具不能再次借出
  - 归还验收可将损坏道具直接转入待修状态
  - 工单只能按顺序流转，不可跳跃或倒退

## 项目结构

```
.
├── cmd/
│   └── server/
│       └── main.go            # 服务入口
├── internal/
│   ├── model/                # 领域模型定义
│   ├── store/                # 内存存储层
│   ├── service/              # 业务逻辑层
│   ├── handler/              # HTTP 处理与路由
│   └── service/
│       └── service_test.go   # 业务逻辑测试
├── docs/
│   ├── api.md                # 接口文档
│   └── deploy.md             # 部署说明
├── go.mod
└── README.md
```

## 快速开始

### 运行服务

```bash
go run ./cmd/server
```

服务默认监听 `:8080` 端口。

### 运行测试

```bash
go test ./...
go test -race ./...
go vet ./...
go build ./...
```

## 接口概览

| 方法 | 路径                      | 描述                   |
|------|---------------------------|------------------------|
| POST | /props                    | 登记道具               |
| POST | /borrows                  | 演出借用               |
| POST | /returns                  | 归还验收               |
| POST | /repairs                  | 创建修护工单           |
| PUT  | /repairs/{id}             | 更新修护工单状态       |
| GET  | /props/unavailable        | 查询当前不可用道具     |

详细请求/响应格式请参阅 [docs/api.md](docs/api.md)。

## 部署

部署到 Linux 服务器可直接编译二进制并运行，也可使用 Docker。构建多架构镜像参见 [docs/deploy.md](docs/deploy.md)。
