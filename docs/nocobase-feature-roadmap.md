# 对照 NocoBase v3 的能力补齐路线

> 性质：**分析建议，不是已实现清单**。本文只读调研了 `D:\js\projects\nocobase\nocobase`（v3 分支），没有修改它，也没有为 devbase 写任何实现代码。P0–P2 中标注的"成本"是按 1 名熟悉 Go/TS 的开发者 + AI 辅助、含测试与文档估算的人日，不含运维。
>
> 依据：NocoBase 源码路径均相对其仓库根；devbase 的现状均给出本仓库内文件。

## 一、结论

1. **NocoBase v3 已经不是 v2 的"低代码设计器"**。它是"编译期组装 + 贡献式插件 + 统一 API 协议 + 身份/权限/文件/任务底座"。这跟 devbase 的 Go 主运行时 + 双端插件 + 单二进制目标**几乎同构**，可借鉴的是机制，不是它的 npm 包。
2. **真正的差距不在功能数量**，而在三条地基没落地：单二进制静态服务、插件双端链路、API/生命周期/配置契约。先做 P0，否则每加一个业务插件都在还债。
3. **第一批业务能力应是"身份 → 数据 → 文件/任务/通知"**；agents/knowledge 是 NocoBase 的旗舰差异点，但 12 万行 + 动态安装 + 多进程 runner，与单二进制冲突，现阶段不抄。
4. **有 9 处应当反着抄**（见第九节）。NocoBase 的安全缺口已经被逐条定位到代码，devbase 正好可以从第一行就把默认值做对。
5. **交付形态按"零 CGO"硬约束收敛**（见第十节）：SQLite 用纯 Go 驱动，Oracle / SQLCipher / sqlite-vec / PDF 与 OOXML 渲染直接排除。当前 devbase 是 0 个第三方 Go 依赖，引入 SQLite 会是第一个，理由与替代方案要写进 PR。

## 二、参考基准：四个容易误判的事实

| 维度 | NocoBase v3 实际 | 对 devbase 的含义 |
| --- | --- | --- |
| 服务端 | Hono + zod，`packages/app/app-server/src/router/*`；没有 koa 时代的 Application/PluginManager | `net/http` 负责静态与基础路由，P0-2 的可靠性中间件用 chi/httprate；缺少的是那层**协议**（错误体、requestId 规范、重复路由友好报错） |
| 插件装配 | **编译期组合根**：应用在 `server/plugins.ts`、`client/plugins.ts`、`cli/plugins.ts` 里显式 import 并登记；每插件有 `exports["./server"\|"./client"\|"./cli"]` 三个面 | devbase 服务端走编译期是对的；`plugin.json` 应成为三面清单的单一事实来源 |
| 客户端 | React Router 7 + React Query + Base UI；**没有 schema 驱动/区块设计器**（全仓 `SchemaComponent\|useDesigner` 零命中） | 扩展点就是"声明路由/菜单/设置页/图标/服务"，不需要造渲染引擎 |
| 数据层 | knex 之上的 Collection + Repository（`packages/libs/db` 230 个 ts 文件），**不是 ORM**；迁移/种子/任务锁是独立模块 | 抄"连接 + Repository + 迁移/种子 + 任务锁"四件套，别抄它的类型系统 |

### 三处关键不匹配（照搬会翻车）

1. **加载模型不同**：NocoBase 客户端插件是静态 import，跨插件排序靠 `peerDependencies` 与 `after: ['pkg:name']`（构建期全可见）；devbase 计划 `plugins.json` + 运行时 `import()`。devbase 更动态，因此**不能做指针式拓扑排序**（目标 chunk 可能还没下载），只能靠 manifest 的 `order` 与运行时服务 token。
2. **失败策略已定：整体失败**（D4，见第十一节）。区别在于它凭什么成立：NocoBase 靠静态 import 把失败前移到构建期；devbase 靠 `go:embed`——HTML、`plugins.json`、chunk 打进同一个二进制，不存在"新 HTML 配旧 chunk"的版本错位。所以"任一插件加载/注册失败 → 整页启动失败页 + 非零退出"是成立的，代价是部署错误对所有人同时可见。**前提**是不支持二进制之外的第三方 chunk；一旦要支持 `extensions/` 的外置 JS 运行时加载，版本错位就回来了，这个决策必须重新评估。
3. **依赖预算不同**：NocoBase 一个业务插件有 10–40 个 peer 依赖（users 17、knowledge 24、projects 39）；devbase 前端现在只有 React + Base UI，引入 router/query 需要先决策（见第十一节 D3）。

