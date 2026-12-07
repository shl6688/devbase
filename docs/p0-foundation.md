# P0 地基特性清单（可执行版）

  > 状态：**P0-1 已实现；P0-2 部分实现**（chi 中间件已接入，统一错误信封与 OpenAPI 契约待补）；P0-3…P0-5 仍是设计。本文件把 [能力补齐路线](nocobase-feature-roadmap.md) 的 P0 五件事拆成可验收的需求项与任务，是 P0 期间的施工单。
>
> 范围声明：P0 只做"让平台成立"的地基，**不含**数据库、鉴权、权限、文件、任务队列；前端路由/数据层依赖 D3 决策（见第八节）。
>
> 刷新记录：已并入近期已定决策——零 CGO、插件失败整体失败（D4）、插件前端统一叫 client、单次 Vite 多入口构建、`client` 入口默认导出对象（无运行时辅助函数）。

## 零、术语（避免"组件"歧义）

| 术语 | 含义 | 不是什么 |
| --- | --- | --- |
| **client 组件** | 插件 `ui/src/plugins/<name /` 里导出的普通 React 组件（如 `FoundationCard`），由插件的 `setup(ctx)` 注册进宿主插槽，最终渲染在宿主页面树内 | 不是 npm 包、不是 Web Component、不新建 React 根、不挂 Shadow DOM |
| **ClientPlugin** | 插件 client 入口**默认导出**的对象 `{ name, version, setup(ctx) }`，类型上满足 `ClientPlugin` 接口（纯类型，无运行时辅助函数） | 不是 Go 侧的 `plugin.Plugin`，两者同名不同物 |
| **插槽 slot** | 宿主开放的命名插入点（P0 只有 `dashboard.settings`），插件向其中注册渲染函数 | 不是自由挂载 DOM，也没有多插件优先级链 |
| **ui-library 组件** | `ui/ui-library/registry` 里的可复用基础 UI（button/card/dialog），安装副本在 `ui/src/components/ui` | 与 client 组件不同层：前者是物料，后者是插件贡献的业务 UI |

## 一、P0 完成定义（DoD）

P0 结束必须同时满足：

1. **单二进制**：一个二进制服务 `/`、`/assets/*`、`/plugins.json`、`/plugins/*`、`/api/*`，未知非 API 路径回落 `index.html`。
2. **双端插件跑通**：`plugins/foundation` 同时有 Go 路由与 client 组件，client 组件在页面插槽里可见。
3. **协议统一**：所有 `/api` 响应（含错误）走同一信封，带 `x-request-id`；限额与超时默认生效。
4. **生命周期**：插件/服务按 `register → boot → start → ready` 启动，失败逆序关闭并以非零码退出。
5. **构建门槛**：`CGO_ENABLED=0` 与 `plugin:inspect` 都进了构建/CI，不满足不产出。
6. **可回归**：第十节的验收清单能逐条执行。

完成时同步更新：`README.md`「当前状态」表、`docs/architecture.md`「当前实现差距」、`docs/project.md` 的构建表。PR 模板里的勾选项已覆盖，不改。

### 已定基线（不再作为开放问题）

| 决策 | 结论 | 落在本文哪里 |
| --- | --- | --- |
| CGO | 零 CGO，构建/CI 一律 `CGO_ENABLED=0` | P0-1.6、任务 18 |
| 插件失败策略 | **整体失败**（D4）：manifest 校验 / import / setup / start 任一步失败 → 中止启动 + 启动失败页，不做部分降级 | P0-5.2、P0-5.8 |
| 命名 | 插件前端统一叫 **client**：`ui/src/plugins/<name /`、`ClientPlugin`、`client.entry`（指向 UI 路径）、`client.slot` | 全文 |
| 构建模型 | 单次 Vite 多入口（应用 + 各插件 client 入口），`manualChunks` 产出唯一 vendor chunk，**不用 import map** | P0-5 构建模型 |
| 契约形态 | client 入口**默认导出**满足 `ClientPlugin` 的对象；不提供运行时辅助函数，也不 import 宿主运行时 | P0-5.4、契约草案 |
| 嵌入装配 | `go:embed` 落在 `modules/server/internal/web`；`cmd/devbase` 用 `web.Wrap(app.Handler())` 组合，`modules/server` 不 import 嵌入资源 | P0-1 |

