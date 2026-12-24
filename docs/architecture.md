# 架构

## 1. 结论

devbase 是 **Go 后端 + JS 前端的应用底座**，统一架构和代码风格以提高可读性。默认模块化单体，可按业务边界拆成微服务；两种形态共用同一套分层、契约与前端资产。**进程边界是部署决策，不是架构原则。**

| 形态 | 装配 | 适用 |
| --- | --- | --- |
| 模块化单体（默认） | 1 个进程 + 1 套 UI + 1 个库 | 团队小、跨域事务多、运维预算有限 |
| 微服务 | N 个 module / 进程 + N 套数据 + 网关 / BFF（可选） | 边界稳定、需独立发布 / 扩缩容 / 数据隔离 |

`modules/server-example` 是模板里的基础应用案例：服务端骨架 + 任务 demo，只演示分层与最小装配。`solutions/*` 是场景化应用案例，按真实场景独立成进程；`solutions/uba/server` 是其中之一。业务应用基于 `server-example` 的架构设计与 SDK 组件的最佳实践样例构建，业务各自独立。进程边界不改变按域纵向分层、依赖方向和契约方式。

## 2. 设计原则

| 原则 | 含义 |
| --- | --- |
| 先契约后实现 | REST 先 OpenAPI，gRPC 先 proto；handler 由契约生成，跨服务客户端也应生成（前端当前手工维护） |
| 单向依赖 | solution → server-example → SDK；服务之间不 import 对方内部包 |
| 按域纵向分层 | 每个域固定 api → service → dao；不按层拆服务 |
| 数据所有权 | 只读写自己的库；单体内跨域也不绕过对方 service 直连 dao |
| 骨架与领域分离 | 服务端骨架只管入口、中间件、生命周期、探针、静态托管 |
| 显式失败 | 配置非法、迁移失败在启动期退出，不做半启动 |

## 3. 模块与分层

```text
solutions/*  ──→  server-example  ──→  server-sdk
（业务 / 服务）      （骨架 + demo）       （公共能力）
```

- `server-sdk`：config / errors / dblock / httpx / ui 只用标准库；migrations 引入 goose 与驱动，可整体剥离。
- `server-example/server`：chi router、中间件、`Run`、`App.Mount`；不依赖任何 solution。
- `solutions/*`：自己的契约、领域、dao、迁移与 `cmd`；可独立成进程。
- `ui/ui-lib`：前端组件源；`ui/ui-example` 与 `solutions/*/web` 直接引用源码。

`server` 包是模板里的服务端骨架，当前和 demo 同属 `server-example` module；UBA 直接 import 它属于代码复用细节，底座不把它单独发布成库。

### 3.1 按域纵向分层

| 层 | 位置 | 职责 | 不负责 |
| --- | --- | --- | --- |
| api | REST：`api/rest/<domain>` + `server/rest/<domain>.go`；gRPC：`api/grpc/<domain>` + 生成代码 | 契约、路由 / 注册、编解码、错误映射 | 业务规则、SQL |
| service | `service/<domain>.go` | 校验、领域规则、事务编排 | HTTP 细节、SQL |
| dao | `dao/<domain>.go` | 参数化 SQL、扫描、驱动错误收敛 | 业务规则、HTTP |

- 依赖只向下：api 可调 service / dao（只读直调），service 只调 dao，dao 不反向上层。
- 同层按 domain 平铺，共用一个 package，导出类型带 domain 前缀；只有契约按 domain 建子目录。
- REST 对外；gRPC 只用于应用内服务间，不挂服务端 router，不对外暴露，契约与生成代码同目录入库。
- **dao 是唯一 SQL 出口**：不拼 SQL、不调 ORM；不开事务、不调用另一个 DAO。多表事务在 service。
- 没有第二种存储实现前，不加 `Repository`、工厂或 Unit of Work。

### 3.2 只读直调

没有业务规则的只读查询（统计、聚合、详情）允许 api → dao 跳过 service，SQL 仍只写在 dao；写路径、字段校验、事务仍走 service，跨域调用仍走对方 service。

## 4. 交付形态

### 4.1 模块化单体（默认）

一个进程、一个二进制、一个前端构建；所有域通过 `App.Mount` 共享中间件链、数据库与迁移。跨域调用走对方 service，不跨过 service 直接调 dao；契约保留，作为未来拆分的边界。

### 4.2 微服务

**服务单元**：一个 module + 一个 `cmd` + 一个进程，拥有自己的业务域、库 / schema、迁移、OpenAPI / proto 与探针端口。按业务能力（bounded context）切，不按 api / service / dao 切。

**路由**：对外 `/api/<service>/...`，对内 `/internal/...`。UBA 是例子：`/api/uba/v1/*`、`PORT=8090`、`HEALTH_PORT=8091`。

```text
浏览器
  ├── 各服务托管自己的 UI：service A（UI + /api/a）、service B（UI + /api/b）
  └── 网关 / BFF 托管 shell：/api/a → A、/api/b → B
```

**服务间通信**：

- 对外 REST/OpenAPI；对内 REST 或 gRPC/proto。跨服务客户端应由契约生成，不手写 URL（前端当前仍手工维护）；路径带版本（`/api/<service>/v1/...`），破坏性变更升版本。
- 错误沿用统一封装；`X-Request-Id` 入口生成 / 接收、出站传递，日志带 `service`。
- 超时、重试、幂等键、熔断、outbox 由调用方或部署负责，SDK 不提供。
- 不共享库，不做分布式事务；跨服务一致性用幂等 + 重试 + 补偿或事件（未实现）。