## 三、devbase 现状盘点（约 1200 行源码）

| 能力 | 现状 | 证据 |
| --- | --- | --- |
| Go HTTP 运行时 | 可用：ServeMux、CORS、`/health`、`/api/plugins`、优雅关闭 | `modules/server/app.go` |
| 插件契约 | 只有 `Manifest()` + `Register()`；Runtime 只注入 Logger/Mux/Config | `modules/kernel/plugin/plugin.go` |
| 静态资源 / `go:embed` | 无 | 无 `internal/web` 包 |
| API 协议 | 无：错误体、requestId、限额、超时、重复路由检测都没有，插件各自写 JSON | `modules/server/app.go` |
| 配置 | 只有 6 个环境变量；`DataDir` 读了但没人用 | `modules/kernel/config/config.go` |
| CLI | 只有 `version`/`help`，`build`/`create`/`plugin:*` 全是占位 | `modules/cli/cmd/devbase/main.go` |
| 前端 | 单页 dashboard，无路由、无请求封装、无状态管理 | `ui/src/App.tsx` |
| UI Library | 4 个组件（badge/button/card/dialog）+ 预览站 | `ui/ui-library/registry/` |
| 插件 JS 侧 | 无 client 入口、无 `plugins.json` | `plugins/foundation/` 只有 Go |
| 数据库/鉴权/权限/文件/任务/通知/i18n | 均无 | — |

## 四、优先级总览

| 级别 | 主题 | 项数 | 估算 | 退出条件 |
| --- | --- | --- | --- | --- |
| **P0 地基** | 单二进制、统一协议、生命周期、双端清单、客户端加载器 | 5 | 12–18 人日 | 一个真实二进制能服务全部资源；`foundation` 同时有 Go 与 JS 并能在页面出现 |
| **P1 身份与数据** | 配置/密钥、数据层、登录、授权、任务、用户 | 7 | 18–28 人日 | 能建库、能迁移、能登录、能按角色限制数据 |
| **P2 交付面** | 文件、i18n、通知、库浏览、备份、审计、CLI | 8 | 16–24 人日 | 一个内部应用不写基础设施代码也能交付 |
| **P3 按需** | 实时、API Key、幂等/流、skills 清单 | — | — | 有明确业务触发点再做 |

## 五、P0：先让"平台"成立

> 施工单（需求编号、验收命令、任务拆分）见 [p0-foundation.md](p0-foundation.md)。本节只保留范围与理由。

### P0-1 单二进制静态服务（含运行时配置注入）· 2–3 人日

- **目标**：`/api/*`、`/health` 优先；`/assets/*` 长缓存 + immutable；`/plugins/*` 提供插件 chunk 与 `plugins.json`；其余"document 请求"回落 `index.html`；HTML 里注入一段 `<script id="devbase-runtime" type="application/json">`，把 `config`（客户端可读）与 `public`（服务端发布值）分开。
- **参考**：`packages/app/app-server/src/spa/routes.ts`、`spa/static-assets.ts`、`spa/runtime-html.ts`。
- **落地**：`modules/server/internal/web/`（`embed.FS` + `http.Handler`）；`cmd/devbase` 用 `web.Wrap(app.Handler())` 组合（`modules/server` 不 import 嵌入资源）；构建脚本把 `ui/dist` 与插件产物复制进去（对应 README 里的 `pnpm build:prod`）。
- **验收**：用真实二进制执行 `curl /`、`/assets/<hash>.js`、`/plugins.json`、`/api/plugins`、`/api/不存在`、`/任意深路径`；未知 API 路径必须是 JSON 404，不能被 SPA fallback 吞掉。

### P0-2 API 协议层 · 2–3 人日

- **统一错误体**（照 AIP-193 的分类，客户端只按 `reason` 分支）：

  ```json
  { "error": { "code": 403, "status": "PERMISSION_DENIED", "reason": "USER_READ_DENIED",
               "domain": "users", "message": "...", "localizedMessage": {"locale":"zh-CN","message":"..."},
               "fieldViolations": [{"field":"email","description":"...","reason":"required"}],
               "requestId": "..." } }
  ```

