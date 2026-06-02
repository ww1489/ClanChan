# ClanChan

ClanChan 是一个仿百度贴吧的兴趣社区论坛后端项目。项目以 Go + Gin 构建 REST API，面向用户注册登录、创建和加入「吧」、发帖、回复、点赞、收藏以及吧内管理等场景。

当前仓库处于设计与初始化阶段，详细设计以 [docs/design.md](docs/design.md) 为准。后续实现阶段若有架构或业务规则变更，应先更新设计文档，再同步调整代码。

## 项目目标

- 提供贴吧类社区论坛后端 REST API，不包含前端。
- 采用模块化单体架构，按 Controller、Service、Repository 分层组织。
- 使用 MySQL 作为主存储，Redis 承担缓存、计数、会话辅助和短锁能力。
- 通过 JWT access token + refresh token 完成认证与会话续期。
- 支持本地日志文件与控制台双输出，便于开发、运维和日志采集。

## MVP 功能范围

| 模块 | 功能 |
| --- | --- |
| 用户 | 注册、登录、JWT、个人资料 |
| 吧 | 创建吧、吧资料、加入/退出、吧列表与搜索 |
| 帖子 | 发帖、删帖、最新/热门列表、详情 |
| 回复 | 楼层回复、楼中楼、删回复 |
| 互动 | 帖子/回复点赞、帖子收藏 |
| 权限 | 普通用户、吧主、小吧主预留、平台管理员 |

二期扩展包括私信、通知中心、图片/附件、全文搜索、举报审核、热榜推荐、用户等级和 WebSocket 实时消息等。

## 技术栈

| 类别 | 选型 |
| --- | --- |
| 语言 | Go 1.26.3 |
| Web 框架 | Gin |
| CLI | Cobra |
| 数据库 | MySQL 8 |
| 数据访问 | sqlx + 手写 SQL |
| 缓存 | Redis 7 / go-redis v9 |
| 配置 | YAML + 环境变量覆盖 |
| 鉴权 | JWT access token + refresh token |
| 密码 | bcrypt |
| 日志 | log/slog |
| 日志轮转 | lumberjack |
| 迁移 | golang-migrate |
| 测试 | testify + httptest |

## 架构概览

项目采用模块化单体，单一进程对外提供 HTTP 服务。核心依赖方向如下：

```text
cmd -> cli -> app -> api/v1 -> controller -> service -> repository -> model
                           -> middleware, utils
```

各层职责：

| 层级 | 职责 |
| --- | --- |
| Controller | 参数绑定与校验、调用 Service、封装 HTTP 响应 |
| Service | 业务逻辑、事务边界、权限校验、缓存读写 |
| Repository | MySQL / Redis 访问，不包含业务规则 |
| Middleware | 认证、日志、Recovery、限流、CORS、RequestID |

## 推荐目录结构

```text
.
├── cmd/tieba/                  # 程序入口，调用 internal/cli.Execute()
├── configs/                    # 配置样例
├── docs/                       # 设计文档与 API 文档
├── internal/
│   ├── api/v1/                 # /api/v1 路由注册
│   ├── app/                    # 启停、配置、基础设施初始化、依赖组装
│   ├── cli/                    # Cobra 命令
│   ├── controller/             # HTTP 层与 DTO
│   ├── middleware/             # 横切中间件
│   ├── model/                  # 数据表实体
│   ├── repository/             # SQL / Redis 持久化访问
│   ├── service/                # 业务服务
│   └── utils/                  # 响应、错误码、分页等业务工具
├── migrations/                 # golang-migrate SQL
├── scripts/                    # 构建、部署、辅助脚本
├── tests/                      # 集成测试，可选
├── go.mod
└── Makefile
```

## 配置与启动

设计约定使用 Cobra 作为统一命令入口，MVP 先提供 `server` 子命令：

```bash
go run ./cmd/tieba server --config=configs/config.yaml
./tieba server --config=configs/config.yaml --port=8080
./tieba --help
```

`--config` 默认值为 `configs/config.yaml`，`--port` 默认值为 `0`。当 `--port` 为 `0` 时使用配置文件端口，非 `0` 时覆盖配置文件端口。

配置文件结构参考：

```yaml
server:
  port: 8080
  mode: debug

mysql:
  user: "root"
  password: ""
  host: "127.0.0.1"
  port: "3306"
  db: "tieba"

redis:
  addr: "127.0.0.1"
  port: "6379"
  password: ""
  db: 0

jwt:
  secret: "change-me-in-production"
  access_expire: 30m
  refresh_expire: 168h
```

生产环境中的敏感配置，例如 `jwt.secret`、数据库密码和连接信息，应通过环境变量注入，不提交到仓库。

## API 概览

基础路径为 `/api/v1`，认证使用：

```text
Authorization: Bearer <access_token>
```

统一响应格式：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

核心接口分组：

| 分组 | 接口 |
| --- | --- |
| 认证 | `POST /auth/register`、`POST /auth/login`、`POST /auth/refresh`、`POST /auth/logout` |
| 用户 | `GET /users/me`、`PUT /users/me`、`GET /users/:id` |
| 吧 | `POST /bars`、`GET /bars`、`GET /bars/:id`、`POST /bars/:id/join`、`DELETE /bars/:id/join` |
| 帖子 | `POST /bars/:barId/posts`、`GET /bars/:barId/posts`、`GET /posts/:id`、`DELETE /posts/:id` |
| 互动 | `POST /posts/:id/like`、`DELETE /posts/:id/like`、`POST /posts/:id/favorite`、`DELETE /posts/:id/favorite` |
| 回复 | `GET /posts/:postId/replies`、`POST /posts/:postId/replies`、`DELETE /replies/:id`、`POST /replies/:id/like`、`DELETE /replies/:id/like` |
| 健康检查 | `GET /health` |

分页使用 query 参数 `page` 和 `page_size`，其中 `page` 从 1 开始，`page_size` 默认 20，最大 100。

## 核心业务规则

- 发帖前需要校验用户已加入目标吧。
- 创建吧时应在同一事务中创建吧记录和吧主成员关系。
- 回复楼层号仅顶级回复递增，楼中楼不占楼层。
- 帖子与回复采用软删除，删除时写入 `status`、`deleted_at` 和 `deleted_by`。
- 点赞和收藏依赖唯一索引防重复，重复操作返回成功但不重复计数。
- 浏览量允许最终一致，优先使用 Redis 计数后批量回写 MySQL。

## 日志与部署

日志设计为双输出：

- 控制台使用 `slog.TextHandler`，方便开发和人工运维查看。
- 文件使用 `slog.JSONHandler`，写入 `logs/tieba.log`，便于 Filebeat、Vector、Loki 或 ELK 采集。

部署形态以 VM / 物理机为主：

```text
[Nginx 可选] -> Gin 进程 -> MySQL
                         -> Redis
```

后续可扩展 Docker Compose，由 `app`、`mysql`、`redis` 三个服务组成。

## 开发约定

- 设计实现以 [docs/design.md](docs/design.md) 为准。
- Cobra 只负责命令组织、参数解析与帮助信息，不承载业务逻辑。
- DTO 统一放在 `internal/controller/dto/`，不要混入 `model`。
- Repository 只处理数据访问，不写业务规则。
- 业务错误码统一定义在 `internal/utils/errors.go`。
- `logs/`、本地配置和生产敏感信息不应提交到仓库。

## 许可证

本项目使用 Apache License 2.0，详见 [LICENSE](LICENSE)。