**数据**：每服务自有库 / schema 与迁移；共享实例时独立 database / schema，版本表也隔离；不能读别人的表；迁移随服务启动执行。

**前端**：一个产品一个 shell，相对路径 `/api/<service>/...`；静态产物由 Go、网关或 CDN 托管；优先同源，跨域在边缘处理 CORS。不要默认上微前端。

**治理缺口（未实现）**：

| 能力 | 现状 |
| --- | --- |
| 网关 / BFF | 无；可用服务端骨架 + `httputil.ReverseProxy` 或外部网关 |
| 服务发现 / 配置中心 | 无；用平台 DNS + 环境变量 |
| 认证 / 授权 | 无；`httpx` 只有 Bearer 解析 |
| 链路追踪 / 指标 | 无；只有 request id + `slog` |
| 契约兼容检查 / 前端生成客户端 | 无；UBA 的 `api.ts` 是手工维护的 |
| gRPC 运行时 | 只有契约模板，无服务端 / 客户端装配 |
| 多进程本地编排 | 无；手动设 `PORT` / `HEALTH_PORT` / DSN |

### 4.3 从单体到微服务

**拆分信号**：独立团队 / 变更节奏、资源画像差异、数据或合规隔离、发布被拖住、故障域影响关键业务。

**拆分前**：契约已存在且消费者不 import 内部包；数据已按域隔离、无跨域事务；路由可按前缀切开；配置 / 迁移 / 探针 / CI 可独立跑；超时与重试已就位。

**保持不变**：按域纵向分层、单向依赖、契约先行、错误封装、request id、dao 唯一 SQL 出口。

**反模式**：按 api / service / dao 拆服务；多服务共用一个库；同步调用链拆分布式事务；先上服务网格 / 消息队列 / 配置中心。

## 5. 运行形态

启动顺序固定：读配置 → 迁移 → 解析 UI 目录 → 建 router / 中间件 → 装配领域 → 启动健康探针和业务服务 → 等关闭信号。

- 业务服务基于 chi；领域通过 `App.Mount` 共享中间件链。
- 健康探针独立端口、纯 `net/http`，不经过 chi；监听失败只记日志。
- 迁移在监听前执行；DSN 为空则跳过；每个服务只跑自己的迁移。
- UI 运行时查找，找不到只告警；关闭时 10s 优雅窗口后强制断开。

单进程：一个二进制、一套 UI、一个库。多进程：N 个二进制，端口 / DSN / UI 各自配置；本地并行时不能用相同端口。UBA 用 `8090` / `8091`。

## 6. 请求路径

单体：中间件 → chi → api → service → dao → DB；只读可走 api → dao。探针不进这条链路。

微服务：网关 / BFF 按 `/api/<service>` 反代，传 `X-Request-Id`；目标服务重复同一中间件链与纵向分层。跨进程 request id 需要出站方设置 header，当前没有 helper。

未匹配路由按前端构建回退或 404；`/api/*` 未命中始终 404，避免返回 HTML。

## 7. 关键取舍

| 取舍 | 结论 |
| --- | --- |
| chi | 薄路由与中间件链，handler 仍是标准 `http.Handler`，生成代码不绑框架上下文 |
| goose | 版本表 + forward-only；MySQL 命名锁、SQLite 文件锁、ClickHouse 幂等 DDL；迁移包可剥离 |
| 探针独立端口 | 业务中间件 / 限流变更不影响探针；监听失败不拖垮业务服务 |
| 稳定性参数 | 25s 请求超时、1 MiB 请求体、256 并发、10s 优雅关闭；服务端常量，不开放环境变量 |
| 前端静态托管 | 不嵌入二进制，换 UI 不重编后端；代价是部署要放对目录 |
| 默认单体、按需拆分 | 没有明确团队 / 负载 / 隔离需求时，单体代价更小；边界稳定再拆 |
| 服务治理不进 SDK | 网关、发现、配置中心、消息队列、追踪属于部署 / 平台能力 |

## 8. 错误、日志与可观测性

- 错误统一 `server-sdk/errors` 的 Azure/ARM 封装；未知错误收敛 500，`cause` 只进日志。
- 日志用 `log/slog` 输出 stdout；请求日志带 request id、method、path、status、bytes、duration；panic 由 recoverer 记录。
- 跨进程沿用同一封装；下游 5xx 在网关 / 调用方映射 502 / 503；trace / metrics 未接入。

## 9. 前端架构

前端是“源码资产 + 静态产物”，与后端是两个独立构建单元；`ui/ui-lib` 是唯一组件源，不发布运行时包。

```text
ui/ui-lib              registry 源、主题、cn
   ├─ ui/ui-example    预览站
   └─ solutions/*/web  业务前端
          ↓ build
       dist/            Go / 网关 / CDN 托管
```

一个产品一个 shell；单体由同进程托管 shell + API，微服务由各服务自带 UI 或网关 / BFF 统一托管。表单组件只暴露 `onSubmit`，不绑定后端。

视觉规范见 `DESIGN.md`，工程约束见 `docs/frontend.md`。