- **配套**：`x-request-id` 入站校验（长度/字符集）并回写；panic → 500 且不泄漏原因；`bodyLimit`/`timeout`/`rateLimit` **默认开启**（不是默认关）；启动期重复路由检测（Go 的 ServeMux 会 panic，要换成带插件 owner 的友好报错）；日志路径用路由模板而非真实 ID。
- **参考**：`src/router/api-error.ts`、`src/router/api-limits.ts`、`src/router/duplicate-routes.ts`、`src/logging/middleware.ts`。
- **落地**：`modules/kernel/api/`（`Error` 类型、`WriteJSON`、中间件、`requestID`），`modules/server` 装配；插件从 `kernel/api` 抛错，不再自己拼 JSON。
- **验收**：每个错误分支都有测试；日志里不出现密码/token/完整路径参数。

### P0-3 服务生命周期与依赖注入 · 2–3 人日

- **Provider 五阶段**：`register → boot → start → ready → shutdown`；非法相位推进直接报错；任一阶段失败 → 立即逆序关闭其余并 `errors.Join`；`start` 之后禁止新增路由/middleware（`assertRoutesMutable`）。
- **解析注入**：`kernel/lifecycle` 提供 `Token[T]` + `Container{Singleton/Resolve/ResolveIfCreated}`；插件之间只经 token 协作，禁止互相 import（这条把现有的"插件间不要 import"从口头约定变成机制）。
- **Runtime 扩展**：`plugin.Runtime` 增加 `DB`、`Cache`、`Jobs`、`Config`（带访问器）字段，先允许为 nil，P1 填实现。
- **参考**：`packages/libs/service-provider/src/{provider.ts,registry.ts,container.ts}`、`src/application/index.ts` 的启动顺序。
- **验收**：故意让第二个 provider 的 `boot` 失败，断言第一个被 `shutdown`、错误可读、进程退出码非 0。

### P0-4 双端清单与同步 · 3–4 人日

- **`plugins/<name>/plugin.json` 成为单一事实来源**：

  ```json
  { "name": "@devbase/plugin-foundation", "version": "0.1.0",
    "server": { "module": ".../plugins/foundation", "factory": "New" },
    "client": { "entry": "ui/src/plugins/foundation/index.tsx", "order": 10 },
    "requires": ["@devbase/plugin-i18n"],
    "capabilities": ["http.route", "client.slot"] }
  ```

- **`devbase plugin:sync`**：扫描 `plugins/*` 与 `extensions/*`，生成 `modules/server/internal/plugins/registry.go` 与 `plugins.json`；**不手写注册表**。
- **`devbase plugin:list|inspect`**：输出 NocoBase 那套可判定状态——`absent / preinstalled / registered / unregistered / inconsistent`，配 issue 码（`PLUGIN_NOT_INSTALLED`、`PARTIALLY_REGISTERED`、`CLIENT_ENTRY_UNEXPECTED`…）。这正好治 devbase 的已知痛点："双端插件只做一半还声称完成"。
- **参考**：`src/plugins/{define.ts,types.ts,registration-state.ts,resolve.ts}`、`app-cli` 的 `plugin` 命令。
- **验收**：删掉 `client.entry` 后 `plugin:inspect` 报 `PARTIALLY_REGISTERED` 且退出码非 0；`pnpm build:prod` 必须先跑 `plugin:inspect`，非 `registered` 一律构建失败——因为运行时已经是整体失败，构建期就是最后一道便宜的关卡。

### P0-5 客户端加载器与最小插件契约 · 4–6 人日

- **加载器（整体失败）**：读 `plugins.json` → 校验（名称唯一、entry 路径合法、与 manifest 的 hash/version 一致）→ 按 `order` 顺序 `import()` → 全部成功后 `start()`。**任一步失败 → 中止启动，渲染启动失败页，不做部分降级。**
- **启动失败页规格**：应用名与版本、失败插件与阶段（manifest 校验 / import / setup / start 之一）、requestId、`重试` 按钮、`复制诊断信息`（脱敏，不含 token）。它本身不能依赖任何插件代码。
- **开发态例外（建议，待确认）**：`import.meta.env.DEV` 下允许失败隔离 + Vite overlay，否则每次存盘出错都要整页刷新，开发无法进行；生产构建一律整体失败。
- **契约**（先窄）：

  ```ts
  // 插件 client 入口：默认导出满足 ClientPlugin 的对象；类型可 import type，不 import 宿主运行时
  export default {
    name: "@devbase/plugin-foundation",
    version: "0.1.0",
    setup(ctx) { /* ctx.slots.register("dashboard.settings", ...) */ },
  } satisfies ClientPlugin;
  ```

