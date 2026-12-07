# 项目结构

devbase 采用 **Go + JS/TS**：Go 是主运行时，前端与插件 client 代码在开发期由 Vite 提供，生产期构建后嵌入 Go 二进制。

- **生产**：一个 Go 可执行文件，内嵌前端与插件 JS。
- **开发**：Go Server 与 Vite 分开，JS 可热更新。
- **插件**：Go 侧在 `plugins/<name>/`，client 入口在 `ui/src/plugins/<name>/`；Go 通过 import/注册表集成，client 通过 manifest + ESM chunk 加载。

当前代码已具备 Go 运行时、React 前端、UI Library 和开发期分离；`go:embed` 静态资源已可用，插件 JS 链路仍是目标结构。

## 顶层结构

```text
devbase/
├── ui/                             # JS 应用与包管理
│   ├── src/                        # React 应用
│   │   ├── app-client/             # 插件 client 契约类型
│   │   └── plugins/                # 插件的 client 入口
│   ├── ui-library/                 # 组件源 + 预览站
│   │   ├── registry.json
│   │   ├── registry/
│   │   ├── src/
│   │   └── public/r/
│   ├── components.json
│   ├── .npmrc
│   ├── .nvmrc
│   ├── index.html
│   ├── package.json
│   ├── pnpm-lock.yaml
│   ├── pnpm-workspace.yaml
│   ├── tsconfig.json
│   └── vite.config.ts
│
├── plugins/                        # 双端插件（Go 侧）
│   └── foundation/
│       ├── go.mod
│       ├── plugin.go
│       ├── plugin.json
│       └── shared/
│
├── go.work                         # Go 多模块 workspace
├── modules/                        # 运行时 Go module
│   ├── kernel/                     # 插件契约、注册表、配置
│   ├── server/                     # HTTP 运行时、静态资源、装配根与可执行程序
│   │   ├── internal/plugins/       # 编译期插件注册表
│   │   ├── internal/web/           # go:embed 静态资源
│   │   └── cmd/devbase/            # 可执行程序入口
│   └── cli/                        # devbase CLI
│
├── package.json                    # 根编排脚本
├── templates/                      # 应用模板元数据
└── docs/
```

`modules/` 下只放 Go 服务端代码；前端与插件 client 一律在 `ui/`。

## 两种运行形态

### 生产

```text
devbase-server (single Go binary)
  ├─ /api/*      插件路由
  ├─ /health     健康检查
  ├─ /assets/*   嵌入的前端静态资源
  ├─ /plugins/*  嵌入的插件 JS chunks
  └─ /*          index.html（SPA fallback）
```

构建时把 `ui/dist/`（以及后续的 `plugins.json`、插件 chunk）复制到 `modules/server/internal/web/dist`，再由 `go:embed` 嵌入。部署只交付二进制与配置。

### 开发

```text
Vite 5173
  ├─ /             React app + 插件 client 入口（HMR）
  ├─ /api/*  ────> Go 8080
  └─ /health ────> Go 8080
```

Go 只提供 API；修改前端或插件 client 入口由 Vite 热更新，不重编 Go。

## 前端应用 `ui/src/`

```text
ui/src/
├── App.tsx
├── main.tsx
├── app-client/                      # 插件 client 契约（类型）
├── plugins/                         # 各插件的 client 入口
├── components/ui/                   # 从 ui/ui-library 安装的副本
├── lib/utils.ts
└── styles.css
```

- 页面、业务组件、API 请求放 `ui/src/`。
- 插件 client 入口放 `ui/src/plugins/<name>/`。
- 基础组件复用 `ui/src/components/ui/`。
- 只通过 `/api`、`/health` 与 Go 通信。
- 不新增 `apps/`、`packages/` 或第二个产品前端。

## UI Library `ui/ui-library/`

```text
ui/ui-library/
├── registry/
│   ├── lib/
│   └── components/                 # button/card/badge/dialog
├── src/                            # 预览站
└── public/r/                       # 生成的 registry JSON
```

- `registry/` 是组件源，`src/` 只是预览站。
- 应用副本在 `ui/src/components/ui/`。
- 开发工具，不进入生产二进制。

## JS 包管理

JS 相关包管理已经整体收进 `ui/`：

- `ui/package.json`：依赖与前端脚本。
- `ui/pnpm-lock.yaml`：唯一 lockfile。
- `ui/node_modules/`：依赖安装目录。
- `ui/pnpm-workspace.yaml`：只保存 `allowBuilds`，不是多包 workspace。
- 根 `package.json`：只保留编排脚本，通过 `pnpm --dir ui` 调用。

常用入口：

```bash
pnpm install:ui           # 在根目录安装 ui 依赖
pnpm --dir ui add <pkg>   # 新增前端依赖
cd ui && pnpm dev         # 也可以直接进入 ui
```

## Go 模块 `modules/`

| 路径 | 职责 |
| --- | --- |
| `modules/kernel` | 插件接口、注册表、配置；最底层 |
| `modules/server` | HTTP 运行时（chi 路由与可靠性中间件）、静态资源服务、插件装配与可执行程序 |
| `modules/cli` | `devbase` CLI |
| `plugins/foundation` | 参考插件（Go + client） |

