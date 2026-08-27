# LinguaFlow 翻译与本地化服务交付平台

LinguaFlow 是一个面向翻译与本地化业务的 Go 后端服务，用于协调客户、译员、审校员与项目经理之间的多步骤交付流程。它支持项目下单、文档分派、翻译提交、质量审校、容量配额、审计、幂等与后台任务，具备登录/会话生命周期与基于角色的权限控制。

## 技术栈

- Go 1.26（`go.mod` 声明 `go 1.26`）
- 关系数据库：SQLite（纯 Go 驱动 `modernc.org/sqlite`，WAL 模式，外键与唯一约束，版本化 migration）
- 密码散列：`golang.org/x/crypto/bcrypt`
- HTTP：标准库 `net/http` + 自定义路由/中间件

## 目录结构

```text
cmd/server           服务入口、依赖装配与优雅关闭
internal/config      环境变量配置加载与校验
internal/domain      领域模型、状态机、值对象与领域错误
internal/auth        密码散列与可撤销会话 Token
internal/id          随机标识符生成
internal/apierror    HTTP 错误映射与稳定错误码
internal/repository  持久化接口定义
internal/storage/sqlite  SQLite 实现与版本化 migration
internal/service      业务用例（认证、项目、分派、审校、配额）
internal/audit        审计记录
internal/idempotency  幂等键生命周期
internal/worker       后台任务（重试、退避、永久失败、取消）
internal/httpapi      HTTP 处理器与 DTO
internal/middleware   认证、请求 ID、日志、恢复、幂等中间件
migrations            SQL 迁移文件（同时以 Go embed 内嵌）
```

## 环境要求

- Go 1.26 及以上工具链
- 无需外部数据库（SQLite 文件由服务在启动时按 `LINGUAFLOW_DB_PATH` 初始化）
- 可选：Docker（用于容器化运行）

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `LINGUAFLOW_ADDR` | `:8080` | HTTP 监听地址 |
| `LINGUAFLOW_DB_PATH` | `./data/linguaflow.db` | SQLite 数据库文件路径 |
| `LINGUAFLOW_TOKEN_TTL` | `24h` | 会话 Token 有效期 |
| `LINGUAFLOW_WORKER_INTERVAL` | `5s` | 后台任务轮询间隔 |
| `LINGUAFLOW_LOG_LEVEL` | `info` | 日志级别 |

## 构建与运行

```bash
go build ./...
go run ./cmd/server
```

## 测试

```bash
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
```

## 主要 HTTP 接口

- `POST /api/v1/auth/register`、`POST /api/v1/auth/login`、`POST /api/v1/auth/logout`、`GET /api/v1/auth/me`
- `POST /api/v1/projects`、`GET /api/v1/projects`、`GET /api/v1/projects/{id}`、`POST /api/v1/projects/{id}/submit`
- `POST /api/v1/assignments`、`GET /api/v1/assignments`、`POST /api/v1/assignments/{id}/claim`、`POST /api/v1/assignments/{id}/translate`、`POST /api/v1/assignments/{id}/review`
- `GET /health`（存活）、`GET /ready`（就绪，校验数据库依赖）

## Docker

```bash
docker build -f Dockerfile -t linguaflow .
docker run -p 8080:8080 linguaflow
```

容器启动后 `GET /health` 与 `GET /ready` 应分别返回 200。
