# 贡献指南

devbase 是 **Go 后端 + shadcn registry 组件库** 的脚手架：Go 负责 HTTP 运行时，前端分成 `ui/ui-lib`（组件源与条目清单）与 `ui/ui-example`（预览站，唯一的 JS 工程）。没有 Node 服务端，也没有第二个前端。

## 环境

Go 1.26+；`ui/ui-example` 需要 Node.js >= 22 与 pnpm 12，JS 依赖都在这里装。

## 启动

```bash
go -C modules/server-example run ./cmd/devbase
pnpm -C ui/ui-example install
pnpm -C ui/ui-example dev
```

- Server 业务面：<http://127.0.0.1:8080>
- 健康探针：<http://127.0.0.1:8081>（`/healthz`、`/readyz`）
- UI 预览：<http://127.0.0.1:5174>

## 提交前检查

```bash
golangci-lint run ./modules/server-sdk/... ./modules/server-example/... ./solutions/uba/server/...
go -C modules/server-sdk vet ./...
go -C modules/server-example vet ./...
go -C modules/server-sdk test ./...
go -C modules/server-example test ./...
pnpm -C ui/ui-example lint
pnpm -C ui/ui-example typecheck
pnpm -C ui/ui-example build
```

## 目录

```text
modules/
  server-sdk/      # 公共库：config / errors / dblock，可选的 migrations 与 auth-demo
  server-example/  # chi HTTP host、可执行程序、内嵌迁移 SQL
ui/
  ui-lib/          # shadcn registry 源与清单，没有 JS 配置
  ui-example/      # 唯一的 JS 工程：预览站、workspace、依赖与脚本
docs/
go.work
```

## 规则

- 公共能力放 `modules/server-sdk`，HTTP host 放 `modules/server-example`；依赖方向固定为 `server-example → server-sdk`。
- 先定契约再实现：REST 用 OpenAPI（参考 `modules/server-sdk/auth-demo/api/openapi.yaml`），新增 `/api` 路由时同步契约与生成代码。
- `ui/ui-lib` 只维护 `registry/` 组件源，预览站与 JS 工具链放 `ui/ui-example/`；不新增运行时组件包或第二个设计系统。
- 不提交 `.env`、密钥与构建产物；不在未要求时提交或推送。

## 提交

Conventional Commits；一个 PR 只做一件事；目录、配置或契约变化同步更新 README 与 `docs/`。