依赖库（SQLite 纯 Go 驱动、标准库口令哈希等）属于 P1 范围，只在路线文档里定，本文不重复。

## 二、范围边界

| 类型 | 内容 |
| --- | --- |
| **P0 内** | P0-1…P0-5、CI 门槛、上述文档同步 |
| **P0 外** | 数据库/迁移、登录/会话、权限、文件、任务/定时、通知、i18n 完整链路、动态安装、`extensions/` 外置 JS 运行时加载、前端路由（D3 未定） |
| **不应顺手做** | 不改 `modules/kernel` 的既有插件契约语义（只做加法）、不引入 Go Web 框架/ORM/DI 框架、不新增 `apps/`、`packages/`、第二套前端工程 |

## 三、P0-1 单二进制静态服务

### 需求

| ID | 需求 | 验收 |
| --- | --- | --- |
| P0-1.1 | `modules/server/internal/web` 用 `//go:embed all:dist` 嵌入构建产物，导出 `Handler()` | 单元测试：`GET /assets/x.js` 命中、`GET /` 返回 index |
| P0-1.2 | 路由优先级：`/health`、`/api/*` → `/plugins/*`、`/plugins.json` → `/assets/*` → 其他 document 请求回落 index | 未知 API 路径必须是 JSON 404，不能被 SPA 吞 |
| P0-1.3 | 缓存头：HTML `no-cache`；`/assets/*` `public, max-age=31536000, immutable`；`/plugins.json` `no-cache` | `curl -I` 检查 |
| P0-1.4 | 运行时配置注入：在首个 `<script type="module" ` 前插入 `<script id="devbase-runtime" type="application/json" ` | 页面能读到；无 secret |
| P0-1.5 | 安全：只服务 embed FS 内真实存在的文件；`..`/编码绕过直接 404；不提供目录列表；`Content-Type` 由扩展名决定 | 测试用例覆盖 `..%2f`、`//`、大小写 |
| P0-1.6 | 构建：`pnpm build:prod` = `build:web`（P0-5 之后同一次构建含插件 chunk 与 `plugins.json`）+ 复制到 `internal/web/dist` + `go build` | `CGO_ENABLED=0 pnpm build:prod` 产出单二进制 |
| P0-1.7 | **干净检出可编译**：`//go:embed all:dist` 在 `dist/` 不存在或为空时会让 `go build` 直接失败，必须提交一个占位文件（`dist/PLACEHOLDER`）；`.gitignore` 改成"忽略 `dist/*` 但保留占位"，构建脚本清理时保留它 | 删除生成物后 `go -C modules/server build` 仍成功 |

### 运行时配置注入的形状

```html
<script id="devbase-runtime" type="application/json" 
  {"version":1,"config":{"app.name":"devbase","app.version":"0.1.0","app.environment":"production"},
   "public":{"apiBasePath":"/api","pluginsManifest":"/plugins.json"}}
</script 
```

规则：

- `config` 只放**客户端可读**的白名单字段；`public` 由服务端计算，两者严格分开（参考 NocoBase `config.get` / `config.public.get`）。
- **禁止**注入任何 secret、token、连接串；测试里断言输出中不含 `secret`、`password`、`token` 键。
- 客户端读取失败时退回默认值，不抛错。

### 存储与命名

```text
modules/server/internal/web/
├── web.go              #go:embed all:dist + Handler
└── dist/               构建期生成，已 gitignore
```

`dist/` 内容：`index.html`、`assets/*`、`plugins.json`、`plugins/<name /index.js`。

**装配边界**：`go:embed` 必须落在 `modules/server/internal/web`（`dist` 与该 package 同一 module）；`modules/server` 只暴露 `Handler()`，由 `cmd/devbase` 组合：

```go
root := web.Wrap(app.Handler())   // /api、/health 直通；其余走静态 → SPA fallback
srv.Handler = root
```