- **共享依赖**：用**单一 Vite 多入口构建**（`index.html` + 各插件 `ui/src/plugins/<name>/index.tsx`），`react`/`react-dom` 由 `manualChunks` 产出唯一 vendor chunk，插件 chunk 直接引用；**不用 import map，也不新增 npm 包**。只有将来支持"二进制外发布插件"时才需要 import map。
- **分两步**：5a（slot/headerActions/services/i18n，**不需要 router**）可以立即做；5b（routes + 导航）需先通过 D3。
- **参考**：`packages/app/app-client/src/{plugins.ts,application.ts}`、`packages/templates/app-template-default/client/{plugins.ts,startup.tsx}`。
- **验收**：`pnpm dev` 下 `foundation` 的 slot 出现在页面；在生产构建里故意改坏一个 chunk 的 hash → 出现启动失败页（含插件名、阶段、requestId），点"重试"仍在同一页；修复后重试成功。**不允许白屏，也不允许"其余插件照常"**。

## 六、P1：企业内部应用的准入线

| 项 | 内容 | 成本 | 参考 |
| --- | --- | --- | --- |
| P1-1 配置与密钥 | 分层：代码默认 < 配置文件 < 已声明环境变量；声明式 env 映射（谁读谁声明）；`config init/check`；`dist/variables.json` 部署清单（required/secret/generate）；AES-256-GCM 信封 + HKDF 派生 + key 版本轮转 | 3 | `libs/secrets/src/keyring.ts`、`app-server/src/config/*`、CLI `config variables` |
| P1-2 数据层最小集 | SQLite（**纯 Go 驱动**，见第十节）+ Collection 元数据 + 迁移/种子（含 `__devbase_migration_lock` 心跳与 checksum）+ Repository 最小集（find/findOne/count/create/update/delete/事务/afterCommit）+ **查询 AST**（filter/select/sort/分页，版本化 JSON）+ 字段白名单 + filter 深度预算 | 8–10 | `libs/db`（连接/Repository/迁移锁）、`libs/repository-input`（AST 形状） |
| P1-3 authentication | 密码登录 + 不透明会话令牌（HttpOnly cookie，服务端存储）+ 初始管理员**随机口令且只打印一次** + 首登强制改密 + 按账号失败退避 | 4 | `plugins/app-plugin-authentication`、`libs/session` |
| P1-4 authorization | subject → role → `(resource, action)` 决策；行过滤以 **policy 下推到 Repository** 的唯一接口；字段 allowlist；叠加规则只能收窄 | 5 | `libs/authorization/src/core/*`、`plugins/app-plugin-authorization/server/database/authorizer.ts` |
| P1-5 caching + jobs + scheduler | 进程内 namespace 缓存（TTL + singleflight）；持久化任务（重试**带退避**，NocoBase 的内存实现是立即重入队）；cron 调度；启动期 task lock 保证单实例 | 4 | `libs/caching`、`libs/jobs`、`libs/queue`、`plugins/app-plugin-scheduler` |
| P1-6 users 最小集 | 成员目录、资料、角色分配（授予者只能给出自己已持有的角色）、邀请 token（哈希存储） | 3 | `plugins/app-plugin-users` |
| P1-7 测试骨架 | 进程内起完整应用（临时库 + 临时 storage + 真实登录），CLI 与 HTTP 共用同一套装配 | 2 | `packages/tools/app-testing`、`libs/db-testkit` |

**P1 的关键取舍**：数据层只抄"三层接口（连接 / Repository / 方言 descriptor）+ 迁移锁 + 策略下推"，不抄 NocoBase 的 TS 类型级查询 DSL（Go 里做同样的事会得到一堆笨重 builder）。查询 AST 用显式 `version: 1` 的 JSON，前端编译、后端校验执行——这是**投入产出比最高的一块**，也避免以后引入 ORM。

## 七、P2：能交付真实应用

