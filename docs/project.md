# 项目结构

devbase 是 **Go 后端 + JS 前端的应用底座**：默认单体，可按服务拆分；契约先行，领域按 `api → service → dao` 分层。事实来源优先于文档：契约看 `openapi.yaml` / `.proto`，行为看代码。

## 1. 目录

```text
modules/server-sdk/         公共库（独立 module）
  config/ errors/ httpx/ dblock/ migrations/ ui/
modules/server-example/     基础应用案例：服务端骨架 + 任务 demo（独立 module）
  api/rest/task/            OpenAPI 契约 + 生成代码
  api/grpc/example/         内部 gRPC 契约模板 + 生成代码
  server/                   chi router / 中间件 / Run / handler
  service/ dao/             任务域业务与数据访问
  cmd/devbase/              main、探针、迁移、demo 装配
ui/ui-lib/                  registry 组件源、主题、cn
ui/ui-example/              预览站（pnpm workspace 根）
solutions/uba/              场景化应用案例：独立服务 + 仪表盘
docs/                       架构、前端约束、UI registry 说明
go.work / .golangci.yml / .env.example
```

## 2. 模块职责

| 位置 | 职责 |
| --- | --- |
| `modules/server-sdk` | config、errors、httpx、MySQL 命名锁、可选迁移执行器、前端静态托管；核心包零第三方依赖 |
| `modules/server-example` | 服务端骨架（`server/`）+ 任务 demo（api/service/dao）+ 探针 + 迁移 |
| `solutions/uba/server` | 独立进程的 UBA 只读分析服务；自己的 ClickHouse、迁移、契约与 UI |
| `solutions/uba/web` | UBA 仪表盘；开发期代理 `/api` |
| `ui/ui-lib` | shadcn registry 源；无构建脚本 |
| `ui/ui-example` | registry 预览站；负责组件验收 |

依赖方向：`solutions → server-example → server-sdk`；前端只读 `ui/ui-lib/registry` 源码。

`server-example` 是基础应用案例（服务端骨架 + 任务 demo），只演示分层与装配；`solutions/*` 是场景化应用案例。业务应用基于 `server-example` 的架构设计与 SDK 组件的最佳实践样例构建，业务各自独立。

`server-sdk/ui`：`UI_DIR` 优先（必须含 `index.html`）；否则按布局表 + 工作目录 / 可执行文件目录向上 4 级查找。`assets/` 长缓存，其余 `no-cache`；无扩展名路径回退 SPA；`/api/*` 未命中 404。

## 3. 分层与边界

| 层 | 位置 | 职责 |
| --- | --- | --- |
| api | REST：`api/rest/<domain>` + `server/rest/<domain>.go`；gRPC：`api/grpc/<domain>` + 生成代码 | 契约、路由 / 注册、编解码、错误映射 |
| service | `service/<domain>.go` | 校验、领域规则、事务 |
| dao | `dao/<domain>.go` | 参数化 SQL、扫描、错误收敛 |

- 依赖只向下：api 可调 service / dao（只读直调），service 只调 dao，dao 不反向上层。
- 同层按 domain 平铺、共用一个 package，类型带 domain 前缀；只有契约按 domain 建子目录。
- REST 对外；gRPC 只用于应用内服务间，proto 与生成代码同目录入库，不挂服务端 router。
- dao 是唯一 SQL 出口：不拼 SQL、不调 ORM、不开事务、不调用另一个 DAO；多表事务在 service。
- 没有第二种存储实现前，不加 `Repository`、工厂或 Unit of Work。
- `modules/server-example` 的 module path 是 `github.com/shl6688/devbase/modules/server`；`server` 包导入路径是 `.../modules/server/server`。`go -C` 用目录名，import 用 module path。

细节见 [architecture.md](architecture.md) 第 3 节。

## 4. 运行

```bash
go -C modules/server-example run ./cmd/devbase
```

```text
:8080 业务服务（chi + 中间件；有前端构建时托管 UI）
:8081 探针（纯 HTTP：/healthz → ok、/readyz → ready）
```

- 任务 demo 仅在 `DATABASE_DSN` 非空时挂载；表由启动迁移创建。`:memory:` 不共享 schema，会跳过。
- 多进程是同一装配重复 N 次：每个服务独立 `PORT` / `HEALTH_PORT` / DSN / 迁移 / UI。UBA 用 `8090` / `8091`。
- 完整 UBA 跑法见 [solutions/uba/README.md](../solutions/uba/README.md)。