```text
modules/server
├── modules/kernel
└── plugins/foundation
    └── modules/kernel

modules/cli           独立模块，后续读取 plugin.json
```

规则：

- 插件只依赖 `kernel`，不依赖 `modules/server`。
- 插件之间不互相 import。
- `modules/server` 是唯一装配插件的地方。
- 私有插件放 `extensions/<name>`，可复用 Go 能力放 `modules/libs/<name>`。
- 新 module 必须加入 `go.work`，并补进 `ui/package.json` 的 `go:vet` / `go:test`。

## 双端插件结构

目标结构：

```text
plugins/<name>/                     # Go 侧
├── go.mod
├── plugin.go                       # Go：API/服务/生命周期
├── plugin.json                     # 双端清单
└── shared/                         # 跨端契约（可选）

ui/src/plugins/<name>/              # client 侧
└── index.tsx                       # 默认导出 ClientPlugin
```

- Go 通过 `import` + registry 进入二进制。
- client 入口参与同一次 Vite 构建，产出 ESM chunk 并写入 `plugins.json`。
- 应用只加载 manifest 中声明的 chunk，不在源码层拼接。
- `plugin.json` 统一描述 server module/factory 与 client entry。

当前 `foundation` 已有 `go.mod`、`plugin.go` 与 `plugin.json`；client 入口与 JS 构建链路尚未落地。

## JS 资产管线

```text
ui/src/ + ui/src/plugins/*/
        │
        ▼
Vite build
  ├─ ui/dist/                        应用资源
  ├─ plugins/<name>/index.js         插件 chunk
  └─ plugins.json                    清单
        │
        ▼
modules/server/internal/web/dist/    复制（生成，不提交）
        │
        ▼
go -C modules/server build → 单二进制
```

- 每个插件一个 chunk，支持懒加载和缓存。
- `react`、`react-dom` 由宿主提供（vendor chunk），插件 chunk 不重复打包。
- 开发期 Vite 直接从源码加载；生产期从嵌入的 `/plugins/*` 加载。
- 生产更新 JS 必须重新构建二进制；开发期才能不重编 Go 更新 JS。

## 依赖与请求链路

```text
ui/src/ ── HTTP ──> modules/server ──> modules/kernel
                              └──> plugins/*  ──> modules/kernel

ui/ui-library/registry ── copy ──> ui/src/components/ui
ui/src/plugins/*    ── build ──> plugins.json + chunk ──> embed
```

生产：

```text
Browser → devbase-server
  ├─ /api/*    → plugin routes
  ├─ /health   → health
  ├─ /plugins/*→ embedded chunks
  └─ /*        → index.html
```

开发：

```text
Browser → Vite 5173
  ├─ /        → app + plugin HMR
  ├─ /api/*   → Go 8080
  └─ /health  → Go 8080
```

## 构建与部署

| 命令 | 产物 | 状态 |
| --- | --- | --- |
| `pnpm build:web` | `ui/dist/` 应用前端 | 可用 |
| `pnpm build:ui` | `ui/ui-library/dist` + registry | 可用 |
| `pnpm build:server` | `.build/bin/devbase-server` | 可用 |
| `pnpm build:cli` | `.build/bin/devbase-cli` | 可用 |
| `pnpm build` | 以上全部 | 可用 |
| `pnpm build:prod` | 前端资源 + 嵌入 + 单二进制（插件 chunk 待接入） | 可用 |

目标单二进制构建：

```text
前端 + 插件 chunk
  → copy 到 modules/server/internal/web/dist
  → CGO_ENABLED=0 go build
  → 单二进制
```

## 配置与约定

- `go.work`：Go 多模块入口。
- `ui/package.json`、`ui/pnpm-lock.yaml`、`ui/node_modules`：JS 依赖与包管理。
- `ui/.npmrc`、`ui/.nvmrc`：npm 与 Node 版本配置。
- `ui/pnpm-workspace.yaml`：只保存 pnpm 12 的 `allowBuilds`，不是多包 workspace。
- `ui/components.json`：本地 shadcn registry。
- `.env.example`：Go 运行时环境变量。
- `AGENTS.md`：AI 代理协作规则。
- `templates/`：应用模板元数据。

## 代码放在哪里

| 代码 | 位置 |
| --- | --- |
| 页面、业务组件、API 请求 | `ui/src/` |
| 可复用基础组件 | `ui/ui-library/registry/components/`，再安装到 `ui/src/components/ui/` |
| 插件 Go 代码 | `plugins/<name>/plugin.go` |
| 插件 client 入口 | `ui/src/plugins/<name>/index.tsx`（目标） |
| 插件双端清单 | `plugins/<name>/plugin.json`（目标） |
| 可复用 Go 能力 | `modules/libs/<name>/` |
| 当前部署私有插件 | `extensions/<name>/` |
| 应用模板 | `templates/<name>/` |

不要把业务代码直接写进 `modules/server`；它负责运行时、装配与嵌入资源。