| 项 | 内容 | 成本 | 参考 |
| --- | --- | --- | --- |
| P2-1 文件 | 本地盘优先，`put/get/delete/exists/signedURL`；上传大小与类型白名单在服务端校验；下载走**会话内签名 URL**，不做永久公开 URL | 4 | `libs/drive`、`plugins/app-plugin-file` |
| P2-2 i18n | 服务端 key→文案 + `Accept-Language` 协商 + fallback；前端 namespace = 插件名，按语言懒加载；`<html lang>` 服务端先写 | 3 | `libs/i18n`、`plugins/app-plugin-i18n` |
| P2-3 通知 | 站内信（收件箱 + 未读计数）+ 邮件（SMTP 首选）；投递结果的**三态**语义（`accepted` / `failed(never\|same_provider)` / `submission_unknown`），后者禁止换通道重试 | 4 | `libs/mailer`、`plugins/app-plugin-notification*` |
| P2-4 数据库浏览 | 只读浏览 collection/字段/记录，复用 P1-2 的元数据与 inspector | 2 | `plugins/app-plugin-database-explorer` |
| P2-5 备份/恢复 | SQLite 单文件 + storage 目录 → tar.gz，manifest 带逐条目 sha256，并支持**外部 sha256 锚点**；恢复要求停机 | 3 | `libs/backup`、CLI `backup *` |
| P2-6 审计日志 | 登录事件 + 写操作（actor/action/resource/before-after 摘要/requestId），与 P0-2 的 requestId 串联；脱敏后落库 | 2 | `app-plugin-users` 的 `logger.info({event, actorId, ...})` 约定 |
| P2-7 CLI 补齐 | 按依赖顺序实现：`plugin:sync/list/inspect` → `config init/check` → `db:apply/rollback` → `backup:create/restore` → `dev` → `create`；统一 `--json` 信封（`{schemaVersion,ok,command,status,result\|error,warnings}`） | 4 | `packages/app/app-cli`、`libs/cli-envelope` |
| P2-8 skills 清单（可选） | 每插件可带 `skills/`，`devbase skills:sync` 生成 `.agents/skills/`。NocoBase 的 `template-print` 零运行时代码、只发 SKILL.md——这是"能力交付形态"的新思路，成本极低 | 1–2 | `plugins/app-plugin-template-print/skills/` |

## 八、明确不抄（附理由）

| 不抄项 | 理由 |
| --- | --- |
| schema 驱动 / 区块设计器 / 拖拽布局 | NocoBase v3 自己已删掉；成本在解析器 + 物料 + 设计器 + 存量迁移，devbase 收益为 0 |
| 运行期动态安装插件 | NocoBase 的 `plugin register` 会 `pnpm add`、改 lockfile、用 TS 编译器改写三个组合根源码；Go 单二进制里只能"生成 registry + 重新编译" |
| `app-host` 多应用宿主 / `releases` | 它们是"进程编排 + 容器 + 制品分发"，单二进制项目没有这个场景 |
| `agents` / `agent-sessions` / `knowledge` / `acp-bridge` | 12 万行、依赖动态下载 adapter、长轮询 runner、向量库（sqlite-vec/pg）；与单二进制 + 无线程池的模型冲突。要差异化走 P2-8 的轻量路径 |
| `mail`（IMAP 全量同步）、`notification-web-push` | Node 生态绑死（imapflow/mailparser、VAPID + SW），首版投入产出比低 |
| `demo-mode`、`template-print` 的运行时代码 | 前者是官方演示站基建；后者根本没有代码，只有文档 |
| MSSQL / Oracle 方言 | Oracle 的 `godror` 必须 CGO + Oracle 客户端库，直接破坏 `CGO_ENABLED=0`；MSSQL 虽有纯 Go 驱动，但优先级低于 PG。先只做 SQLite，PG 视需求 |
| SQLCipher / `sqlite-vec` / 任何需要 C 扩展的 SQLite 能力 | 纯 Go SQLite 加载不了 C 扩展。加密用应用层信封加密（P1-1）替代 SQLCipher；向量检索不做（与"不抄 knowledge"一致） |
| PDF 生成 / OOXML 渲染（`template-print` 的真正实现） | Go 侧要么 CGO（字体、排版库），要么自己解析 OOXML；成本与"内部应用底座"的收益不匹配 |
| `concurrency` 包 | 单进程 Go 的 `sync.Mutex` 足够；真正需要的互斥已由迁移锁和任务锁覆盖 |
| 跨包 provider 拓扑排序（`before/after`） | devbase 的 chunk 可能尚未下载，运行期无法解析指针式依赖；用 manifest `order` + 服务 token 替代 |

## 九、要反着抄的 9 处（安全默认值）

依据本机已有的 [NocoBase v3 安全威胁评估](../../nocobase/security-review-nocobase-v3.md)（`D:\js\projects\nocobase\security-review-nocobase-v3.md`）：