不要在 `modules/server` 里 import 嵌入资源（跨 module 无法 `go:embed`，也会破坏依赖方向）。

### 不做

- 不做 ETag/Last-Modified 协商缓存（嵌入资源随二进制变化，靠 immutable + 内容哈希）。
- 不做 gzip 预压缩（Go 的 `http.ServeContent` 不压缩；需要时在反向代理层做）。
- 不做运行时上传/热替换静态资源。

### 复用与选型（P0-1）

- `go:embed`、`fs.Sub`、`http.ServeContent`、`io/fs` 都是标准库能力，属于复用，不算造轮子；P0-1 **零新增 Go 依赖**。
- 自写部分只保留产品策略：按路径的缓存头、SPA fallback 判定、`/plugins.json` 回退、运行时配置注入。
- 评估过但本次不引入：
  - `statigz`（预压缩 + ETag + `Found()`）：等需要 `.gz`/`.br` 预压缩时再换。
  - `chi` / `httprate`：P0-2 已采用（路由、request ID、超时、panic 恢复、并发/限流）。
  - `securejoin`：只有将来服务二进制外的目录时才需要。

## 四、P0-2 API 协议层

> 已落地：chi 路由、request ID（复用入站并回写）、Recoverer、并发限制（Throttle）、限流（httprate）、超时（Timeout → 504）、请求体上限（413）。
> 待落地：统一错误信封、重复路由友好报错、OpenAPI 契约与代码生成。

### 错误信封（唯一形状）

```json
{
  "error": {
    "code": 403,
    "status": "PERMISSION_DENIED",
    "reason": "USER_READ_DENIED",
    "domain": "users",
    "message": "Developer-facing English sentence.",
    "localizedMessage": { "locale": "zh-CN", "message": "..." },
    "fieldViolations": [{ "field": "email", "description": "...", "reason": "required" }],
    "metadata": { "path": ["email"] },
    "requestId": "5f0c...",
    "httpStatus": 403
  }
}
```

- `status` 取 AIP-193 枚举（`INVALID_ARGUMENT`、`UNAUTHENTICATED`、`PERMISSION_DENIED`、`NOT_FOUND`、`ALREADY_EXISTS`、`RESOURCE_EXHAUSTED`、`INTERNAL`、`UNIMPLEMENTED`、`UNAVAILABLE`、`DEADLINE_EXCEEDED`…），映射到 HTTP 见实现表。
- **客户端只按 `reason` 分支**，`message` 不保证稳定。
- 未识别的错误一律 `500 INTERNAL` + `reason=INTERNAL_ERROR`，**不回显原错误文本**。

### 需求

| ID | 需求 | 验收 |
| --- | --- | --- |
| P0-2.1 | `modules/kernel/api` 提供 `Error` 类型、状态到 HTTP 映射、`WriteError`、`WriteJSON` | 单测覆盖每个状态 |
| P0-2.2 | `x-request-id`：入站长度 ≤255 且匹配 `^[\w\-=.]+$` 才复用，否则新生成 UUIDv4；响应头回写 | 伪造超长/带空格的值 → 被替换 |
| P0-2.3 | panic 恢复 → 500 信封 + 日志带 requestId，进程不退出 | 测试路由 panic 后仍能服务下一个请求 |
| P0-2.4 | 请求体上限：`/api/*` 默认 1 MiB；超限 413 → `INVALID_ARGUMENT` | 大于上限的 POST 返回 413 且 body 完整可关 |
| P0-2.5 | 超时：`/api/*` 默认 15s；超时返回 504 `DEADLINE_EXCEEDED`；`/health` 不在 `/api` 链上，天然豁免 | 慢处理路由 → 504 |
| P0-2.6 | 限流：每 IP 令牌桶，默认 600 req/min，`0` 关闭；`/health` 豁免；超限 429 `RESOURCE_EXHAUSTED` + `Retry-After`。默认值写成配置项，P1-3 登录路由再收紧 | 突发超过阈值 → 429 |
| P0-2.7 | 重复路由检测：注册时按 pattern+method 记录 owner；冲突在启动期报 `plugin X 与 Y 冲突` 并失败 | 两个插件注册同一路由 → 启动失败 |
| P0-2.8 | 访问日志：`requestId`、method、**路由模板**（非真实参数）、status、duration；query/header 按白名单，`password/token/secret/authorization/cookie` 丢弃 | 日志里查不到 ID 与凭据 |

