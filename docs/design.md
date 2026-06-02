# ClanChan 后端设计文档

> 版本：v0.7  
> 更新日期：2026-06-02  
> 模块：`clanchan`（Go 1.26.3）

---

## 1. 文档说明

本文档描述贴吧类社区论坛后端的整体设计方案，涵盖业务边界、技术选型、架构、数据模型、接口约定、日志与部署等。实现阶段以本文档为准；若有变更，先更新文档再改代码。

### 1.1 已确认的技术决策

| 决策项   | 选型            | 说明                                              |
| -------- | --------------- | ------------------------------------------------- |
| Web 框架 | Gin             | HTTP API                                          |
| 数据库   | MySQL 8         | 主存储                                            |
| 缓存     | Redis 7         | 缓存、计数、会话辅助                              |
| CLI      | Cobra           | `go run ./cmd/clanchan server --config=configs/config.yaml` |
| 配置     | Viper + YAML + 环境变量 | 生产环境敏感配置通过环境变量覆盖          |
| 日志     | `log/slog`      | 控制台文本 + 文件 JSON                            |
| 日志轮转 | lumberjack      | 按大小/个数/天数保留文件                          |
| ORM      | sqlx            | 轻量 SQL wrapper，手写 SQL + struct 映射          |
| 部署形态 | VM / 物理机为主 | 日志写本地文件并采集；控制台供人读                |

---

## 2. 项目目标

### 2.1 产品定位

仿百度贴吧的**兴趣社区论坛**：用户创建或加入「吧」，在吧内发帖、回复、点赞、收藏；吧主具备吧内管理能力。

### 2.2 MVP 功能范围

| 模块 | 功能                                                        |
| ---- | ----------------------------------------------------------- |
| 用户 | 注册、登录、JWT（access + refresh）、个人资料               |
| 吧   | 创建吧、吧资料、加入/退出、吧列表与搜索                     |
| 帖子 | 发帖、删帖（作者/吧主/平台管理员）、列表（最新/热门）、详情 |
| 回复 | 楼层回复、楼中楼、删回复                                    |
| 互动 | 帖子/回复点赞、帖子收藏                                     |
| 权限 | 普通用户、吧主、小吧主（预留）、平台管理员                  |

### 2.3 二期扩展（不在 MVP）

- 私信、通知中心、@ 提醒  
- 图片/附件（对象存储）  
- 全文搜索（Elasticsearch / Meilisearch）  
- 举报、封禁、敏感词、审核队列  
- 热榜推荐、签到、用户等级  
- WebSocket 实时消息  

### 2.4 默认假设

- 仅提供 **REST API**，不包含前端。  
- 发帖需**已加入该吧**（可在实现前调整）。  
- 图片上传不在 MVP；正文存储 Markdown 原文。后端负责长度、空内容、危险链接等输入校验；Markdown 渲染与 HTML XSS 清洗由渲染方负责。若后端后续提供 HTML 预览接口，必须使用 allowlist sanitizer 后再返回。  
- 单机部署，不做分库分表。  

---

## 3. 系统架构

### 3.1 总体架构

采用**模块化单体**：单一进程对外提供 HTTP 服务，按职责分层，依赖方向为 Controller → Service → Repository。

```
                    ┌─────────────┐
                    │   Client    │
                    └──────┬──────┘
                           │ HTTP
                    ┌──────▼──────┐
                    │ Gin Router  │
                    │ Middleware  │
                    └──────┬──────┘
         ┌─────────────────┼─────────────────┐
         │                 │                 │
    ┌────▼────┐      ┌─────▼─────┐     ┌─────▼─────┐
    │  User   │      │   Bar     │     │   Post    │
    │ Service │      │  Service  │     │  Service  │
    └────┬────┘      └─────┬─────┘     └─────┬─────┘
         │                 │                 │
         └─────────────────┼─────────────────┘
                           │
              ┌────────────┴────────────┐
              │                         │
        ┌─────▼─────┐             ┌─────▼─────┐
        │   MySQL   │             │   Redis   │
        └───────────┘             └───────────┘
```

### 3.2 分层职责

| 层级       | 职责                                         |
| ---------- | -------------------------------------------- |
| Controller | 参数绑定与校验、调用 Service、封装 HTTP 响应 |
| Service    | 业务逻辑、事务边界、权限校验、缓存读写       |
| Repository | 数据库/Redis 访问，不含业务规则              |
| Middleware | 认证、日志、Recovery、限流、CORS、RequestID  |