```bash
DATABASE_DSN=file:devbase.db go -C modules/server-example run ./cmd/devbase
curl -X POST http://127.0.0.1:8080/api/tasks -H 'Content-Type: application/json' -d '{"title":"first task"}'
curl 'http://127.0.0.1:8080/api/tasks?status=todo&limit=20'

pnpm -C ui/ui-example install && pnpm -C ui/ui-example dev   # 5174
```

## 5. 配置

全部来自进程环境，默认值和校验见 [README 配置表](../README.md#配置) 与 [.env.example](../.env.example)。不读 `.env`；DSN 凭据由部署环境注入。

## 6. 迁移

- SQL 内嵌在各服务的 `migrations/`；goose 执行，版本表 `goose_db_version`。
- `DATABASE_DSN` 按前缀选方言：`mysql://` / MySQL DSN → MySQL；`file:` / `sqlite:` / `sqlite3:` / `.db` → SQLite；`CLICKHOUSE_DSN` 单独选 ClickHouse。
- 只前进，文件名 `NNNNN_description.sql`；不改已应用的迁移。MySQL 用命名锁串行化，SQLite 依赖文件锁，ClickHouse 用幂等 DDL。
- 微服务下每个服务只跑自己的迁移，版本表也隔离。

## 7. 验证

```bash
go -C modules/server-sdk vet ./... && go -C modules/server-sdk test ./...
go -C modules/server-example vet ./... && go -C modules/server-example test ./...
go -C solutions/uba/server vet ./... && go -C solutions/uba/server test ./...
golangci-lint run ./modules/server-sdk/... ./modules/server-example/... ./solutions/uba/server/...

pnpm -C ui/ui-example typecheck && pnpm -C ui/ui-example lint && pnpm -C ui/ui-example build
pnpm -C solutions/uba/web typecheck && pnpm -C solutions/uba/web lint && pnpm -C solutions/uba/web build

sh modules/server-example/api/rest/task/generate.sh
sh modules/server-example/api/grpc/example/generate.sh   # 需 protoc
sh solutions/uba/server/api/rest/analytics/generate.sh
```

CI 见 [.github/workflows/ci.yml](../.github/workflows/ci.yml)：Go vet / lint / build / test，预览站与 UBA 仪表盘各跑 typecheck / lint / build。

## 8. UI 包管理

- 两个 pnpm workspace 根：`ui/ui-example` 与 `solutions/uba/web`；`ui/ui-lib` 同时是成员，只有依赖清单。
- `ui-lib` 无 lockfile / 构建脚本；依赖由消费方 install 到 `ui/ui-lib/node_modules`。
- 主题与 `cn` 只有一份：`ui/ui-lib/styles.css` + `registry/lib/utils.ts`；两个前端只做 `@import` 与精确别名。
- 根目录没有 JS 工程配置；ESLint 跟随各工程，两个应用的 `lint` 链到 `pnpm --filter @devbase/ui-lib lint`。

## 9. 剥离数据能力

生成无数据服务时按顺序删：

1. `modules/server-sdk/migrations/`（含 `Resolve`）。
2. demo 领域：`modules/server-example/api/`、`server/rest/`、`service/`、`dao/`、`cmd/devbase/demo.go`。
3. `cmd/devbase/migrations.go` 与 `cmd/devbase/migrations/`，以及 `main.go` 里的 `applyMigrations` / `registerDemo`。
4. 可选：`server-sdk/config` 的两个 DSN 字段、`server-sdk/dblock/`。
5. `go -C modules/server-sdk mod tidy && go -C modules/server-example mod tidy`，确认驱动与 goose 从 `go.mod` 消失。

## 10. 变更同步

| 改动 | 同步 |
| --- | --- |
| 契约（REST / gRPC） | 先改 `openapi.yaml` / `.proto` → 重新生成 → 更新前端 `api.ts` / 文档 |
| 业务领域 / 目录 | [architecture.md](architecture.md) 第 3 节、本文件 §1–§3 |
| dao 边界 / 事务 / 错误 | 本文件 §3、[architecture.md](architecture.md) 第 3 节 |
| 端口 / 探针 / 配置 | README 配置表、`.env.example`、本文件 §4 |
| 迁移 | README / 本文件 §6 |
| 交付形态 / 服务边界 / 网关 | [architecture.md](architecture.md) 第 4 节、README 状态表；新增服务补 `go.work`、CI 与模块表 |
| UI 结构 / 依赖 / 组件 | [ui-lib.md](ui-lib.md)、[frontend.md](frontend.md)、CI；必要时更新本文件 §1 / §8 |
| 视觉 token / 组件样式 | [DESIGN.md](../DESIGN.md)、[frontend.md](frontend.md) |
