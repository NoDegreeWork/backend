# Console API

一个基于Gin框架的Go语言API服务，使用MongoDB作为数据存储。

## 目录结构

```
.
├── cmd/                  # 应用程序入口
│   └── api/             # API服务入口
│       └── main.go      # 主程序
├── internal/            # 私有应用和库代码
│   ├── api/             # API相关代码
│   │   ├── handlers/    # HTTP请求处理器
│   │   ├── middleware/  # 中间件组件
│   │   └── routes/      # 路由定义
│   ├── config/          # 应用配置
│   ├── models/          # 数据模型
│   ├── repositories/    # 数据访问接口和实现
│   └── services/        # 业务逻辑服务
├── pkg/                 # 可被外部应用使用的库代码
├── configs/             # 配置文件
├── test/                # 测试代码
├── Dockerfile           # Docker构建文件
├── docker-compose.yml   # Docker Compose配置
└── Makefile             # 构建和运行命令
```

## 技术栈

- Go 1.24.3
- Gin Web框架
- MongoDB
- Docker & Docker Compose

## 开发环境设置

### 前提条件

- Go 1.24.3或更高版本
- Docker和Docker Compose
- Make (可选)

### 本地运行

1. 克隆仓库

```bash
git clone https://github.com/ai-workers-army/template/backdend-api-gin.git
cd console
```

2. 安装依赖

```bash
go mod download
```

3. 运行测试

```bash
go test ./...
```

4. 构建和运行

```bash
go build -o console ./cmd/api
./console
```

### 使用Docker

1. 构建Docker镜像

```bash
docker-compose build
```

2. 启动服务

```bash
docker-compose up -d
```

3. 查看日志

```bash
docker-compose logs -f
```

4. 停止服务

```bash
docker-compose down
```

### 使用Makefile

项目提供了Makefile来简化常见操作：

```bash
# 构建项目
make build

# 运行测试
make test

# 本地运行
make run

# 使用Docker构建
make docker-build

# 使用Docker运行
make docker-run

# 停止Docker容器
make docker-stop

# 在Docker中运行测试
make docker-test
```

## API端点

- `GET /health` - 健康检查
- `GET /api/v1/health` - API v1健康检查
- `GET /api/v1/examples` - 获取examples列表
- `POST /api/v1/examples` - 创建example数据

## 环境变量

| 变量名 | 描述 | 默认值 |
|--------|------|--------|
| PORT | 服务器端口 | 8080 |
| GIN_MODE | Gin运行模式 | release |
| SERVER_TIMEOUT | 服务器超时（秒） | 30 |
| DATABASE_URI | MongoDB连接URI | mongodb://localhost:27017 |
| DB | MongoDB数据库名 | console |
| DATABASE_TIMEOUT | MongoDB连接超时（秒） | 10 |