### 3.3 命令入口设计

- **Cobra**：作为统一命令入口，保持单一二进制 `clanchan`。MVP 先实现 `server` 子命令，后续可平滑增加 `migrate`、`seed`、`worker` 等运维命令。  
- **职责边界**：Cobra 代码放在 `cmd/clanchan`，只负责命令组织、参数解析与帮助信息；配置加载、服务启动、迁移执行等逻辑仍放在 `internal/app` 或专门模块中，避免把业务逻辑写进 command handler。  
- **DDD 完整分层**：MVP 不引入，避免样板过多；按职责分层并用文件名区分领域已足够。  

---

## 4. 技术选型

| 类别         | 选型                | 说明                                                    |
| ------------ | ------------------- | ------------------------------------------------------- |
| 语言         | Go 1.26.3           | 仓库 `go.mod` 版本                                      |
| Web          | Gin                 | 路由与中间件                                            |
| MySQL 驱动   | go-sql-driver/mysql | 配合 sqlx，DSN 由分字段拼接                             |
| Redis        | go-redis/v9         | 客户端                                                  |
| 配置         | Viper + YAML + 环境变量 | Viper 统一处理默认值、YAML 文件与环境变量覆盖      |
| 启动参数     | Cobra flags         | `--config`、`--port`（可选覆盖）                        |
| 优雅退出/重启 | fvbock/endless     | Unix-like 平台使用 `SIGHUP` 热重启，`SIGINT`/`SIGTERM` 优雅停止；Windows 使用标准库 graceful shutdown fallback |
| 日志         | slog                | 见第 7 章                                               |
| 日志文件轮转 | lumberjack          | 见第 7 章                                               |
| 鉴权         | JWT                 | access 短期 + refresh 长期；refresh 可存 Redis 便于吊销 |
| 主键 ID      | Snowflake BIGINT    | 与表结构中的 `BIGINT PK` 保持一致；若改用 ULID，需统一改为 `CHAR(26)` |
| 密码         | bcrypt              | 禁止明文存储                                            |
| DB 迁移      | golang-migrate      | SQL 版本管理，后续接入 `make migrate` 或 Cobra `migrate` 子命令 |
| API 文档     | Swagger（swag）     | 可选扩展                                                |
| 测试         | testing + httptest  | 单测与接口测试；需要断言库时再引入 testify              |

---

## 5. 项目结构

### 5.1 依赖方向

```
cmd → app → api/v1 → controller → service → repository → model
              ↘ middleware, utils, pkg
```

### 5.2 根目录约定

| 目录          | 用途           | 说明                                           |
| ------------- | -------------- | ---------------------------------------------- |
| `cmd/clanchan/` | 程序入口     | `main`、Cobra root command、子命令        |
| `internal/`   | 私有代码       | 外部项目无法 import（Go 强制）                 |
| `pkg/`        | 可复用组件     | JWT、雪花 ID 等技术组件                        |
| `configs/`    | 配置样例       | 非 `config/`，避免与 `internal/config` 混淆    |
| `migrations/` | SQL 迁移       | golang-migrate                                 |
| `docs/`       | 设计、API 文档 |                                                |
| `api/`        | 可选           | OpenAPI/Swagger YAML                           |
| `scripts/`    | 可选           | 构建、部署脚本                                 |

### 5.3 推荐目录树

