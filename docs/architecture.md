# 架构说明

## 目标

- **Go 是主运行时**：HTTP、插件注册、静态资源服务、生命周期、未来的数据访问都在 Go。
- **生产是单二进制**：前端构建产物与插件 JS 通过 `go:embed` 打进 Go 可执行文件。
- **开发期分离**：Go 只提供 API，Vite 提供前端与插件 JS，支持 HMR/动态更新。
- **插件是双端的**：插件同时包含 Go 与 JS/TS；Go 通过 import/注册表集成，JS 通过 manifest + ESM chunk 加载。
- **组件有独立源**：`ui/ui-library/` 维护 shadcn registry 与预览站，应用保留安装副本。
- **运行时 Go 模块在 `modules/`，插件 Go 模块在 `plugins/`**。

## 两种交付形态

### 生产：单 Go 程序

```text
Browser
  └─ devbase-server (Go)
       ├─ /api/*      plugin routes
       ├─ /health     health
       ├─ /assets/*   embedded app assets
       ├─ /plugins/*  embedded plugin chunks
       └─ /*          index.html (SPA fallback)
```

- `ui/dist/`、`plugins.json`、`plugins/<name>/*.js` 在构建期复制到 `modules/server/internal/web/dist`。
- `modules/server/internal/web` 使用 `//go:embed all:dist`。
- 部署只交付一个二进制和配置，不需要 Node 或静态文件目录。

### 开发：Go + Vite 分离

```text
Browser
  └─ Vite 5173
       ├─ /              React app + plugin entries (HMR)
       ├─ /api/*  ─────> Go 8080
       └─ /health ─────> Go 8080
```

- Go 只提供 API。
- 修改 `ui/src/`（含插件 client 入口）由 Vite HMR 生效，不重编 Go。
- 插件 JS 可独立更新，便于联调。

## 构建与嵌入

```text
pnpm build:prod（目标）
  ├─ ui/dist/                        # 应用 HTML/JS/CSS
  ├─ plugins/<name>/index.js        # 每插件独立 ESM chunk
  └─ plugins.json                   # 插件清单
        │
        ▼
modules/server/internal/web/dist/   # 构建期复制（生成目录，不提交）
        │
        ▼
go -C modules/server build ./cmd/devbase
  //go:embed all:dist → 单二进制
```

约束：

- `go:embed` 只能嵌入 module 目录内的文件，所以必须先把构建产物复制到 `modules/server/internal/web/dist`。
- 嵌入目录是生成物，加入 `.gitignore`。
- 静态服务必须让 `/api/*`、`/health` 优先于 SPA fallback。
- 生产更新 JS 需要重新构建二进制；开发期才支持不重编 Go 的动态 JS。

**当前状态**：Go Server 尚未实现静态资源服务和 `go:embed`，前端仍由 Vite 提供。

## 插件模型

### 目录

```text
plugins/<name>/                    # Go 侧
├── go.mod
├── plugin.go                  # Go 侧
├── plugin.json                # 双端清单
└── shared/                    # 跨端契约（可选）

ui/src/plugins/<name>/             # client 侧
└── index.tsx                  # 默认导出 ClientPlugin
```

### Go 侧

```go
type Plugin interface {
    Manifest() Manifest
    Register(ctx context.Context, runtime *Runtime) error
}
```

- 插件是独立 Go module，只依赖 `modules/kernel`。
- `modules/server/internal/plugins/registry.go` import 并登记 factory。
- 插件通过 `Runtime` 注入 logger、mux、config，不自行启动 HTTP server。
- CLI 后续根据 `plugin.json` 生成注册表。

### JS 侧

参考 NocoBase 的 client plugin，而不是字符串拼接：

1. 每个插件导出 `ClientPlugin` 工厂。
2. 构建为独立 ESM chunk。
3. 生成 `plugins.json`，包含 `name`、`version`、`entry`。
4. 应用启动时读取清单，`import()` chunk，并调用 `ClientRuntime.use()`。
5. `react`、`react-dom`、`@devbase/app-client` 由宿主提供，插件 chunk 不重复打包。
6. 开发期 Vite 直接加载插件源码；生产期从嵌入的 `/plugins/*` 加载。

目标清单：

```json
{
  "plugins": [
    {
      "name": "@devbase/plugin-foundation",
      "version": "0.1.0",
      "entry": "/plugins/foundation/index.js"
    }
  ]
}
```

当前 `ClientRuntime` 只有 `use()` 与 slot 注册；路由、菜单、设置页等扩展点待补。当前插件 `foundation` 也只有 Go 侧。

