# SaaS 多租户多应用身份平台 Go 端

[English](README.md) | 简体中文 | [繁體中文](README.zh-TW.md) | [日本語](README.ja.md)

SaaS 多租户多应用身份平台 Go 端（`saas-identity-platform-go`）——一句话系统定位（待补）。

本仓为《（书稿信息待补）》案例（待补）的可运行配套工程，是书稿代码块的 **source of truth**。

## 快速开始

```bash
# 前置：go 1.25+ 在 PATH（本机 scoop 装 1.27.3，GOPROXY=goproxy.cn）
go test ./...                          # 全量测试（零三方依赖，无 Key / 无 Docker / 无网可跑）
SERVER_PORT=5111 go run ./cmd/server   # 本地起服务（缺 SERVER_PORT 会 fail-fast 退出）
curl http://127.0.0.1:5111/health      # 探活：{"mode":"go","ok":true}
go build -o server.exe ./cmd/server    # 生产构建
```

门禁在 suite 根目录跑：`python scripts/gate.py -p saas-identity-platform-go`（L0-L5）。

## 功能特性

按特性分点描述核心功能（见 `docs/functions/function-tree.md`）。

已交付基础设施：`GET /health` 家族统一探活端点 + `SERVER_PORT` fail-fast 端口装配（REQ-2026-001，基础设施端点不进功能树）。

## 技术栈

| 技术 | 版本 |
| :--- | :--- |
| Go | 1.25+（go.mod 指令版；工具链 1.27.3） |
| 依赖 | 零三方依赖——四门（gofmt/vet/build/test）全走工具链自带命令 |

> 依赖版本与 `version-lock.json` 的 `version_lock` 一致，不引入 lock 外的库。

## 配套书籍及章节映射

| 章 | 主题 | 对应源文件 |
| :--- | :--- | :--- |
| （待补） | | |

### 书一《Go 从入门到实践》（卷二—卷三—卷四—卷五）

- 书稿定位：xr-know-029，第 10、12、13、14、15、16、17、18、19、20、21、22、23、24、25、26、27、28、29、30、31、32、35、37、38 章正文代码块挂本仓 `source=` 锚点
- 配套版本：`v0.2.6-20261215`（registry 冻结 tag，代码以此为准）

| 章 | 章题 | 对应源文件 |
| :--- | :--- | :--- |
| 10 | 统一响应与错误契约 | `internal/impl/api/admin_tenants_impl.go` + `internal/impl/api/tenant_roles_impl.go` + `internal/impl/service/admin_tenants_service.go` + `internal/impl/service/tenant_roles_service.go` |
| 12 | 中间件与请求生命周期 | `internal/impl/api/me_impl.go` + `internal/impl/api/tenant_members_impl.go` + `internal/impl/service/me_service.go` + `internal/impl/service/tenant_members_service.go` |
| 13 | 手写 JWT：HS256 从零实现 | `internal/impl/api/auth_impl.go` + `internal/impl/api/oauth_impl.go` + `internal/impl/service/login_service.go` + `internal/impl/service/oauth/token.go` |
| 14 | 密码登录与 bcrypt | `internal/impl/api/auth_impl.go` + `internal/impl/service/login_service.go` |
| 15 | 依赖注入思想 Go 式 | `internal/impl/api/auth_impl.go` + `internal/impl/service/login_service.go` |
| 16 | GORM 数据建模与租户隔离 | `internal/impl/api/tenant_applications_impl.go` + `internal/impl/api/tenant_members_impl.go` + `internal/impl/api/tenant_roles_impl.go` + `internal/impl/service/tenant_applications_service.go` + `internal/impl/service/tenant_members_service.go` + `internal/impl/service/tenant_roles_service.go` |
| 17 | 数据库迁移与 DB-First 工作流 | `internal/impl/api/admin_tenants_impl.go` + `internal/impl/service/admin_tenants_service.go` |
| 18 | 查询优化与 N+1 根治 | `internal/impl/api/me_impl.go` + `internal/impl/api/tenant_roles_impl.go` + `internal/impl/service/me_service.go` + `internal/impl/service/tenant_role_menus_service.go` |
| 19 | 事务与并发控制 | `internal/impl/api/tenant_members_impl.go` + `internal/impl/service/tenant_members_service.go` |
| 20 | 缓存层设计 | `internal/impl/api/tenant_roles_impl.go` + `internal/impl/service/tenant_role_menus_service.go` |
| 21 | 事件驱动与并发模式深化 | `internal/impl/api/tenant_members_impl.go` + `internal/impl/service/tenant_members_service.go` |
| 22 | 数据层测试策略 | `internal/impl/api/tenant_members_impl.go` + `internal/impl/service/tenant_members_service.go` |
| 23 | 配置管理与环境治理 | — |
| 24 | 结构化日志与可观测 | `internal/impl/api/me_impl.go` + `internal/impl/service/me_service.go` |
| 25 | 契约治理与 OpenAPI 治理 | `internal/impl/api/oauth_impl.go` + `internal/impl/service/oauth/authorize.go` + `internal/impl/service/oauth/token.go` |
| 26 | 容器化 Docker 与静态二进制 | — |
| 27 | CI/CD 流水线 | — |
| 28 | 部署拓扑与进程模型 | — |
| 29 | 性能压测与 pprof 调优 | `internal/impl/api/admin_tenants_impl.go` + `internal/impl/api/me_impl.go` + `internal/impl/service/admin_tenants_service.go` + `internal/impl/service/me_service.go` |
| 30 | 安全加固与合规 | `internal/impl/api/auth_impl.go` + `internal/impl/api/oauth_impl.go` + `internal/impl/service/login_service.go` + `internal/impl/service/oauth/authorize.go` |
| 31 | SSO 单点登录（双项目集成） | `internal/impl/api/oauth_impl.go` + `internal/impl/service/oauth/authorize.go` + `internal/impl/service/oauth/token.go` |
| 32 | OAuth2 客户端与令牌治理 | `internal/impl/api/oauth_impl.go` + `internal/impl/service/oauth/token.go` |
| 35 | 多级缓存与失效策略 | `internal/impl/api/me_impl.go` + `internal/impl/api/tenant_roles_impl.go` + `internal/impl/service/me_service.go` + `internal/impl/service/tenant_role_menus_service.go` |
| 37 | 高可用与故障演练 | — |
| 38 | 收官复盘与能力地图 | — |
## 快速链接

- [CLAUDE.md](CLAUDE.md) — 开发约定与编码规范
- [系统架构.md](docs/ARCHITECTURE.md) — 结构 / 边界 / 数据流 / 决策
- [功能规格.md](docs/functions/function-tree.md) — 功能名称、描述与验收标准
- [未来开发计划](PLAN.md) — 待办与迭代方向
- [更新日志](CHANGELOG.md) — 版本变更记录