### 中间件顺序（固定）

```text
recover → requestId → accessLog → bodyLimit → timeout → rateLimit → mux(/health, /api/*)
```

说明：`bodyLimit` 必须在任何读取 body 的处理器之前；`timeout` 只回 504 不强制取消写操作（有 DB 后由事务层保证），这点写进注释。

### Go 形态草案

```go
package api

type Status string

const (
    InvalidArgument    Status = "INVALID_ARGUMENT"
    Unauthenticated    Status = "UNAUTHENTICATED"
    PermissionDenied   Status = "PERMISSION_DENIED"
    NotFound           Status = "NOT_FOUND"
    AlreadyExists      Status = "ALREADY_EXISTS"
    ResourceExhausted  Status = "RESOURCE_EXHAUSTED"
    Internal           Status = "INTERNAL"
    DeadlineExceeded   Status = "DEADLINE_EXCEEDED"
)

type Error struct {
    Status     Status
    Reason     string
    Domain     string
    Message    string
    Localized  *LocalizedMessage
    Fields     []FieldViolation
    Metadata   map[string]any
    HTTPStatus int   // 0 = 由 Status 推导
    Cause      error
}
```

## 五、P0-3 生命周期与依赖注入

### 需求

| ID | 需求 | 验收 |
| --- | --- | --- |
| P0-3.1 | `modules/kernel/lifecycle`：`Provider{Name()}` + 可选接口 `Register/Boot/Start/Ready/Shutdown`，宿主用类型断言按需调用 | 只实现 `Boot` 的 provider 也能工作 |
| P0-3.2 | 阶段状态机：非法推进（如未 boot 就 start）直接报错；`start` 后禁止新增路由 | 测试非法顺序 |
| P0-3.3 | 失败语义：任一阶段失败 → 已成功阶段逆序 `Shutdown` → `errors.Join` 返回首个错误；进程退出码 1 | 注入失败 provider，断言关闭顺序 |
| P0-3.4 | 容器：`Token[T]` + `NewToken[T](name)` + `Singleton/Resolve/ResolveIfCreated`（Go 不支持泛型方法，用包级函数） | 重复注册报错；未注册取值报错可读 |
| P0-3.5 | `plugin.Runtime` 扩展：保留 `Logger/Mux/Config/AppName/AppVersion`，新增 `Router`（带 owner 的注册器）、`Services`、`DataDir`；DB/Cache/Jobs 先不出现 | 插件编译期拿到新字段，旧插件不受影响 |
| P0-3.6 | 插件仍是 `Manifest()` + `Register(ctx, rt)`；阶段钩子做**可选方法**，不改既有契约 | `foundation` 不改也能跑 |

### 装配顺序

```text
config → logger → registry(plugins) → lifecycle.Registry
  → 逐个 plugin: Manifest() → Register(rt)（此时只登记路由/服务）
  → bootAll → startAll → readyAll → listen → 等信号 → shutdownAll（逆序）→ 退出
```

### 禁止事项（写进 kernel 文档与插件开发文档）

- 插件不得 `os.Exit`、不得自建 `http.Server`、不得在 `start` 后注册路由。
- 插件之间不得互相 import，只经 `Services` token 协作。
- 插件不得读全局环境变量做业务配置，统一走 `Runtime.Config`。

## 六、P0-4 双端清单与同步

### `plugin.json`（唯一事实来源）

```json
{
  "name": "@devbase/plugin-foundation",
  "displayName": "Foundation",
  "version": "0.1.0",
  "description": "Minimal dual-end plugin.",
  "server": { "module": "github.com/shl6688/devbase/plugins/foundation", "factory": "New" },
  "client": { "entry": "ui/src/plugins/foundation/index.tsx", "order": 10 },
  "requires": [],
  "capabilities": ["http.route", "client.slot"]
}
```

### `plugins.json`（构建产物，运行时清单）