```
clanchan/
├── cmd/
│   └── clanchan/
│       ├── main.go                      # 进程入口
│       ├── root.go                      # Cobra root command、全局 flags
│       └── server.go                    # server 子命令，调用 app.Start()
├── configs/
│   ├── config.example.yaml
│   ├── config.dev.yaml                  # 本地开发
│   └── config.prod.yaml                 # 生产样例
├── docs/
│   └── design.md
├── internal/
│   ├── api/
│   │   └── v1/
│   │       └── routes.go                # 注册 /api/v1 路由（不写业务逻辑）
│   ├── app/
│   │   └── bootstrap.go                 # 初始化基础设施、构造 Service、挂中间件、Run
│   ├── config/
│   │   ├── config.go                    # 配置结构体、Viper 加载、环境变量覆盖
│   │   └── runtime_config.go            # 运行期依赖承载结构
│   ├── infra/
│   │   ├── logger/
│   │   │   ├── logger.go                # slog 双输出初始化
│   │   │   └── multi.go                 # 双路转发实现
│   │   ├── mysql/
│   │   │   └── mysql.go                 # MySQL 连接池初始化
│   │   └── redis/
│   │       └── redis.go                 # Redis 客户端初始化
│   ├── controller/                      # HTTP 层（等同 MVC 的 Controller）
│   │   ├── dto/                          # 请求/响应结构体
│   │   ├── auth_controller.go
│   │   ├── user_controller.go
│   │   ├── bar_controller.go
│   │   ├── post_controller.go
│   │   └── reply_controller.go
│   ├── service/
│   │   ├── user_service.go
│   │   ├── bar_service.go
│   │   ├── post_service.go
│   │   ├── reply_service.go
│   │   └── interaction_service.go       # 点赞、收藏
│   ├── repository/
│   │   ├── user_repo.go
│   │   ├── bar_repo.go
│   │   ├── post_repo.go
│   │   ├── reply_repo.go
│   │   └── redis/                       # 贴吧扩展：缓存、锁、计数
│   │       ├── cache_post.go
│   │       └── lock_reply.go
│   ├── model/
│   │   ├── user.go
│   │   ├── bar.go
│   │   ├── post.go
│   │   └── reply.go
│   ├── middleware/
│   │   ├── auth/
│   │   │   └── auth.go                  # HTTP JWT 鉴权中间件
│   │   ├── cors/
│   │   │   └── cors.go
│   │   ├── logging/
│   │   │   └── logging.go               # 访问日志
│   │   ├── recovery/
│   │   │   └── recovery.go
│   │   └── requestid/
│   │       └── request_id.go
│   └── utils/                           # 业务级工具（非框架基础设施）
│       ├── response.go                  # 统一 JSON 响应
│       ├── errors.go                    # 业务错误码
│       └── pagination.go
├── migrations/                          # golang-migrate SQL
├── pkg/                                 # 可复用技术组件
│   ├── jwt/
│   │   ├── jwt.go                       # access/refresh token 生成、解析、刷新
│   │   └── jwt_test.go
│   └── snowflake/
│       ├── snowflake.go                 # 雪花 ID 生成器
│       └── snowflake_test.go
├── scripts/                             # 部署、辅助脚本
├── tests/                               # 集成测试（可选）
├── logs/                                # .gitignore
├── go.mod
└── Makefile
```

### 5.4 各层职责与依赖注入

| 路径                        | 职责           | 示例                                                         |
| --------------------------- | -------------- | ------------------------------------------------------------ |
| `cmd/clanchan/*`            | 命令入口       | main、Cobra root command、子命令、flags；不写业务逻辑        |
| `internal/app/bootstrap.go` | 启停与组装     | 调用配置与基础设施初始化 → 构造 RuntimeConfig → 传入 `v1.SetupRoutes(r, runtimeConfig)` |
| `internal/config/`          | 配置与运行上下文 | Viper 默认值、YAML 解析、环境变量覆盖、RuntimeConfig         |
| `internal/infra/logger/`    | 日志基础设施   | slog 控制台/文件双输出、日志轮转                             |
| `internal/infra/mysql/`     | MySQL 基础设施 | DSN 构造、sqlx 连接池初始化、Ping                            |
| `internal/infra/redis/`     | Redis 基础设施 | go-redis 客户端初始化、连接池、Ping                          |
| `internal/api/v1/routes.go` | 路由表         | `router.GET("/health", healthController.Check)`              |
| `internal/controller/*`     | HTTP           | 绑定参数、调 Service、返回 `utils.JSON`                      |
| `internal/service/*`        | 业务           | 事务、权限、调用多个 Repo                                    |
| `internal/repository/*`     | 持久化         | SQL / Redis，不含业务规则                                    |
| `internal/model/*`          | 表实体         | 与 MySQL 表字段对应                                          |
| `internal/middleware/*`     | 横切           | HTTP 鉴权、Recovery、访问日志、CORS、Request ID              |
| `internal/utils/*`          | 业务工具       | 响应封装、错误码、分页                                       |
| `pkg/jwt/*`                 | JWT 组件       | access/refresh 生成、解析、类型校验、刷新                    |
| `pkg/snowflake/*`           | ID 组件        | 雪花算法 ID 生成、拆解                                       |

**依赖方向：**

```text
cmd → app → api/v1 → controller → service → repository → model
      ↘ middleware, utils, pkg
```

**DTO：** 请求/响应结构体统一放在 `controller/dto/` 子包下，不入 `model`。

**领域变多后：** 可将 `user_controller.go` 升级为 `controller/user/controller.go`，无需改分层思想。

