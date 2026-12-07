# devbase

[![CI](https://github.com/shl6688/devbase/actions/workflows/ci.yml/badge.svg)](https://github.com/shl6688/devbase/actions/workflows/ci.yml)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.26-00ADD8?logo=go)](.go-version)
[![Node.js](https://img.shields.io/badge/node-%3E%3D22-339933?logo=node.js&logoColor=white)](ui/.nvmrc)

**Go 主运行时 + TypeScript 前端 + 双端插件。**

当前仍处脚手架阶段：Go 运行时、React 应用、UI Library、插件 Go 侧、开发期分离部署和单二进制静态资源服务可用；插件 JS loader、数据库和鉴权尚未实现，清单见下文“当前状态”。

## 快速开始

要求 Go 1.26+、Node.js >= 22、pnpm 12。

```bash
pnpm install:ui
pnpm dev
```

启动后：

- Console：<http://127.0.0.1:5173>
- Go Server：<http://127.0.0.1:8080>（`/health`、`/api/plugins`）
- UI 预览：<http://127.0.0.1:5174>（`pnpm ui:dev`）

`pnpm dev` 用 concurrently 同时启动 Vite 和 Go Server，`/api`、`/health` 由 Vite 代理到 8080；也可以分开跑 `pnpm dev:web`、`pnpm dev:server`。前端依赖、lockfile 与 `node_modules` 都在 `ui/`，根 `package.json` 只负责编排。

开发期 Go 只提供 API，前端与插件 client 由 Vite 提供，改动即热更新。

## 目录

```text
devbase/
├── ui/                        # React 应用、UI Library、前端包管理
│   ├── src/                   # 应用与插件 client 入口
│   └── ui-library/            # shadcn registry 与预览站（开发工具）
├── plugins/<name>/            # 双端插件 Go 侧，参考 plugins/foundation
├── modules/
│   ├── kernel/                # 插件接口、注册表、配置
│   ├── server/                # HTTP 运行时、静态资源、装配根与可执行程序
│   └── cli/                   # devbase CLI
├── templates/                 # 应用模板元数据
├── go.work
├── package.json               # 根编排脚本，delegate 到 ui/
└── docs/
```

`ui/ui-library/` 是组件源与预览站，应用使用 `ui/src/components/ui/` 下的安装副本。改组件时两处同步，详见 [ui/ui-library/README.md](ui/ui-library/README.md)。

## 常用命令

| 命令 | 说明 |
| --- | --- |
| `pnpm install:ui` | 安装前端与 UI Library 依赖 |
| `pnpm dev` | 开发期：Go Server + Vite |
| `pnpm dev:web` | 只启动前端 |
| `pnpm dev:server` | 只启动 Go Server |
| `pnpm build` | 前端 + UI registry/预览站 + Go Server/CLI |
| `pnpm build:prod` | 构建前端 → 复制到 `modules/server/internal/web/dist` → 单二进制 |
| `pnpm build:web` | 构建应用前端到 `ui/dist/` |
| `pnpm typecheck` | 前端 + UI Library `tsc`，所有 Go module `go vet` |
| `pnpm lint` | ESLint |
| `pnpm go:test` | 所有 Go module 的 `go test` |
| `pnpm check` | typecheck + lint + go:test |

其余脚本见 [ui/package.json](ui/package.json)。

## 插件模型

一个插件带 Go 与 client 两侧：

- `plugins/<name>/`：独立 Go module，实现 `modules/kernel/plugin` 的 `Plugin` 接口，在 `modules/server/internal/plugins/registry.go` 登记 factory。
- `ui/src/plugins/<name>/`：默认导出 `ClientPlugin`，构建为独立 ESM chunk，由 `plugins.json` 清单加载；`react`、`react-dom`、`@devbase/app-client` 由宿主提供。
- `plugin.json` 是双端清单：`server` 指向 Go factory，`client.entry` 指向 client 入口。registry 目前仍是手工登记。

参考实现 `plugins/foundation`：Go 侧暴露 `/api/foundation/plugins`，client 侧渲染已安装插件列表。

现状：Go 侧已接入；`plugin.json` 和 client 入口有参考文件，JS chunk、manifest 与 loader 尚未实现。写法见 [docs/plugin-development.md](docs/plugin-development.md)。

## 运行形态

- **开发期（可用）**：Vite 5173 提供前端与插件 client，Go 8080 只提供 API，`/api`、`/health` 走代理。
- **生产（应用资源已可用；插件 chunk 待实现）**：单个 Go 二进制。构建期把 `ui/dist/` 复制进 `modules/server/internal/web/dist/` 后 `go:embed`；`/api/*`、`/health`、`/assets/*`、`/plugins/*` 优先，其余路径走 SPA fallback，`/plugins.json` 暂时返回空清单。

构建与嵌入细节见 [docs/architecture.md](docs/architecture.md)。

## 当前状态

| 能力 | 状态 |
| --- | --- |
| Go 多模块 workspace | 可用 |
| Go HTTP 运行时 + 优雅关闭 | 可用 |
| 插件 Go 接口 / 注册表 | 可用 |
| React 单一前端 + Vite 代理 | 可用 |
| UI Library registry + 预览站 | 可用 |
| 开发期 Go/JS 分离部署 | 可用 |
| API 中间件（chi + httprate）：request ID、panic 恢复、并发/限流/超时、体上限 | 可用 |
| 插件 `plugin.json` 与 client 入口 | 参考文件已有，未接入运行时 |
| 插件 JS chunk / manifest / loader | 未实现 |
| `go:embed` 静态资源 + 单二进制 | 可用（应用资源；插件 chunk 待实现） |
| 生产单二进制部署 | 可用（无插件 JS 时） |
| 数据库 / 鉴权 / 权限 | 未实现 |
| 动态插件安装 | 未实现，Go 仍为编译期注册 |

## 后续路线

- [x] Go Server 静态资源服务与 `go:embed`（应用资源）
- 插件 JS 构建、`plugins.json` 清单与客户端 loader
- `devbase plugin:sync`：由 `plugin.json` 生成 Go registry 与 JS manifest
- 单二进制构建脚本与部署说明
- 数据库、鉴权、权限

## 文档

- [docs/architecture.md](docs/architecture.md)：架构与目标形态
- [docs/project.md](docs/project.md)：项目结构
- [docs/plugin-development.md](docs/plugin-development.md)：插件开发
- [docs/p0-foundation.md](docs/p0-foundation.md)
- [docs/nocobase-feature-roadmap.md](docs/nocobase-feature-roadmap.md)：功能路线
- [docs/changelog.md](docs/changelog.md)：变更记录

## 安全与贡献

- [.github/CONTRIBUTING.md](.github/CONTRIBUTING.md)
- [.github/SECURITY.md](.github/SECURITY.md)
- [.github/CODE_OF_CONDUCT.md](.github/CODE_OF_CONDUCT.md)

## License

[MIT](LICENSE) © 2026 devbase contributors

> 插件与 UI Library 的组织参考 [NocoBase](https://github.com/nocobase/nocobase)；运行时与交付形态为 Go 单二进制。