```json
{
  "version": 1,
  "app": { "name": "devbase", "version": "0.1.0" },
  "plugins": [
    {
      "name": "@devbase/plugin-foundation",
      "displayName": "Foundation",
      "version": "0.1.0",
      "order": 10,
      "client": { "entry": "/plugins/foundation/index.js", "css": null, "hash": "sha256-…" },
      "server": { "module": "…/plugins/foundation", "registered": true },
      "capabilities": ["http.route", "client.slot"]
    }
  ]
}
```

### 需求

| ID | 需求 | 验收 |
| --- | --- | --- |
| P0-4.1 | `plugins/foundation/plugin.json` 落地，字段与 `Manifest()` 一致 | 一致性测试通过 |
| P0-4.2 | `devbase plugin:sync` 生成 `modules/server/internal/plugins/registry.go`（带 `Code generated … DO NOT EDIT`）与 `plugins.json` | 删除 registry 后 sync 能复原 |
| P0-4.3 | 状态判定：`absent / preinstalled / registered / unregistered / inconsistent`，issue 码 `MANIFEST_INVALID`、`SERVER_ENTRY_MISSING`、`CLIENT_ENTRY_MISSING`、`REGISTRY_MISMATCH`、`VERSION_MISMATCH`、`DUPLICATE_NAME`、`DEPENDENCY_MISSING` | `inspect` 输出状态 + 码 + 退出码 |
| P0-4.4 | 一致性测试：遍历 `plugins/*/plugin.json`，与 registry 中 `Manifest()` 比对 name/version/capabilities | `pnpm go:test` 覆盖 |
| P0-4.5 | 构建门槛：`build:prod` 先 `plugin:sync` 再 `plugin:inspect`，非 `registered` 直接失败 | 故意改坏 plugin.json → 构建失败 |
| P0-4.6 | CLI `--json` 信封：`{schemaVersion, ok, command, status, result\|error, warnings}`，退出码 2 = 用法错误 | `plugin:list --json` 可被脚本消费 |

## 七、P0-5 客户端加载器与最小契约

### 构建模型（关键决策）

**用一个 Vite 多入口构建**：`ui/index.html` + 各插件 `ui/src/plugins/<name /index.tsx` 作为 entry，共享的 `react`/`react-dom` 由 `manualChunks` 产出 vendor chunk，插件 chunk 自动复用，**不需要 import map**。

```text
vite build
  ├─ index.html                 应用外壳
  ├─ assets/index-<hash .js     应用代码
  ├─ assets/vendor-<hash .js    react/react-dom（唯一一份）
  ├─ plugins/foundation/index.js     插件 chunk（import 指向 vendor）
  └─ plugins.json               generateBundle 阶段生成
```

好处：无 import map、无外部化配置、版本天然一致；代价：改一个插件会重建全部 chunk（生产本来就要重打二进制，可接受）。

**备选**（仅在将来需要"二进制外发布插件"时）：两个独立构建 + import map 注入。本次不做。

### 需求

| ID | 需求 | 验收 |
| --- | --- | --- |
| P0-5.1 | loader 读 `/plugins.json`，校验 version/名称唯一/entry 前缀，按 `order` 顺序 `import()` | 坏清单 → 启动失败页 |
| P0-5.2 | **整体失败**（D4）：任一插件在 manifest 校验/import/setup/start 失败 → 中止启动 → 失败页；不做部分降级 | 坏 chunk → 失败页，无白屏 |
| P0-5.3 | 失败页：应用名/版本、失败插件、阶段、requestId、`重试`、`复制诊断信息`（脱敏）；不依赖任何插件 | 手动破坏 chunk 验证 |
| P0-5.4 | 契约：client 入口**默认导出**满足 `ClientPlugin` 的对象 `{ name, version, setup(ctx) }`；`setup` 内用 `ctx.slots.register` / `ctx.headerActions.register`；`routes?` 留到 D3 | 类型检查通过 |
| P0-5.5 | 宿主插槽：`dashboard.settings`；插件注册组件；**插槽渲染抛错由宿主 error boundary 捕获并转失败页**（不静默、不局部兜底） | foundation 卡片出现在插槽；故意抛错 → 失败页 |
| P0-5.6 | 开发态：Vite 中间件提供 `/plugins.json`（source 入口，`/@fs/...`），生产读嵌入清单 | `pnpm dev` 能加载 foundation client |
| P0-5.7 | 开发态失败策略（**待确认**）：`import.meta.env.DEV` 下允许隔离 + Vite overlay，生产一律整体失败 | 开发时语法错误不整页死 |
| P0-5.8 | 兜底：`index.html` 内联一段不依赖任何 chunk 的最小脚本（监听 `error`/`unhandledrejection`，5s 未挂载则显示静态错误文本 + 重试按钮），覆盖"应用 chunk 本身加载失败" | 断网/改名 app chunk → 仍有可读提示，不是纯白屏 |