## 6. 配置与启动

### 6.1 命令与启动参数（Cobra）

| 命令/参数  | 默认值                | 说明                                     |
| ---------- | --------------------- | ---------------------------------------- |
| `server`   |                       | 启动 HTTP 服务                           |
| `--config` | `configs/config.yaml` | 配置文件路径                             |
| `--port`   | `0`                   | 为 0 时使用配置文件中的端口；非 0 则覆盖 |

启动示例：

```bash
go run ./cmd/clanchan server --config=configs/config.yaml
./clanchan server --config=configs/config.yaml --port=8080
./clanchan --help
```

运行时信号约定：

| 信号 | 行为 |
| ---- | ---- |
| `SIGHUP` | 基于 `github.com/fvbock/endless` fork 新进程，旧进程停止接收新连接并等待存量请求完成 |
| `SIGINT` / `SIGTERM` | 优雅停止 HTTP 服务，停止接收新连接并等待正在处理的请求完成 |
| `SIGUSR2` | endless hammer time，强制结束仍未退出的旧进程 |

`server.shutdown_timeout` 同时作为 endless 的 `DefaultHammerTime`，用于限制旧进程在热重启/停止时等待存量连接的最长时间。由于 Windows 缺少 endless 所依赖的 Unix 信号语义，Windows 构建保留标准库 `http.Server.Shutdown` 作为开发环境 fallback。

### 6.2 配置文件结构

```yaml
server:
  port: 8080
  mode: debug          # debug | release

cors:
  allowed_origins:
    - "*"
  max_age: 86400

mysql:
  user: "root"
  password: ""
  host: "127.0.0.1"
  port: "3306"
  db: "clanchan"
  max_open: 100
  max_idle: 10
  conn_max_lifetime: 1h

redis:
  addr: "127.0.0.1"
  port: "6379"
  password: ""
  db: 0
  pool_size: 10
  min_idle_conns: 5

jwt:
  secret: "change-me-in-production"
  issuer: "clanchan"
  access_expire: 30m
  refresh_expire: 168h

log:
  level: info                    # debug | info | warn | error
  console:
    enabled: true
  file:
    enabled: true
    path: logs/clanchan.log
    max_size_mb: 100
    max_backups: 30
    max_age_days: 30
    compress: true
```

配置由 Viper 按“默认值 → YAML 文件 → 环境变量”的优先级加载。环境变量统一使用 `CLANCHAN_` 前缀，嵌套 key 用下划线连接，例如 `jwt.secret` 对应 `CLANCHAN_JWT_SECRET`，`mysql.max_open` 对应 `CLANCHAN_MYSQL_MAX_OPEN`。

敏感配置（`jwt.secret`、数据库密码）生产环境通过环境变量注入，不提交仓库。

---

## 7. 日志设计

### 7.1 设计目标

| 输出目标         | 格式                           | 用途                                    |
| ---------------- | ------------------------------ | --------------------------------------- |
| 控制台（stdout） | **文本**（`slog.TextHandler`） | 开发/运维直接阅读，非 JSON              |
| 日志文件         | **JSON**（`slog.JSONHandler`） | 单行结构化，便于 Filebeat/Vector 等采集 |

两条链路共享同一日志级别与字段 key；格式不同，通过自定义 `multiHandler` 同时写入两个 Handler（**禁止**对同一 Writer 使用 `io.MultiWriter` 混用两种格式）。

### 7.2 文件轮转与保留策略

使用 `gopkg.in/natefinch/lumberjack.v2` 作为 JSON 日志的底层 `io.Writer`：

| 配置项         | 默认值           | 含义                         |
| -------------- | ---------------- | ---------------------------- |
| `path`         | `logs/clanchan.log` | 当前写入文件              |
| `max_size_mb`  | 100              | 单文件超过该大小（MB）则轮转 |
| `max_backups`  | 30               | 最多保留的历史文件个数       |
| `max_age_days` | 30               | 超过该天数的文件删除         |
| `compress`     | true             | 轮转后的历史文件 gzip 压缩   |

上述为 Go 生态常见策略，兼顾磁盘占用与问题追溯窗口。

### 7.3 控制台格式

- Handler：`slog.NewTextHandler(os.Stdout, opts)`  
- 时间格式：`2006-01-02 15:04:05`（通过 `ReplaceAttr` 统一）  
- 示例：

```text
time=2026-05-19 15:04:05 level=INFO msg=request request_id=abc method=GET path=/api/v1/bars/1/posts status=200 latency_ms=12
```

