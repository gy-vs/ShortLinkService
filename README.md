# RESTful 短链接服务

基于 Go Gin + PostgreSQL 的高性能 URL 短链接服务，提供 RESTful API 创建/查询/管理短链接，支持访问统计、过期策略、防滥用限流及 Web 管理界面。

---

## How to Run

```bash
docker compose up --build -d
```

## Services

| 服务 | 端口 | 说明 |
|------|------|------|
| API Server | 8080 | 短链接 API + Web 管理 |
| PostgreSQL | 5432 | 数据库 |

访问地址：http://localhost:8080

## 技术栈

- **后端**: Go 1.21 + Gin
- **数据库**: PostgreSQL 16
- **容器化**: Docker + Docker Compose

## API 概览

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/shorten | 创建短链接 |
| GET | /:code | 302 重定向 |
| GET | /api/stats/:code | 访问统计 |