### 契约草案

```ts
// import type { ReactNode } from "react";

export interface ClientPluginContext {
  readonly app: { name: string; version: string };
  readonly config: Readonly<Record<string, string  ;
  readonly services: {
    has(token: string): boolean;
    get<T (token: string): T | undefined;
  };
  readonly slots: {
    register(id: string, render: () =  ReactNode): void;
  };
  readonly headerActions: {
    register(id: string, action: { title: string; order?: number; render: () =  ReactNode }): void;
  };
  readonly i18n: { locale: string; t(key: string, vars?: Record<string, string ): string };
}

export interface ClientPlugin {
  readonly name: string;
  readonly version: string;
  setup(ctx: ClientPluginContext): void | Promise<void ;
}

// 插件侧用法（不需要运行时辅助函数，也不 import 宿主包）：
// import type { ClientPlugin } from "@devbase/app-client";
// export default { name: "@devbase/plugin-foundation", version: "0.1.0", setup(ctx) { /* … */ } } satisfies ClientPlugin;
```

类型共享：插件 client 入口在 `ui/src/plugins/<name /`，通过 tsconfig `paths`（`@devbase/app-client` → `ui/src/app-client`）**只 import type**，构建时擦除，运行时不依赖宿主包；插件 client 的源文件要纳入 `pnpm typecheck` 的 include。

### 不做

- 不做路由/菜单/设置页（D3 通过前）；不做插件间 React 上下文注入；不做运行时卸载插件。

## 八、未决项

| # | 事项 | 阻塞内容 | 需要谁决定 |
| --- | --- | --- | --- |
| D3 | 前端路由与数据层 | P0-5 的 `routes?`、所有页面型插件 | 用户。按当前 AGENTS：引入新依赖需先确认；D3 通过前只做 slot/headerActions |
| — | 开发态失败是否隔离（P0-5.7） | 开发体验 | 用户 |
| — | `plugins.json` 的 hash 用内容 sha256 还是构建文件名 | 缓存与校验强度 | 实施时定，默认内容 sha256 |
| — | 限流默认值 600/min 是否合适 | 生产行为 | 实施时按实测调，先写进配置项 |

已定项（CGO、D4、命名、构建模型、契约形态）见第一节「已定基线」，不再重复讨论。

## 九、任务拆分与顺序

依赖顺序即执行顺序；`→` 表示前置。