### 7.4 实现要点

```
internal/infra/logger/
├── logger.go          # New(cfg) *slog.Logger；slog.SetDefault
└── multi.go           # multiHandler：Enabled/Handle/WithAttrs/WithGroup 双路转发
```

初始化顺序（由 `internal/app/bootstrap.go` 调用）：

1. `config.Load(configPath, portOverride)` 解析配置并应用 `--port` 覆盖  
2. 解析 `log.level`  
3. `file.enabled` → lumberjack + `JSONHandler`  
4. `console.enabled` → `TextHandler` → stdout  
5. 合并为 `multiHandler`（仅启用一路时退化为单 Handler）  
6. `slog.SetDefault(logger)`  

Gin 访问日志中间件使用 `slog.Default()`，保证 request 日志进入双输出。

### 7.5 统一日志字段

| 字段         | 说明                          |
| ------------ | ----------------------------- |
| `request_id` | 每个请求唯一 ID（中间件生成） |
| `method`     | HTTP 方法                     |
| `path`       | 请求路径                      |
| `status`     | HTTP 状态码                   |
| `latency_ms` | 耗时（毫秒）                  |
| `user_id`    | 已登录用户 ID（可选）         |
| `client_ip`  | 客户端 IP（可选）             |
| `error`      | 错误信息（可选）              |

### 7.6 日志采集与运维

- **采集**：由运维侧 tail `logs/clanchan.log`（及 `.gz` 历史）至 ELK / Loki / 云日志等；应用不内置采集 agent。  
- **控制台**：仅用于人机查看，通常不进入采集管道。  
- **目录**：`logs/` 加入 `.gitignore`；进程需对目录有写权限。  
- **监控**：关注磁盘使用率；依赖 `max_backups`、`max_age_days`、`compress` 控制增长。  

### 7.7 二期可选

- 独立 `logs/clanchan-error.log`，仅记录 `level >= WARN`  
- K8s 部署时增加「仅 stdout」模式（与当前 VM 写文件模式二选一或并存）  

---

## 8. 领域模型与数据库设计

### 8.1 ER 关系（概念）

```
User ──< BarMember >── Bar
User ──< Post >── Bar
Post ──< Reply
User ──< Like >── Post / Reply
User ──< Favorite >── Post
```

### 8.2 表结构

#### users

| 字段          | 类型               | 说明          |
| ------------- | ------------------ | ------------- |
| id            | BIGINT PK          | Snowflake ID  |
| username      | VARCHAR(32) UNIQUE | 登录名        |
| nickname      | VARCHAR(64)        | 昵称          |
| password_hash | VARCHAR(255)       | bcrypt        |
| avatar_url    | VARCHAR(512)       | 头像 URL      |
| status        | TINYINT            | 0 正常 1 封禁 |
| role          | TINYINT            | 0 普通用户 9 平台管理员 |
| created_at    | DATETIME           |               |
| updated_at    | DATETIME           |               |

#### bars

| 字段         | 类型               | 说明                 |
| ------------ | ------------------ | -------------------- |
| id           | BIGINT PK          |                      |
| name         | VARCHAR(64) UNIQUE | 吧标识（英文/拼音）  |
| title        | VARCHAR(128)       | 展示名称             |
| description  | TEXT               | 简介                 |
| avatar_url   | VARCHAR(512)       |                      |
| owner_id     | BIGINT             | 吧主 user_id         |
| member_count | INT                | 成员数，退出/加入时事务内维护 |
| post_count   | INT                | 历史发帖数，软删除不递减 |
| status       | TINYINT            | 0 正常 1 隐藏 2 关闭 |
| created_at   | DATETIME           |                      |
| updated_at   | DATETIME           |                      |

#### bar_members

| 字段                    | 类型      | 说明                   |
| ----------------------- | --------- | ---------------------- |
| id                      | BIGINT PK |                        |
| bar_id                  | BIGINT    |                        |
| user_id                 | BIGINT    |                        |
| role                    | TINYINT   | 0 成员 1 吧主 2 小吧主 |
| joined_at               | DATETIME  |                        |
| UNIQUE(bar_id, user_id) |           |                        |

#### posts

