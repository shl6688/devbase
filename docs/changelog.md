# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [Semantic Versioning](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added

- Go 多模块骨架：`modules/server-sdk`（配置、API 错误契约、MySQL 命名锁、可选迁移）与 `modules/server-example`（chi HTTP host + `cmd/devbase`），由根 `go.work` 串联。
- chi 宿主：request id、访问日志、panic 恢复、`no-store`、25s 请求超时、1 MiB 请求体上限、256 并发限流与优雅关闭（关闭超时后强制断开）。
- 独立健康探针面 `:8081`（`HEALTH_PORT`，纯 `net/http`）：`GET /healthz` → `ok`、`GET /readyz` → `ready`；监听失败只记日志。
- `server-sdk/errors`：Azure/ARM 风格错误契约（`{"error":{...}}`）、稳定错误码、构造与包装辅助，零第三方依赖。
- `server-sdk/migrations`：goose 执行器（MySQL / SQLite / ClickHouse）与 `migrations.Resolve`；MySQL 迁移用 `GET_LOCK` 串行化，SQLite 使用纯 Go 驱动。
- `server-sdk/dblock/mysql`：MySQL 命名锁（`GET_LOCK` / `RELEASE_LOCK`），锁绑定专用连接。
- `server-sdk/ui`（含运行时路径查找）：按运行时目录托管前端构建产物（`UI_DIR` → 二进制旁的 `ui/` → 仓库 `ui/ui-example/dist/`），布局表可由调用方传入（UBA 用自己的表），指纹资源长缓存、其余文件 `no-cache`、无扩展名路径回退 SPA、写方法 405；宿主在 `:8080` 挂载，找不到构建只告警，未匹配的 `/api/*` 仍为 404。
- `server-sdk/httpx` 的 Bearer 中间件：`Bearer` / `BearerToken`，负责 `Authorization` 解析、缺失或无效 token 的 401 写回与认证函数调用；当前 demo 没有认证，留给后续接入。
- `ui/ui-lib` registry：button / card / badge / dialog / input / field / alert / password-input / auth-page / login-form / register-form 与 utils。
- `ui/ui-example` 预览站：Vite + React + Tailwind，含 registry 生成脚本与 `AuthPreview` 演示。
- `server-example` 增加 `App.Mount(func(chi.Router))`：业务服务可以在宿主中间件链后挂载自己的路由，UBA 服务端用它接入。
- `server-example` 按 domain 分层：HTTP host 移到 `server/`；新增任务 demo，任务域有 `api/rest/task` 契约与生成代码、`server/rest/task.go` handler、`service/task.go` 业务规则、`dao/task.go` 数据访问；JSON 与错误写入共用 `server-sdk/httpx`。`DATABASE_DSN` 配置时由 `cmd/devbase` 装配 `/api/tasks/*`，并新增 SQLite / MySQL 的 `00002_tasks.sql` 迁移。任务接口公开，没有认证与用户归属。
- 任务 demo 增加 `GET /api/tasks/stats`（按状态统计任务数）：handler 直连 `TaskDAO` 的只读聚合，作为 api → dao 只读路径的示例。
- `solutions/uba/server`：独立 module 的 UBA 只读分析服务端，复用 server-example 宿主与中间件；ClickHouse 宽表 `uba.events` 由内嵌迁移创建，提供 overview / timeseries / breakdown / realtime / events 五个 OpenAPI 接口，`cmd/seed` 生成 30 天演示数据，`/readyz` ping ClickHouse。
- `solutions/uba/web`：UBA 仪表盘（独立 pnpm workspace），复用 `ui/ui-lib` registry 源码，含概览卡片、自绘 SVG 趋势图、维度 TopN、实时面板与事件表；开发期 5175 代理 `/api` 到 8090，构建产物 `dist/` 由 UBA 服务端经 `server-sdk/ui` 托管（`UI_DIR` 或自动查找）。
- `golangci-lint` v2：根 `.golangci.yml` 供三个 Go module 共用，规则集对齐同级 devbox-infra（errcheck / govet / staticcheck / unused / ineffassign / misspell、noctx / bodyclose / rowserrcheck / sqlclosecheck / durationcheck / copyloopvar、gosec / gocritic / sloglint / loggercheck，formatters 用 gofmt）；CI 的 `go` job 增加 Lint 步骤，一次覆盖三个 module。顺带修掉存量发现：测试改用 `httptest.NewRequestWithContext`、`ExecContext` / `QueryRowContext` 与 `slog.DiscardHandler`，SQL 拼接处加带原因的 `//nolint:gosec`，一处单参数 `filepath.Join` 去掉。
- 前端 ESLint：`ui/ui-example`、`ui/ui-lib`、`solutions/uba/web` 各一份 `eslint.config.js` 与 `lint` 脚本（前两者的 `lint` 先检查自己，再 `pnpm --filter @devbase/ui-lib lint` 覆盖共享成员），依赖 `eslint` / `@eslint/js` / `typescript-eslint` / `globals`；没有根 ESLint 配置。
- `server-example/api/grpc`：应用内微服务之间的 gRPC 契约目录，含 `example` 模板（`example.proto` + `protoc-gen-go` / `protoc-gen-go-grpc` 生成的 `example.pb.go` / `example_grpc.pb.go` + `generate.sh`）；`server-example` 引入 `google.golang.org/grpc` 与 protobuf 运行时依赖，插件版本固定在 `go.mod` 的 tool 段，重新生成需要本机 `protoc`。生成结果入库、CI 不跑生成；当前只有契约与生成代码，没有 gRPC 服务端 / 客户端实现。用途与约定见 `modules/server-example/api/grpc/README.md`。
- CI：Go 的 vet / lint / build / test、ui-example 与 uba-web 的 install / typecheck / lint / build，共三个 job。