| # | 任务 | 依赖 | 人日 |
| --- | --- | --- | --- |
| 1 | `kernel/api`：错误类型 + 映射 + `WriteJSON/WriteError` | — | 1 |
| 2 | 中间件：recover / requestId / accessLog / bodyLimit / timeout | 1 | 1.5 |
| 3 | 限流中间件 + 配置项 | 2 | 1 |
| 4 | 路由 owner 注册器 + 重复检测 | 1 | 0.5 |
| 5 | `kernel/lifecycle`：Provider 可选接口 + 状态机 + 容器 | — | 1.5 |
| 6 | `modules/server` 改造成分阶段装配，`Runtime` 扩展 | 4,5 | 1.5 |
| 7 | `internal/web` embed + 静态 handler + SPA fallback（含占位文件、`.gitignore` 调整） | — | 1.5 |
| 8 | 运行时配置注入 | 7 | 0.5 |
| 9 | `plugin.json` schema + foundation 改造 | — | 0.5 |
| 10 | `plugin:sync`（registry.go + plugins.json） | 9 | 1.5 |
| 11 | `plugin:inspect` 状态分类 + issue 码 | 9,10 | 1 |
| 12 | 一致性测试（plugin.json ↔ Manifest ↔ plugins.json） | 9,10 | 0.5 |
| 13 | Vite 多入口构建 + `plugins.json` 生成 | 9 | 1.5 |
| 14 | 客户端 loader + 失败页 | 10,13 | 1 |
| 15 | `ClientPlugin` 类型契约 + slot/headerActions/i18n 注册表 | 14 | 1.5 |
| 16 | 开发态 Vite 中间件 + foundation client 卡片 | 13,15 | 1 |
| 17 | `build:prod` 脚本（sync → inspect → 复制 → 构建） | 7,10,13 | 1 |
| 18 | CI：`CGO_ENABLED=0`、`build:prod`、inspect、冒烟 | 17 | 0.5 |
| 19 | 文档同步（README / architecture / project / plugin-development） | 全部 | 1 |

合计约 **20 人日**（含测试）。路线文档给的 12–18 是粗估，这里按任务细化后取上界；若只算"能跑通"的最小路径（去掉限流、hash 校验、开发态中间件）约 14 人日。

**建议分两个 PR 落地**：

- PR-1（任务 1–8）：协议 + 生命周期 + 静态服务，可独立验收（单二进制能跑，但插件仍是 Go-only）。
- PR-2（任务 9–19）：双端清单 + 客户端加载器 + 构建/CI 门槛。

## 十、验收清单（执行版）

```bash
# 1. 静态检查
pnpm check                       # typecheck + lint + 全部 go test/vet

# 2. 单二进制（Linux 上必须显式关 CGO；Windows PowerShell 先 $env:CGO_ENABLED='0'）
CGO_ENABLED=0 pnpm build:prod
ls -l .build/bin/devbase-server

# 3. 启动并逐项 curl
./.build/bin/devbase-server &
curl -s localhost:8080/health
curl -sI localhost:8080/ | grep -i cache            # no-cache
curl -sI localhost:8080/assets/<hash .js | grep -i cache  # immutable
curl -s localhost:8080/plugins.json | head -c 200
curl -s localhost:8080/api/plugins
curl -s -o /dev/null -w '%{http_code}' localhost:8080/api/nope    # 404，且 body 是 JSON 信封
curl -s -o /dev/null -w '%{http_code}' localhost:8080/any/deep/path  # 200，返回 index.html
curl -sI localhost:8080/assets/../go.mod              # 404

# 4. 错误与限额
curl -s -X POST localhost:8080/api/nope -H 'content-type: application/json' \
     -d '{"a":1}' | jq .error.status                  # NOT_FOUND，带 requestId
# 超 1 MiB 的 body → 413；慢请求 → 504；突发 → 429

# 5. 失败页（D4 整体失败）
# 改名 plugins/foundation/index.js 后重启 → 页面出现失败页，含插件名/阶段/requestId

# 6. 开发态
pnpm dev   # 5173 页面出现 foundation 卡片；8080 /api/foundation/plugins 正常
```

**通过标准**：以上全部符合预期，且日志里检索不到 `password`/`token`/`cookie` 与真实路径参数。

## 十一、风险

| 风险 | 影响 | 缓解 |
| --- | --- | --- |
| Vite 多入口使插件构建强耦合 | 改一个插件重建全部 | 生产本就整包发布；接受 |
| 限流在单实例内存里，多实例不共享 | 扩容后阈值按实例算 | P0 单实例；多实例时换共享存储 |
| 嵌入资源使二进制变大 | 分发体积 | 已有预期；压缩与裁剪留给后续 |
| `plugin:inspect` 依赖生成物同步 | 忘跑 sync 导致不一致 | CI 跑 inspect；一致性测试兜底 |
| 失败页依赖宿主自身代码 | 宿主 chunk 坏则无法显示 | P0-5.8：`index.html` 内联最小兜底脚本（不依赖任何 chunk） |