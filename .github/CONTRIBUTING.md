# 贡献指南

devbase 是 **Go 主运行时 + TypeScript 前端 + 双端插件** 的仓库。

- 生产目标：单个 Go 二进制，前端与插件 JS 通过 `go:embed` 嵌入。
- 开发形态：Go 与 Vite 分开，JS 支持热更新。
- 插件：Go 侧在 `plugins/<name>/`，client 侧在 `ui/src/plugins/<name>/`；不拆 `apps/`、`packages/` 或插件 npm 包。

当前 `go:embed`、插件 JS 构建/loader 仍未实现；提交涉及这些能力时，请同时说明是“设计”还是“已实现”。

## 环境要求

- Go 1.26+（见 `.go-version`）
- Node.js >= 22（见 `ui/.nvmrc`）
- pnpm 12.x（见 `packageManager`）
- Git

Go 命令统一使用根目录的 `go.work`；新增 Go module 后必须加入 `use` 列表。

## 本地启动

```bash
pnpm install:ui
pnpm build
pnpm dev
```

JS 依赖、lockfile、`.npmrc`、`.nvmrc` 与 `node_modules` 都在 `ui/`；根目录 `package.json` 只保留编排脚本。

- 前端：<http://127.0.0.1:5173>
- Go Server：<http://127.0.0.1:8080>
- UI 预览：<http://127.0.0.1:5174>（`pnpm ui:dev`）
- 健康检查：<http://127.0.0.1:8080/health>
- 插件列表：<http://127.0.0.1:8080/api/plugins>

只启动一端：

```bash
pnpm dev:web
pnpm dev:server
```

## 提交前检查

```bash
pnpm build
pnpm lint
pnpm typecheck
pnpm go:test
```

或一次执行：

```bash
pnpm check
```

`pnpm typecheck` 包含应用与 `ui/ui-library` 的 `tsc`，以及所有 Go module 的 `go vet`。

## 分层与依赖

```text
ui/src/ (单一前端)
  ├─ /api/* ──> modules/server ──> modules/kernel
  │                           └──> plugins/*    ──> modules/kernel
  └─ ui/src/plugins/* ──build──> ESM chunk + plugins.json ──> go:embed
```

- `modules/kernel` 是最底层，不依赖 plugins、server。
- 插件 Go 端只依赖 `kernel`，不直接依赖 `modules/server`。
- `modules/server` 是**唯一**拼装插件的地方；插件之间不要互相 import。
- 前端只通过 HTTP API 访问后端，不 import Go 代码。
- 插件 client 只通过 manifest + ESM chunk 集成，不做源码字符串拼接。
- 新增 Go module 使用 `github.com/shl6688/devbase/modules/<path>` 作为 module path；插件使用 `github.com/shl6688/devbase/plugins/<path>`，两者都要在根 `go.work` 中 `use`。

## 新增 Go module

1. 在 `modules/` 下创建目录与 `go.mod`。
2. 在根 `go.work` 的 `use (...)` 中加入模块目录。
3. 模块内运行 `go mod tidy`、`go test ./...`、`go vet ./...`。
4. 本地依赖使用 `replace` 指向仓库内相对路径，保证脱离 workspace 也能构建。
5. 在 `ui/package.json` 的 `go:vet` / `go:test` 命令中补上模块路径。

## 新增插件

参考 `plugins/foundation`：它对应 NocoBase 的 foundation 插件，Go 侧提供插件列表接口，client 侧把列表渲染进宿主插槽。

```text
plugins/<name>/
├── go.mod
├── plugin.go
├── plugin.json          # 双端清单
└── shared/              # 跨端契约（可选）

ui/src/plugins/<name>/
└── index.tsx            # client 入口，默认导出 ClientPlugin
```

必须完成：

1. 修改 `go.mod` 的 module path，并加入 `go.work`。
2. 实现 `plugin.Plugin` 的 `Manifest()` 与 `Register()`。
3. 在 `modules/server/internal/plugins/registry.go` 登记 factory（后续由 `devbase plugin:sync` 生成）。
4. 在 `plugin.json` 声明 server 与 client 入口：`client.entry` 指向 `ui/src/plugins/<name>/index.tsx`。
5. client 入口默认导出满足 `ClientPlugin` 的对象；类型从 `@devbase/app-client`（`ui/src/app-client/`）以 `import type` 获取。
6. 前端页面复用 `ui/src/components/ui/`，不新建插件前端 npm 包。
7. 跑 `pnpm check`；JS 链路完成后追加插件 chunk 构建与 loader 验证。

插件开发细节见 [docs/plugin-development.md](../docs/plugin-development.md)。

## 本地业务代码

只服务当前部署的代码放 `extensions/`：

```text
extensions/acme-orders/
├── go.mod
├── plugin.go
├── plugin.json
└── orders.go

ui/src/extensions/acme-orders/
└── index.tsx
```

- 加入根 `go.work`。
- 在 `modules/server/internal/plugins/registry.go` 登记。
- 前端入口放 `ui/src/extensions/<name>/`，构建与 loader 规则和插件一致。
- 业务需求和通用能力之间的边界见 [docs/project.md](../docs/project.md)。

## 前端改动

- 所有应用代码在 `ui/src/`，入口是 `ui/index.html` 与 `ui/src/main.tsx`。
- 技术栈固定为 React 19 + Tailwind 4 + Base UI；不要另引路由/状态库或第二套 CSS 框架。
- 开发期 API 走 Vite proxy；生产期前端构建产物与插件 JS 嵌入 Go 二进制（目标）。
- 不新增 `apps/`、`packages/`、前端 workspace 或插件 npm 包。
- 前端在开发期保持可独立热更新；生产期由 Go 提供静态资源。

## UI Library 改动

- 组件源在 `ui/ui-library/registry/components/`，预览站在 `ui/ui-library/src/`。
- 应用副本在 `ui/src/components/ui/`；修改共享组件时两边必须同步。
- 新增/修改组件后更新 `ui/ui-library/registry/components/registry.json`。
- 验证：

```bash
pnpm ui:registry
pnpm typecheck
pnpm lint
pnpm build:web
pnpm build:ui
```

- 需要交互检查时运行 `pnpm ui:dev`，访问 <http://127.0.0.1:5174>。
- `ui/ui-library` 不是第二个应用，不要把它拆成独立部署的产品。

## 代码风格

- Go：`gofmt`、`go vet`，错误信息使用小写前缀（例如 `app: ...`）。
- TS/TSX：ESLint 9 Flat Config，类型导入使用 `import type`。
- 组件复用 `cn()` 与 `ui/src/components/ui`，不要复制一份独立样式体系。
- 不为单个应用复制框架代码；通过 kernel/app 扩展点实现。
- 不提交 `.env`、密钥、`dist/`、`.build/`。

## 分支与提交

- 分支：`feat/plugin-auth`、`fix/go-registry`、`docs/architecture`。
- 提交信息使用 Conventional Commits。
- 一个 PR 只做一件事；目录结构变化时同步更新 README 与 docs。

## License

提交即表示同意以本仓库 MIT License 授权你的贡献。