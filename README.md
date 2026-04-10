# URL 短链接服务

一个高性能的 URL 短链接服务，提供 RESTful API 和 Web 管理界面。

## 功能特性

- **短链接生成**: 6位 Base62 编码，支持自定义过期时间和最大点击次数
- **重定向服务**: 302 重定向到原始 URL，自动记录访问统计
- **访问统计**: 总点击数、每日趋势、Referer TOP5、地理位置分布
- **防滥用**: 同一 IP 每分钟最多创建 10 个短链接
- **Web 管理**: 短链接列表、统计图表、批量删除

## 技术栈

- **后端**: Go + Gin 框架
- **数据库**: PostgreSQL
- **限流**: ulule/limiter
- **前端**: 原生 HTML/CSS/JS + Chart.js

## 快速开始

### 使用 Docker Compose

```bash
# 启动服务
docker-compose up -d

# 访问服务
open http://localhost:8080
```

### 本地开发

1. 安装依赖
```bash
go mod download
```

2. 启动 PostgreSQL
```bash
docker run -d \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=shortlink \
  -p 5432:5432 \
  postgres:15-alpine
```

3. 运行迁移
```bash
psql -h localhost -U postgres -d shortlink -f migrations/001_init.sql
```

4. 启动服务
```bash
go run cmd/main.go
```

## API 文档

### 创建短链接
```http
POST /api/shorten
Content-Type: application/json

{
  "url": "https://example.com/very/long/url",
  "expires_at": "2024-12-31T23:59:59Z",
  "max_clicks": 100
}
```

响应:
```json
{
  "code": "abc123",
  "short_url": "http://localhost:8080/abc123",
  "original_url": "https://example.com/very/long/url",
  "created_at": "2024-01-01T00:00:00Z",
  "expires_at": "2024-12-31T23:59:59Z",
  "max_clicks": 100
}
```

### 访问短链接
```http
GET /:code
```
返回 302 重定向到原始 URL

### 获取统计
```http
GET /api/stats/:code
```

响应:
```json
{
  "code": "abc123",
  "original_url": "https://example.com",
  "total_clicks": 150,
  "created_at": "2024-01-01T00:00:00Z",
  "is_active": true,
  "daily_trend": [
    {"date": "2024-01-01", "count": 10}
  ],
  "top_referers": [
    {"referer": "https://google.com", "count": 50}
  ],
  "geo_distribution": [
    {"country": "CN", "count": 100}
  ]
}
```

### 获取短链接列表
```http
GET /api/links?page=1&page_size=20
```

### 批量删除
```http
POST /api/links/delete
Content-Type: application/json

{
  "ids": [1, 2, 3]
}
```

## 环境变量

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| DATABASE_URL | postgres://postgres:postgres@localhost:5432/shortlink?sslmode=disable | 数据库连接字符串 |
| PORT | 8080 | 服务端口 |
| BASE_URL | http://localhost:8080 | 短链接基础 URL |

## 项目结构

```
.
├── cmd/
│   └── main.go              # 程序入口
├── internal/
│   ├── config/              # 配置管理
│   ├── handlers/            # HTTP 处理器
│   ├── middleware/          # 中间件
│   ├── models/              # 数据模型
│   ├── repository/          # 数据访问层
│   ├── service/             # 业务逻辑层
│   └── utils/               # 工具函数
├── web/
│   ├── static/              # 静态资源
│   └── templates/           # HTML 模板
├── migrations/              # 数据库迁移
├── docker-compose.yml
├── Dockerfile
└── README.md
```
