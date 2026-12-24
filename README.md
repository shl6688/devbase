# devbase

[![CI](https://github.com/shl6688/devbase/actions/workflows/ci.yml/badge.svg)](https://github.com/shl6688/devbase/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go)](.go-version)
[![Node.js](https://img.shields.io/badge/node-%3E%3D22-339933?logo=node.js&logoColor=white)](ui/ui-example/.nvmrc)

**Go 后端 + JS 前端的应用底座，统一架构和代码风格以提高可读性。** 默认模块化单体：一个 Go 进程 + 一个前端构建。同一套底座也可按业务边界拆成多个服务；契约先行，领域按 `api → service → dao` 分层，依赖单向。当前是骨架，不是完整产品。

## 快速开始

需要 Go 1.26+、Node.js ≥22、pnpm 12。

```bash
pnpm -C ui/ui-example install
pnpm -C ui/ui-example build        # 可选；构建后由 Go 进程托管
go -C modules/server-example run ./cmd/devbase
pnpm -C ui/ui-example dev          # 热更新：127.0.0.1:5174
```

- 业务服务 `:8080`，健康探针 `:8081`（`/healthz`、`/readyz`），预览站 `:5174`
- 任务 demo 仅在配置 `DATABASE_DSN` 时挂载；用文件型 SQLite 或 MySQL，`:memory:` 不共享 schema 会跳过：

```bash
DATABASE_DSN=file:devbase.db go -C modules/server-example run ./cmd/devbase
curl -X POST http://127.0.0.1:8080/api/tasks -H 'Content-Type: application/json' -d '{"title":"first task"}'
```

- UBA 是场景化应用案例（独立进程），ClickHouse 与端口的跑法见 [solutions/uba/README.md](solutions/uba/README.md)

## 目录

```text
modules/server-sdk/       公共库：config / errors / httpx / dblock / migrations / ui
modules/server-example/   基础应用案例：服务端骨架 + 任务 demo（独立 module）
ui/ui-lib/                shadcn registry 组件源与共享主题
ui/ui-example/            组件预览站
solutions/uba/            UBA：独立 Go 服务 + 仪表盘
docs/                     架构、工程约束与设计说明
```

依赖方向：`solutions/* → server-example → server-sdk`；前端只读 `ui/ui-lib/registry` 源码，不把组件库变成运行时依赖。

`server-example` 是基础应用案例（服务端骨架 + 任务 demo）；`solutions/*` 是场景化应用案例。业务应用基于 `server-example` 的架构设计与 SDK 组件的最佳实践样例构建，业务各自独立。

## Agent 导航

| 任务 | 先读 |
| --- | --- |
| 改后端业务域 | [architecture.md](docs/architecture.md) 的分层规则 + [project.md](docs/project.md) 的目录与命令 |
| 新增服务 / 从单体拆分 | [architecture.md](docs/architecture.md) 的交付形态与拆分清单 |
| 写前端页面 | [DESIGN.md](DESIGN.md) + [frontend.md](docs/frontend.md) |
| 新增 UI 组件 | [ui-lib.md](docs/ui-lib.md) |
| 改 UBA | [solutions/uba/README.md](solutions/uba/README.md) 与 [uba-feature-design.md](solutions/uba/docs/uba-feature-design.md) |
| 加内部 gRPC 契约 | [api/grpc/README.md](modules/server-example/api/grpc/README.md) |

行为约定见 [AGENTS.md](AGENTS.md)。`docs/application-foundation.html` 是人读的设计说明，不是开发规范。

## 常用命令

| 命令 | 用途 |
| --- | --- |
| `go -C modules/server-example run ./cmd/devbase` | 启动单体服务 |
| `go -C modules/server-example test ./...` | 任务域与服务端骨架测试 |
| `go -C modules/server-sdk test ./...` | SDK 测试（MySQL 集成需 `MIGRATION_TEST_DSN`） |
| `golangci-lint run ./modules/server-sdk/... ./modules/server-example/... ./solutions/uba/server/...` | Go 静态检查 |
| `sh modules/server-example/api/rest/task/generate.sh` | 按 OpenAPI 重新生成 REST handler |
| `sh modules/server-example/api/grpc/example/generate.sh` | 按 proto 重新生成 gRPC 代码（需 `protoc`） |
| `go -C solutions/uba/server run ./cmd/uba` | 启动 UBA 服务（需 `CLICKHOUSE_DSN`） |
| `go -C solutions/uba/server run ./cmd/seed -days 30 -reset` | 造 UBA 演示数据 |
| `go -C solutions/uba/server test ./...` | UBA 服务端测试 |
| `pnpm -C ui/ui-example build` | registry 校验 + 预览站构建 |
| `pnpm -C ui/ui-example typecheck` / `lint` | 预览站与 registry 源码检查 |
| `pnpm -C solutions/uba/web build` / `typecheck` / `lint` | UBA 仪表盘检查与构建 |

## 配置

全部来自进程环境；除 DSN 外都有开发默认值，非法值启动失败。

| 变量 | 默认 | 说明 |
| --- | --- | --- |
| `APP_NAME` | `devbase` | 应用名，进启动日志 |
| `APP_ENV` | `development` | 环境标签 |
| `HOST` | `127.0.0.1` | 监听地址 |
| `PORT` | `8080` | 业务端口 |
| `HEALTH_PORT` | `8081` | 探针端口，不能等于 `PORT` |
| `DATABASE_DSN` | 空 | MySQL / SQLite DSN；设置时执行迁移并挂载任务 demo |
| `CLICKHOUSE_DSN` | 空 | ClickHouse DSN；设置时执行迁移 |
| `UI_DIR` | 空 | 前端构建目录；必须含 `index.html`。空时各服务按布局查找 |

模板见 [.env.example](.env.example)。DSN 可能含凭据，由部署环境注入。

## 当前状态

| 能力 | 状态 |
| --- | --- |
| Go 多模块 workspace、chi 服务端骨架、request id、访问日志、panic 恢复、限流、超时、优雅关闭 | 可用 |
| 独立健康探针（纯 `net/http`） | 可用；监听失败不影响业务服务 |
| MySQL / SQLite / ClickHouse 迁移（goose，启动执行） | 可用；DSN 未配置时跳过 |
| 错误契约（Azure/ARM 封装）、`httpx`、MySQL 命名锁 | 可用 |
| ui-lib registry、预览站、类型 / lint / 构建、registry 契约校验 | 可用；无组件测试 |
| 前端静态托管（`UI_DIR` / 布局、SPA 回退、指纹资源长缓存） | 可用；不嵌入二进制 |
| 任务 demo（REST 三层 + 只读 dao 直调 + 迁移 + 单测 / e2e） | 可用；无认证 |
| UBA 分析 API + 仪表盘 | 可用；无漏斗 / 留存 |
| 内部 gRPC 契约模板 | 只有 proto 与生成代码；无 gRPC 服务端 |
| 微服务形态 | 部分可用：UBA 是独立进程；网关 / BFF、服务发现、链路追踪、契约兼容检查未实现 |
| 认证、授权、审计 | 未实现 |

## 文档

- [architecture.md](docs/architecture.md)：交付形态、分层、依赖、边界与取舍
- [project.md](docs/project.md)：目录、模块、运行、验证与变更同步
- [frontend.md](docs/frontend.md)：前端工程约束
- [DESIGN.md](DESIGN.md)：视觉 token 与组件样式
- [ui-lib.md](docs/ui-lib.md)：registry 条目契约
- [server-example/README.md](modules/server-example/README.md)：任务 demo 与 gRPC 契约
- [solutions/uba/README.md](solutions/uba/README.md)：UBA 宽表、指标、API 与运行
- [changelog.md](docs/changelog.md)

## 许可

[MIT](LICENSE) © 2026 devbase contributors
