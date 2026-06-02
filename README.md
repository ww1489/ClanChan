# ClanChan

ClanChan 是一个仿百度贴吧的兴趣社区论坛后端项目，使用 Go + Gin 构建 REST API。

项目目标是支持用户注册登录、创建和加入「吧」、发帖、回复、点赞、收藏以及基础的吧内管理能力。当前仓库处于设计与初始化阶段，详细方案见 [docs/design.md](docs/design.md)。

## 功能范围

- 用户：注册、登录、JWT、个人资料
- 吧：创建、加入、退出、列表与搜索
- 帖子：发布、删除、最新/热门列表、详情
- 回复：楼层回复、楼中楼、删除
- 互动：点赞、收藏
- 权限：普通用户、吧主、平台管理员

## 技术栈

- Go 1.26.3
- Gin
- Cobra
- MySQL 8
- Redis 7
- sqlx
- JWT
- slog

## 设计约定

项目采用模块化单体架构，核心依赖方向：

```text
cmd -> cli -> app -> controller -> service -> repository -> model
```

实现阶段以 [docs/design.md](docs/design.md) 为准；如需调整业务规则、接口或架构，请先更新设计文档。

## 启动方式

设计文档约定的启动命令如下，待代码实现后可用：

```bash
go run ./cmd/tieba server --config=configs/config.yaml
```

生产环境中的数据库密码、JWT 密钥等敏感配置应通过环境变量注入，不提交到仓库。

## 许可证

本项目使用 Apache License 2.0，详见 [LICENSE](LICENSE)。