| # | NocoBase 的问题 | devbase 的做法 |
| --- | --- | --- |
| 1 | 新装实例自带公开管理员口令 `admin123`，首登不强制改密（C1） | `config init` 生成随机口令、只打印一次；种子拒绝示例值；首登强制改密 |
| 2 | 全局 `bodyLimit`/`rateLimit`/`timeout` 默认关，`/api/auth/*` 无体上限、登录无按账号节流（H5） | 三个限额**默认开**，登录加失败退避与账号级锁定 |
| 3 | `create` 上数据范围与限制规则不生效（H2） | 授权校验对**所有动作**包含 create；规则校验期拒绝"配了不生效"的组合 |
| 4 | 持 `assign-role` 可给自己授予任意非保护角色（H3） | 授予者只能给出自己已持有的角色；`assertCanAdminister` 必需而非可选 |
| 5 | 文件内容路由是永久公开能力 URL，读路径无 `safeKey`（H1） | 下载走会话内短期签名 URL；`key` 读写两端都做路径校验；不做"私有盘但公开 URL" |
| 6 | 更新/删除的 filter 不过字段白名单（M1）、filter 无深度预算（M3） | 读写统一白名单；AST 加节点/深度预算与默认超时 |
| 7 | WS 允许匿名升级、全局连接上限无按地址配额、Origin 由请求头推导（M4/M5） | 拒绝匿名；按用户配额；Origin 对比配置里的 `publicOrigin` |
| 8 | 备份归档完整性自指，可换自洽归档（M12） | manifest 校验 + **外部 sha256 锚点**；恢复前校验不通过直接拒 |
| 9 | 认证是"逐路由选择加入"，少写一行就是匿名路由（架构判断第 6 节） | 路由注册表启动期断言：没有显式 `public` 标记的路由**必须有认证中间件**；把约定变成启动失败 |

## 十、零 CGO 约束下的选型（硬门槛）

**约束**：生产是单二进制、要能交叉编译、要能跑 `scratch`/distroless 镜像。因此 `CGO_ENABLED=0` 不是偏好，是**构建门槛**——写进 CI，而不是靠自觉：

```bash
# 各 module 分别测（根目录不是 Go module，go build ./... 在 go.work 下会报错）
CGO_ENABLED=0 go -C modules/kernel test ./...
CGO_ENABLED=0 go -C modules/server test ./...
CGO_ENABLED=0 go -C modules/server build -trimpath -ldflags "-s -w" -o ../../.build/bin/devbase-server ./cmd/devbase
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go -C modules/server build ./cmd/devbase
```

当前事实：devbase 现在**没有 `go.sum`**，即 0 个第三方 Go 依赖；本机 `go env CGO_ENABLED` 已是 `0`（Go 1.26.6）。已实测：在 `CGO_ENABLED=0` 下，`modules/server` 的 Windows 构建与 `linux/amd64` 交叉编译（`-trimpath -ldflags "-s -w"`）都成功，后者产物约 6.1 MB。P1-2 引入 SQLite 会是第一个外部依赖，PR 里要写清理由、体积变化（引入前实测一次再写）与替代方案。

**选型原则（五条，按顺序适用）**：

1. **能标准库就标准库**：stdlib 是唯一意义上的"官方"。`net/http`、`embed`、`crypto/*`、`archive/*`、`log/slog`、`testing` 都已覆盖本项目大部分需求。
2. **Go 团队维护的 `golang.org/x/*` 视为准官方**，与 stdlib 同级优先（`x/crypto`、`x/text`、`x/sync`）。
3. **没有官方实现时取"事实标准"**：接口兼容性（`database/sql` driver、`http.Handler`）优先，其次使用广度、维护活跃度、依赖树大小。
4. **维护活跃度看证据，不看宣传**：最近 release、最近提交、open issue 处理、支持的 Go 版本、CI 状态。引入时把 `go list -m -versions <module>` 结果与许可写进 PR。
5. **每个新依赖回答四问**：谁维护 / 最近活动 / 依赖树与许可 / 为什么标准库不行。答不上来就不引。