| 字段          | 类型         | 说明                            |
| ------------- | ------------ | ------------------------------- |
| id            | BIGINT PK    |                                 |
| bar_id        | BIGINT       | 索引                            |
| user_id       | BIGINT       |                                 |
| title         | VARCHAR(256) |                                 |
| content       | MEDIUMTEXT   | 正文（Markdown，前端渲染）      |
| view_count    | INT          |                                 |
| reply_count   | INT          | 总回复数（含楼中楼），软删除不递减 |
| floor_count   | INT          | 顶级回复楼层计数，不含楼中楼    |
| like_count    | INT          |                                 |
| is_top        | TINYINT      | 置顶                            |
| is_essence    | TINYINT      | 加精                            |
| status        | TINYINT      | 0 正常 1 用户删 2 吧主删 3 审核 4 平台删 |
| deleted_at    | DATETIME     | 删除时间，未删除为 NULL         |
| deleted_by    | BIGINT       | 删除操作者 user_id，未删除为 NULL |
| last_reply_at | DATETIME     | 列表排序                        |
| created_at    | DATETIME     |                                 |
| updated_at    | DATETIME     |                                 |

#### replies

| 字段       | 类型      | 说明                       |
| ---------- | --------- | -------------------------- |
| id         | BIGINT PK |                            |
| post_id    | BIGINT    | 索引                       |
| user_id    | BIGINT    |                            |
| parent_id  | BIGINT    | 0=回复帖；非 0=楼中楼，指向顶级回复 |
| floor      | INT       | 楼层号（仅顶级回复）       |
| content    | TEXT      | 正文（Markdown，前端渲染） |
| like_count | INT       |                            |
| status     | TINYINT   | 0 正常 1 用户删 2 吧主删 3 平台删 |
| deleted_at | DATETIME  | 删除时间，未删除为 NULL    |
| deleted_by | BIGINT    | 删除操作者 user_id，未删除为 NULL |
| created_at | DATETIME  |                            |

#### likes

| 字段                                    | 类型      | 说明          |
| --------------------------------------- | --------- | ------------- |
| id                                      | BIGINT PK |               |
| user_id                                 | BIGINT    |               |
| target_type                             | TINYINT   | 1 帖子 2 回复 |
| target_id                               | BIGINT    |               |
| created_at                              | DATETIME  |               |
| UNIQUE(user_id, target_type, target_id) |           |               |

#### favorites

| 字段                     | 类型      | 说明 |
| ------------------------ | --------- | ---- |
| id                       | BIGINT PK |      |
| user_id                  | BIGINT    |      |
| post_id                  | BIGINT    |      |
| created_at               | DATETIME  |      |
| UNIQUE(user_id, post_id) |           |      |

### 8.3 索引建议

- `posts(bar_id, status, last_reply_at DESC)` — 吧内帖子列表（按最后回复）  
- `posts(bar_id, status, created_at DESC)` — 最新帖  
- `replies(post_id, parent_id, floor)` — 顶级楼层与楼中楼列表  
- `bar_members(bar_id, user_id)` — 成员关系唯一约束与权限校验  
- `bar_members(user_id, joined_at DESC)` — 用户加入的吧列表  
- `favorites(user_id, created_at DESC)` — 用户收藏列表  
- `bars(name)` — 按吧名查询  

---

## 9. Redis 使用设计

| 用途          | Key 模式                      | 策略                                 |
| ------------- | ----------------------------- | ------------------------------------ |
| Refresh Token | `auth:refresh:{userId}:{jti}` | TTL = refresh 过期时间；logout 删除  |
| 登录限流      | `ratelimit:login:{ip}`        | 滑动窗口，防暴力破解                 |
| 帖子详情缓存  | `post:detail:{id}`            | Cache-Aside；写/删帖时失效           |
| 吧信息缓存    | `bar:info:{id}`               | 同上                                 |
| 吧内热帖 ZSet | `bar:hot:{barId}`             | score 为热度分；发帖/回复/点赞时更新 |
| 浏览量缓冲    | `post:view:{id}`              | INCR；定时或阈值刷回 MySQL           |
| 回复楼层锁    | `lock:reply:{postId}`         | 发回复时短锁，配合 DB 事务分配 floor |

热度分（示例，可调参）：

```
score = like_count * 3 + reply_count * 2 + view_count * 0.1 - hours_since_post * 0.5
```

---

## 10. API 设计

### 10.1 约定

- 基础路径：`/api/v1`  
- 认证：`Authorization: Bearer <access_token>`  
- 统一响应：

```json
{
  "code": 0,
  "message": "ok",
  "data": {}
}
```