### Changed

- 文档精简：README、`docs/architecture.md`、`docs/project.md`、`docs/frontend.md`、`docs/ui-lib.md`、`DESIGN.md`、模块 / 解决方案 README 改为短条目 + 表格 + 命令，去掉重复解释与流水账；`solutions/uba/docs/uba-feature-design.md` 压缩 SQL 罗列，保留契约、口径与改动入口。
- 架构文档刷新：devbase 定位为 Go 后端 + JS 前端的应用底座；模块化单体作为默认交付形态，微服务作为同一底座上的可选装配。补充服务单元、网关 / BFF、数据所有权、服务间契约、从单体拆分的判据与可观测性缺口；同步 README、`docs/architecture.md`、`docs/project.md`、`docs/frontend.md`、`docs/ui-lib.md` 与 `docs/application-foundation.html`。
- `solutions/uba/server` 按 server-example 的 domain 分层重排：`api/rest/analytics`（契约与生成代码）、`server/rest/analytics.go`（handler，package `rest`）、`service/analytics.go`（校验、granularity、补零，package `service`）、`dao/events.go`（ClickHouse SQL 与白名单，package `dao`）、`migrations`（embed + Run）、`cmd/uba`（装配）与 `cmd/seed`；旧包根的 `service.go / store.go / handlers.go` 删除。
- `server-example` 与 `solutions/uba/server` 统一为 api（契约 + handler）/ service / dao 三层：契约在 `api/rest/<domain>`，handler、service、dao 分别按 `<domain>.go` 平铺并共用同层 package；导出类型带 domain 前缀（`TaskHandler` / `TaskService` / `TaskDAO`、`AnalyticsHandler` / `AnalyticsService` / `EventsDAO`）。
- 分层依赖方向写明：api 可以调用 service 和 dao，service 可以调用 dao，依赖自顶向下；api 直调 dao 只限没有校验与事务的只读查询，跨域调用仍走对方 service。同步 `docs/project.md`、`docs/architecture.md`、`README.md` 与 `modules/server-example/README.md`。
- `ui/ui-lib` 成为前端素材的唯一来源：`registry/lib/utils.ts` 提供唯一的 `cn`（两个前端用 `@/lib/utils` 精确别名），新增 `styles.css` 承载 token、body 与 `@source ./registry`，预览站与仪表盘的 `styles.css` 改为 `@import`，不再各自复制。

### Removed

- 移除 `server-sdk/auth-demo` 及其 OpenAPI / SQLite 迁移 / 测试和 demo 的认证装配；认证留到后续单独设计。

## [0.0.0] - 2026-11-26

### Added

- 仓库初始化。