| 能力 | 首选 | 备选 / 风险 |
| --- | --- | --- |
| SQLite | `modernc.org/sqlite`（纯 Go，实现 `database/sql`；纯 Go 侧使用最广） | `ncruces/go-sqlite3`（wazero WASM，编译快、可换 SQLite 版本，生态较新）。**Go 没有官方 SQLite 绑定**，官方只有 SQLite C 库，所以这里"官方"只能退化为"事实标准 + 维护活跃"。不能加载 C 扩展（SQLCipher、sqlite-vec 排除）；体积/性能低于 CGO 版 |
| 口令哈希 | 标准库 `crypto/pbkdf2` + `crypto/rand`（Go 团队，零依赖） | `golang.org/x/crypto/argon2`（同为 Go 团队，纯 Go）。存储格式带算法前缀，便于以后换 |
| 密钥封装 | 标准库 `crypto/aes` + `cipher.NewGCM` + `crypto/hkdf` | 无备选；可与 NocoBase 的 `nbs1.<ver>.<iv>.<tag>.<ct>` 信封逐字节对齐，敏感列加密也走它（替代 SQLCipher） |
| 时区 | 标准库 `time/tzdata`（`import _`） | 无；`scratch` 镜像必需 |
| CA 根证书 | 系统证书池 | `golang.org/x/crypto/x509roots/fallback`（Go 团队）；只有真的出网（邮件、S3）才需要 |
| 压缩 / 归档 | 标准库 `archive/tar` + `compress/gzip` | 无；备份够用，不引 zstd |
| 静态资源 | 标准库 `net/http` + `embed` + `mime` | 无；P0-1 直接落 |
| 路由 / API 中间件 | `chi` v5.5 + `httprate`（P0-2 已采用） | 标准库 ServeMux 只有基础路由；chi 提供 request ID、恢复、超时、并发，httprate 提供按 IP 限流。依赖树为纯 Go（x/sys、xxh3 等），MIT |
| 实时 | **SSE**（标准库 `http.Flusher`） | `github.com/coder/websocket`（`nhooyr/websocket` 的维护分支，当前最活跃）；`gorilla/websocket` 曾归档后恢复，采用前按四问核验 |
| 邮件 | 标准库 `net/smtp`（STARTTLS 够用） | `wneessen/go-mail`（SMTP 事实标准、维护活跃）；只做 SMTP，不做 IMAP |
| 配置 | 标准库 JSON | `gopkg.in/yaml.v3`（YAML 事实标准）；不引 viper |
| PG / MySQL（按需） | `jackc/pgx`（PostgreSQL 事实标准）、`go-sql-driver/mysql`（MySQL 事实标准） | `lib/pq` 已进入维护模式，**不选**；Oracle 排除 |
| CLI 解析 | 标准库 `flag` | 子命令变复杂后再评估 `spf13/cobra`（事实标准，但依赖树大） |
| 日志 / 测试 | 标准库 `log/slog` + `testing` + `net/http/httptest` | 不引 zap、zerolog、testify |
| 图片 / PDF / Office | **不做** | 见第八节；需要时走外部服务或前端渲染 |

**代价要提前接受**：纯 Go SQLite 的性能与二进制体积都不如 CGO 版，且永远用不了 C 扩展。换来的是 `CGO_ENABLED=0` 的交叉编译、静态链接、`scratch` 镜像和"不会因为基础镜像 libc 版本崩"的确定性——对这个项目的交付形态，这笔交易划算。

> 前端同理（D3 若通过）：路由首选 `react-router`（React Router 团队官方，v7 与 NocoBase 同款），数据层首选 `@tanstack/react-query`（事实标准，NocoBase 同款）。两者都过"四问"。

## 十一、需要先决策的 6 件事

| # | 决策 | 选项 | 影响 |
| --- | --- | --- | --- |
| D1 | SQLite 驱动 | **已定**：`modernc.org/sqlite`（纯 Go 里使用最广；零 CGO 是硬约束，`mattn/go-sqlite3` 出局）。备选 `ncruces/go-sqlite3`，引入时按"四问"复核维护状态 | Go 没有官方 SQLite 绑定，"官方推荐"只能退化为"事实标准 + 维护活跃"；接受体积/性能代价 |
| D2 | 口令哈希 | **已定**：标准库 `crypto/pbkdf2`（Go 团队 = 官方，零依赖）。`x/crypto/argon2` 留作后续可选升级，存储格式预留算法前缀 | 二者都无 CGO；先零依赖，需要更强 KDF 时再换，不返工 |
| D3 | 前端路由与数据层 | 引入 `react-router` + `@tanstack/react-query` / 保持"无路由"只做 slot / 自写极简路由 | 前两个是各自领域的事实标准，且与 NocoBase 同款。AGENTS.md 已精简为行为约束（不列具体依赖），当前口径是"不引入新依赖除非现有能力不够，且先确认"；README 与 architecture 仍把路由/菜单写成"后续补齐"。D3 通过后同步更新这两处即可。P0-5b 与所有页面型插件卡在这里 |
| D4 | 插件失败策略 | **已定：整体失败**。任一插件在 manifest 校验 / import / setup / start 阶段失败 → 中止启动 + 启动失败页 + 非零退出；不做部分降级 | 依据是 `go:embed` 带来的"HTML + 清单 + chunk 同源原子发布"；不支持二进制外 chunk 时成立。服务端本来就是整体失败（编译期注册） |
| D5 | 首期 API 契约 | 只做基础 CRUD / 同时上幂等键 + 乐观锁 + NDJSON 流 | 后补会让前端与插件改两遍 |
| D6 | 是否做 skills 清单 | 做 / 不做 | agent 时代低成本差异化，1–2 人日 |