- 错误码：按领域使用数字段，`1xxxx` 通用、`2xxxx` 用户、`3xxxx` 吧、`4xxxx` 帖子、`5xxxx` 回复  
- 分页：query `page`（从 1 开始）、`page_size`（默认 20，最大 100）  

**常用错误码：**

| 错误码  | HTTP 状态码 | 说明                |
| ------- | ----------- | ------------------- |
| `10001` | 401         | 未登录或 token 无效 |
| `10002` | 401         | access token 过期   |
| `10003` | 403         | 无操作权限          |
| `10004` | 422         | 必填字段缺失        |
| `10005` | 422         | 字段格式错误        |
| `10006` | 500         | 服务器内部错误      |
| `20001` | 409         | 用户名已被注册      |
| `20002` | 401         | 密码错误            |
| `20003` | 403         | 用户已被封禁        |
| `20004` | 404         | 用户不存在          |
| `30001` | 409         | 吧名已被占用        |
| `30002` | 404         | 吧不存在            |
| `30003` | 403         | 非该吧成员          |
| `30004` | 409         | 已加入该吧          |
| `40001` | 404         | 帖子不存在          |
| `40002` | 410         | 帖子已删除          |
| `50001` | 404         | 回复不存在          |

实现时在 `internal/utils/errors.go` 中定义错误码常量，通过统一响应工具构造错误响应。  

### 10.2 接口列表

#### 认证

| 方法 | 路径             | 说明                 |
| ---- | ---------------- | -------------------- |
| POST | `/auth/register` | 注册                 |
| POST | `/auth/login`    | 登录                 |
| POST | `/auth/refresh`  | 刷新 access          |
| POST | `/auth/logout`   | 注销（吊销 refresh） |

#### 用户

| 方法 | 路径         | 说明     |
| ---- | ------------ | -------- |
| GET  | `/users/me`  | 当前用户 |
| PUT  | `/users/me`  | 更新资料 |
| GET  | `/users/:id` | 公开资料 |

#### 吧

| 方法   | 路径                | 说明                 |
| ------ | ------------------- | -------------------- |
| POST   | `/bars`             | 创建吧               |
| GET    | `/bars`             | 列表（分页、关键词） |
| GET    | `/bars/:id`         | 详情                 |
| POST   | `/bars/:id/join`    | 加入                 |
| DELETE | `/bars/:id/join`    | 退出                 |
| GET    | `/bars/:id/members` | 成员列表             |

#### 帖子

| 方法   | 路径                  | 说明                                          |
| ------ | --------------------- | --------------------------------------------- |
| POST   | `/bars/:barId/posts`  | 发帖（需已加入吧）                            |
| GET    | `/bars/:barId/posts`  | `?sort=latest\|hot`                           |
| GET    | `/posts/:id`          | 详情（计浏览量）                              |
| DELETE | `/posts/:id`          | 删帖                                          |
| POST   | `/posts/:id/like`     | 点赞                                          |
| DELETE | `/posts/:id/like`     | 取消点赞                                      |
| POST   | `/posts/:id/favorite` | 收藏                                          |
| DELETE | `/posts/:id/favorite` | 取消收藏                                      |

#### 回复

| 方法   | 路径                     | 说明     |
| ------ | ------------------------ | -------- |
| GET    | `/posts/:postId/replies` | 回复列表 |
| POST   | `/posts/:postId/replies` | 发表回复 |
| DELETE | `/replies/:id`           | 删回复   |
| POST   | `/replies/:id/like`      | 点赞回复 |
| DELETE | `/replies/:id/like`      | 取消点赞 |

#### 健康检查

| 方法 | 路径      | 说明                 |
| ---- | --------- | -------------------- |
| GET  | `/health` | 存活探测（无需认证） |

---

## 11. 核心业务流程

### 11.1 发帖

1. 校验 JWT；校验用户已加入目标吧。  
2. 事务：`INSERT posts`；`UPDATE bars SET post_count = post_count + 1`。  
3. 删除 `bar:info:{id}` 缓存；可选写入 `bar:hot:{barId}`。  

### 11.2 回复与楼层号

1. 可选获取 Redis 短锁 `lock:reply:{postId}`，用于降低同一帖子高并发写入竞争。  
2. 事务内锁定帖子行：`SELECT reply_count, floor_count FROM posts WHERE id=? FOR UPDATE`。  
3. 顶级回复使用 `floor = floor_count + 1` 并递增 `floor_count`；楼中楼 `floor = 0`，且 `parent_id` 必须指向同帖的顶级回复。  
4. `INSERT replies`，并更新 `posts.reply_count`、`posts.floor_count`（仅顶级回复）、`posts.last_reply_at`。  
5. 释放 Redis 锁；失效帖子缓存；更新热榜 ZSet。  