### 为什么不是拼接

- 拼接会丢失模块边界、懒加载和缓存。
- NocoBase 的插件客户端是独立模块，由 app-client 统一加载。
- ESM chunk + manifest 可以同时服务开发期 Vite 和生产期 `embed.FS`。
- 共享 React 实例，避免多份运行时。

## 与 NocoBase 的关系

| NocoBase | devbase |
| --- | --- |
| `packages/app/app-server` | `modules/server` |
| `packages/app/app-client` | `ui/src/` + 目标 `ClientRuntime` |
| `packages/app/app-cli` | `modules/cli` |
| `packages/plugins/*`（client + server） | `plugins/*`（Go）+ `ui/src/plugins/*`（client） |
| `package.json#nocobase` | `plugin.json`（目标） |
| shadcn `ui-library` | `ui/ui-library/` |
| 运行时 npm 安装 | Go 编译期注册 + JS 构建期嵌入 |
| 多 npm 包客户端 | 单一 React 应用 + 插件 ESM chunk |

保留：应用运行时 + 可安装插件 + 统一 UI 组件。
裁剪：每插件独立 npm 包、运行时动态安装、Node 服务端。

## 目录

```text
devbase/
├── ui/                             # JS 应用与包管理
│   ├── src/                        # React 应用
│   ├── ui-library/                 # registry + 预览站
│   ├── components.json
│   ├── .npmrc
│   ├── .nvmrc
│   ├── index.html
│   ├── package.json
│   ├── pnpm-lock.yaml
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
├── package.json                    # 根编排脚本
│
├── go.work
├── modules/
│   ├── kernel/                     # 插件契约、注册表、配置
│   ├── app/
│   │   ├── server/                 # HTTP 运行时、静态资源服务
│   │   └── cli/
│   └── server/
│       └── internal/web/dist/      # 构建期嵌入（目标，生成）
│
├── templates/                       # 应用模板元数据
├── docs/                           # 架构、项目结构
└── .github/
```

## Go 模块图

```text
modules/server
├── modules/kernel
└── plugins/foundation
    └── modules/kernel

modules/cli       独立模块，后续读取 plugin.json
```

- 开发期通过 `go.work` 连接。
- 本地依赖写 `require` + `replace`，脱离 workspace 也能构建。
- 插件不依赖 `modules/server`。

## 服务端生命周期

1. `modules/server/cmd/devbase` 读取配置。
2. 创建 `plugin.Registry`，登记编译期插件 factory。
3. `app.New` 创建 `http.ServeMux` 和 `plugin.Runtime`。
4. 逐个实例化插件，调用 `Manifest()` 与 `Register()`。
5. 注册 API、静态资源与 SPA fallback（目标）。
6. `app.Run` 监听端口，收到信号后优雅关闭。

`Runtime` 当前提供 `Logger`、`Mux`、`Config`、`AppName`、`AppVersion`。数据库、缓存、事件总线后续也通过 `Runtime` 注入。

## 前端边界

- 前端只有一个 React + Vite 应用，位于 `ui/`。
- Tailwind 4 + Base UI + shadcn registry。
- 页面、业务组件、请求封装在 `ui/src/`。
- `ui/ui-library/registry` 是组件源，`ui/src/components/ui` 是安装副本。
- 插件 JS 不单独发 npm 包，作为 ESM chunk 进入同一应用。

## 请求链路

生产：

```text
Browser
  └─ devbase-server
       ├─ /api/*    ──> plugin routes
       ├─ /health   ──> health
       ├─ /plugins/* ──> embedded chunks
       └─ /*        ──> index.html
```

开发：

```text
Browser
  └─ Vite 5173
       ├─ /        app + plugin HMR
       ├─ /api/*   ──> Go 8080
       └─ /health  ──> Go 8080
```

## 当前实现差距

- `go:embed` 静态资源服务已实现（应用资源；插件 chunk 未接入）。
- API 中间件已切到 chi + httprate：request ID、panic 恢复、并发限制、限流、超时（504）、请求体上限（413）；统一错误信封与 OpenAPI 契约待补。
- 插件 `plugin.json`、client 入口、JS 构建与 loader 未实现。
- `plugins.json` 生成与插件 chunk 构建未实现。
- 生产单二进制构建已可用（`pnpm build:prod`；插件 chunk 未接入）。
- 开发期分离部署已可用。
- UI Library 已可用。

详见 [project.md](project.md) 与 [plugin-development.md](plugin-development.md)。