## 十二、迭代节奏与验收

| 迭代 | 内容 | 可验证产出 |
| --- | --- | --- |
| 1 | P0-1/2/3 | 真实二进制服务 `/`、`/assets/*`、`/plugins.json`、`/api/*`；错误体与 requestId 有测试；provider 失败能逆序收场 |
| 2 | P0-4/5a | `plugin:sync` 生成注册表；`foundation` 带 client 入口在页面出现；坏 chunk 触发启动失败页（不是白屏、不是"跳过"） |
| 3 | P1-1/2 | `config init` 生成密钥与部署清单；`db:apply` 建库；Repository + AST 有集成测试 |
| 4 | P1-3/4/6 | 能登录、能按角色限制读写、越权返回 `PERMISSION_DENIED`；授予者不能越权提权 |
| 5 | P1-5/7 + P2-1 | 定时任务可跑；上传/下载走签名 URL；测试骨架能起完整应用 |

每个迭代结束跑：`pnpm check`、`pnpm build`，加上本迭代新增的 HTTP 断言；涉及前端时补 `pnpm build:web`。**Go 侧的验收一律带 `CGO_ENABLED=0`**（Linux 上默认 `CGO_ENABLED=1` 会悄悄破掉静态链接），命令形式见第十节。前端暂无测试框架，P1-7 之后至少把"启动失败页（含坏 chunk fixture）"与"路由权限"两处补上。

## 十三、证据索引（NocoBase v3）

```text
packages/app/app-server/src/router/api-error.ts          统一错误信封、requestId、未知错误脱敏
packages/app/app-server/src/router/api-limits.ts          限额/超时默认值
packages/app/app-server/src/router/duplicate-routes.ts    启动期重复路由检测
packages/app/app-server/src/spa/{routes,static-assets,runtime-html}.ts  静态服务与配置注入
packages/app/app-server/src/plugins/{define,types,registration-state,resolve}.ts  插件三面契约与状态分类
packages/app/app-server/src/config/*                      配置分层、env 声明、secrets 占位
packages/libs/service-provider/src/{provider,registry,container}.ts  五阶段生命周期
packages/libs/db/{collection,repository,migration,schema}  Collection/Repository/迁移锁
packages/libs/repository-input/src/{build-query,types}.ts  查询 AST 协议
packages/libs/{caching,jobs,queue,drive,mailer,i18n,secrets,backup}  基础设施实现参考
packages/app/app-client/src/{plugins,application}.ts       客户端插件契约与贡献合并
packages/templates/app-template-default/client/{index,startup,plugins}.tsx  客户端启动与插件登记
packages/templates/app-template-default/client/routing/*   路由合并、菜单派生
packages/libs/realtime/src/{protocol,server/service}.ts    主题协议与授权
packages/templates/app-template-default/server/plugins.ts  官方注册顺序（地基顺序）
```

## 十四、与既有文档的关系

- `README.md` 的"后续路线"、`docs/architecture.md` 的"当前实现差距"与本文 P0 重叠：**P0 就是它们的落地顺序**，不新增平行计划。
- 本文第九节应被视为 `AGENTS.md`「已知限制」的补充：安全默认值不是"以后再说"，是 P1 的验收项。
- **D3 一旦通过，只需同步文档表述**：`README.md` 与 `docs/architecture.md` 把路由/菜单列为"后续补齐"，D3 通过后改成已批准的口径即可；AGENTS.md 已精简为行为约束，不再包含具体依赖或路径清单，无需再改。
- 本文不改变任何既有边界（无 `apps/`、无前端多包、`ui/ui-library` 仍是 registry/预览站）。