楼层号仅对 `parent_id = 0` 的顶级回复递增；楼中楼不占楼层。

### 11.3 点赞

1. API 通过 HTTP 方法区分操作：`POST .../like` 点赞，`DELETE .../like` 取消点赞。  
2. `like`：`INSERT likes`（依赖唯一索引防重复）；仅当插入成功影响 1 行时，目标 `like_count + 1`。重复点赞返回成功但不重复计数。  
3. `unlike`：`DELETE likes WHERE user_id=? AND target_type=? AND target_id=?`；仅当删除成功影响 1 行时，目标 `like_count - 1`。重复取消返回成功但不重复扣减。  
4. 更新目标 `like_count` 时需防止负数（例如 `GREATEST(like_count - 1, 0)`）；失效相关缓存。  
5. 响应返回 `is_liked` 和最新 `like_count`。  

### 11.4 浏览量

1. `INCR post:view:{id}`。  
2. 后台定时任务或达到阈值时批量写回 MySQL `posts.view_count`。  

### 11.5 软删除语义

帖子与回复均采用软删除（`status` 字段标记），级联规则如下：

| 场景      | 行为                                                         |
| --------- | ------------------------------------------------------------ |
| 帖子删除  | 仅改 `posts.status`；回复不逐条改 status，查询时 JOIN `posts.status` 过滤 |
| 回复删除  | 仅改 `replies.status`；楼中楼不级联                          |
| 计数      | `bars.post_count`、`posts.reply_count` 不因删除而减少        |
| 点赞/收藏 | 保留记录不清除；用户收藏列表对已删帖显示"原帖已删除"占位     |
| 详情 API  | 已删帖返回业务错误码 `40002`，附带删除类型（用户删/吧主删/平台删）和删除时间 |

查询帖子列表和回复列表时，SQL 中需过滤 `status = 0`（正常）的记录。
当 `status` 写入删除类状态时，`deleted_at`、`deleted_by` 必须在同一事务中写入；`post_count`、`reply_count` 作为历史参与计数，不因软删除递减。

### 11.6 加入与退出吧

1. 创建吧时，在同一事务中插入 `bars` 与 `bar_members(role=1)`，并初始化 `member_count = 1`。  
2. 加入吧依赖 `UNIQUE(bar_id, user_id)` 防重复；仅当插入成功影响 1 行时递增 `bars.member_count`。  
3. 退出吧仅允许普通成员退出；吧主不能直接退出，需先转让吧主或关闭吧。  
4. 加入/退出成功后失效 `bar:info:{id}` 缓存。  

---

## 12. 安全与中间件

| 中间件                      | 职责                           |
| --------------------------- | ------------------------------ |
| Recovery                    | panic 恢复，记录 error 日志    |
| RequestID                   | 生成 `request_id` 写入 context |
| Logger                      | 访问日志（slog，双输出）       |
| CORS                        | 跨域配置                       |
| AuthRequired / AuthOptional | 解析 access token 并注入 user_id、user_role 与 claims |

权限规则摘要：

- 删帖：作者本人 / 该吧吧主 / 平台管理员。  
- 删回复：同上。  
- 吧资料修改：吧主。  
- 平台管理员由 `users.role = 9` 标识；吧内角色仍由 `bar_members.role` 标识。  

---

## 13. 非功能需求

| 项     | 目标                                                         |
| ------ | ------------------------------------------------------------ |
| 可用性 | MVP 单实例；多实例时 API 无状态，Session 不存本地            |
| 性能   | 帖子列表 P99 < 200ms（缓存命中场景）                         |
| 一致性 | 楼层号强一致（DB 事务锁定帖子行，Redis 锁仅作削峰）；`like_count` / `reply_count` / `member_count` 在事务内同步更新（强一致）；浏览量 `view_count` 允许最终一致（Redis 缓冲批量回写） |
| 可观测 | `/health`；后续可接 Prometheus metrics                       |

---

## 14. 部署

```
[Nginx 可选] → Gin 进程 → MySQL
                        → Redis
```

- 日志：进程写 `logs/clanchan.log`，运维配置采集与保留策略。  
- 配置：生产通过环境变量覆盖 `jwt.secret`、MySQL DSN 等。  
- 后续 Docker Compose：`app` + `mysql` + `redis` 三容器。
