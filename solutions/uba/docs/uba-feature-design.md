# UBA 特性设计

| 项 | 值 |
| --- | --- |
| 状态 | 已实现 v0.1.0，演示级 |
| 业务域 | 行为分析域（`analytics`），唯一 |
| 形态 | 单进程只读服务 + 单页看板 |
| 代码 | `solutions/uba/server`、`solutions/uba/web` |
| 事实来源 | [`openapi.yaml`](../server/api/rest/analytics/openapi.yaml)、[`00001_events.sql`](../server/migrations/clickhouse/00001_events.sql)、[`dao/events.go`](../server/dao/events.go) |

本文只写实现约束、契约和改动入口；取舍背景见 [`README.md`](../README.md)。

## 1. 领域

UBA 只有一个业务域：行为分析。它把事件数据变成访客 / 会话 / 页面 / 来源 / 客户端 / 地域 / 事件维度的只读指标，通过 API 和看板交付。一个 module、一个进程、一套 `api → service → dao`。

| 能力 | 代码 |
| --- | --- |
| 数据契约、迁移、演示数据 | `server/migrations`、`cmd/seed` |
| 指标与查询 | `service/analytics.go`、`dao/events.go`、`server/rest/analytics.go` |
| 站点范围 | `ResolveRange`、`whereFor` |
| 看板 | `web/src` |
| 运行时 | `cmd/uba`、`server-sdk` |

不属于本域：采集写入、登录授权、站点注册、ClickHouse 运维、网关限流、漏斗 / 留存 / 会话详情 / 画像 / 导出 / 自定义报表 / 缓存预聚合 / TTL / 时区切换。

```text
web/src → GET /api/uba/v1/* → server/rest → service → dao → ClickHouse uba.events
cmd/uba  → migrations → server.New → registerAnalytics → App.Mount
cmd/seed → migrations → ClickHouse
```

## 2. 数据契约

- 一行一个事件；页面浏览与自定义事件共用 `uba.events`，用 `event_type` 区分。
- pageview：`event_type='pageview'`、`event_name=''`；event：`event_type='event'`、`event_name` 非空。
- 时间统一 UTC；`visitor_id` / `session_id` 由写入方生成，本服务不切会话、不做设备指纹。
- 维度写入时反范式化：来源、UTM、浏览器、OS、设备、屏幕、语言、地域直接落在事件行。
- 空串 = 没有值；只追加；`cmd/seed -reset` 用 mutation 删除站点旧数据，仅演示。
- 迁移只前进，文件名 `NNNNN_description.sql`，无 Down。

| 列 | 约束 |
| --- | --- |
| `site_id` | 空串只出现在全站视图；不是租户 / 权限 |
| `visitor_id` / `session_id` | 非空、稳定；空串会被 `uniqExact` 合并 |
| `event_id` | UUID，仅存储，不去重 |
| `ts` | UTC；范围、分桶、排序都用它 |
| `event_type` | 只认 pageview / event；其它值不计 pageviews / events，但影响 visitors、sessions、时长 |
| `url_path` | 不含查询串；`page` 维度用它 |
| `url_query` / `screen` | 只存不查 |
| `referrer_domain` | 空 = 直接访问；breakdown 剔除空值 |
| `utm_*` | 与 referrer 独立；空 = 未投放 |

写入契约：列类型匹配、`ts` UTC、`event_type` 合规、`visitor_id` / `session_id` 非空、多站点时 `site_id` 非空、来源 / UTM / 客户端 / 地域写入前归一化。上游 at-least-once 时自行去重；MergeTree 不去重，重复行会放大指标。

演示数据由 `cmd/seed` 生成：`days*120` 个会话 + 5 个尾部会话，每会话 1–5 页，15% 追加自定义事件，40% 复用访客；30 天约 8,757 事件 / 3,605 会话。

## 3. 指标与规则

| 指标 | 口径 | 注意 |
| --- | --- | --- |
| visitors | `uniqExact(visitor_id)` | 精确去重，内存随基数增长 |
| sessions | 区间内至少一条事件的 `session_id` 去重 | 跨区间会话被截断 |
| pageviews | `countIf(event_type='pageview')` | 不含自定义事件 |
| events | `countIf(event_type='event')` | 不含页面浏览 |
| bounceRate | 只有 1 次 pageview 的会话 / 全部会话 | 自定义事件不影响判定 |
| avgSessionSeconds | 每会话 `dateDiff('second', min(ts), max(ts))` 的均值 | 单事件会话为 0；首末含自定义事件 |

- 区间 `[from, to)`；会话、pageview、时长都只统计区间内事件。
- 无数据返回 0，不返回 404；去重一律 `uniqExact`。
- 趋势每桶、TopN 每行的 visitors / sessions 是该桶 / 该值内去重，**不能跨桶或跨行相加**。
- TopN 剔除空维度；`referrer` 不含直接访问，TopN 合计小于概览正常。
- 未知 `event_type` 不计 pageviews / events，但影响 visitors、sessions、时长。

站点与范围：

- `siteId` 可选，service trim；空 = 全站；大小写敏感；不校验存在性；不是授权边界。
- 无缓存；API 统一 `Cache-Control: no-store`；相同参数重复请求会重复扫描。

看板：

- 全页一个时间范围；6 个请求描述同一个 `[from, to)`。
- 一次筛选变化触发一次整页加载；任一请求失败展示错误并保留旧数据。
- 每 20 秒推进 `now` 整页重拉；无 WebSocket / SSE。
- 范围 24h / 7d / 30d；24h 用小时，7d / 30d 用天。
- 站点默认 `demo`，留空 = 全站；回车 / 应用才生效；只读，无登录 / 路由 / 导出 / 下钻。

## 4. API

- 契约源 `openapi.yaml`；`sh solutions/uba/server/api/rest/analytics/generate.sh` 生成 `api.gen.go`。
- 改契约顺序：OpenAPI → 生成 → handler / service / dao → `web/src/api.ts` → 测试。
- 基础路径 `/api/uba/v1`；全部 `GET`；JSON；无认证；无 ETag。

| ID | 路径 | 参数 | 响应 |
| --- | --- | --- | --- |
| E1 | `/overview` | `siteId`、`from`、`to` | `range` + 6 指标 |
| E2 | `/timeseries` | `siteId`、`metric`、`granularity`、`from`、`to` | `metric`、`granularity`、`points[]` |
| E3 | `/breakdown` | `siteId`、`dimension`、`limit`、`from`、`to` | `dimension`、`items[]` |
| E4 | `/realtime` | `siteId`、`windowMinutes` | `windowMinutes`、`activeVisitors`、`events[]` |
| E5 | `/events` | `siteId`、`from`、`to`、`name`、`limit`、`offset` | `items[]`、`limit`、`offset` |

参数默认与规则：

| 参数 | 默认 | 规则 |
| --- | --- | --- |
| `from` / `to` | `to-7d` / now | `date-time`；`from < to`；跨度 ≤366d |
| `metric` | 必填 | visitors / sessions / pageviews / events |
| `granularity` | 自动 | hour / day；跨度 ≤48h 用 hour；桶数 ≤5000 |
| `dimension` | 必填 | 13 个枚举值 |
| `limit`（E3） | 10 | 1–100 |
| `name`（E5） | 空 | trim；精确匹配 `event_name` |
| `limit`（E5） | 50 | 1–200 |
| `offset` | 0 | ≥0 |
| `windowMinutes` | 5 | 1–60 |

校验顺序：绑定（类型 / 格式 / 必填）→ handler 填默认 → service 范围 → service 能力（metric / granularity / dimension / limit / offset / window / 桶数）。OpenAPI enum 与 minimum / maximum 不保证绑定层拦截，枚举和范围在 service 校验。

错误（统一封装）：

| 错误 | HTTP | code / target |
| --- | --- | --- |
| `ErrInvalidRange` | 400 | InvalidArgument / `from` |
| `ErrRangeTooLong` | 400 | InvalidArgument / `from` |
| `ErrGranularityTooFine` | 400 | InvalidArgument / `granularity` |
| `ErrInvalidMetric` / `ErrInvalidGranularity` / `ErrInvalidDimension` | 400 | InvalidArgument / 对应参数 |
| `ErrInvalidLimit` / `ErrInvalidOffset` / `ErrInvalidWindow` | 400 | InvalidArgument / 对应参数 |
| 其它（含 DAO） | 500 | InternalServerError |

```json
{"error":{"code":"InvalidArgument","message":"request validation failed","details":[{"code":"InvalidArgument","target":"metric","message":"unknown metric"}]}}
```

缺口 / 版本：`siteId` / `name` 无长度上限；无认证；无总数 / 游标（深分页慢）；无 ETag；无 CORS / OpenAPI 文档路由；`api.ts` 手工维护。`/api/uba/v1` 内新增可选参数 / 字段 / 枚举属兼容变更；删字段、改类型、改默认值 / 口径需要 v2 或迁移说明。

## 5. SQL

SQL 只在 [`dao/events.go`](../server/dao/events.go)；API / service 不拼 SQL。表名固定 `uba.events`。

```sql
-- +goose NO TRANSACTION
-- +goose Up
CREATE DATABASE IF NOT EXISTS uba;
CREATE TABLE IF NOT EXISTS uba.events
(
    event_id UUID,
    site_id LowCardinality(String),
    visitor_id String,
    session_id String,
    event_type LowCardinality(String),
    event_name String,
    ts DateTime('UTC'),
    url_path String,
    url_query String,
    page_title String,
    referrer_domain String,
    utm_source LowCardinality(String),
    utm_medium LowCardinality(String),
    utm_campaign String,
    browser LowCardinality(String),
    os LowCardinality(String),
    device LowCardinality(String),
    screen LowCardinality(String),
    language LowCardinality(String),
    country LowCardinality(String),
    region LowCardinality(String),
    city String
)
ENGINE = MergeTree
PARTITION BY toYYYYMM(ts)
ORDER BY (site_id, toStartOfHour(ts), session_id, ts)
SETTINGS index_granularity = 8192;
```

- goose ClickHouse；`NO TRANSACTION`、`IF NOT EXISTS`；并发重复执行安全。
- DSN 不写库名；版本表落默认库；查询用全限定名 `uba.events`。
- `cmd/uba` 与 `cmd/seed` 启动时都跑迁移；只有 Up，回滚靠新迁移或人工。

键：

- `site_id` 首列定位单站点；全站查询失去前缀。
- `toStartOfHour(ts)` 聚合同小时；不解决任意秒级范围。
- `session_id` 让同会话事件靠近；跨小时会分散。
- `ts` 末列保证会话内有序；全局 `ORDER BY ts DESC` 仍可能合并多个块。
- `PARTITION BY toYYYYMM(ts)` 月份裁剪；366 天最多 13 个分区。无二级索引 / 投影 / 物化视图 / TTL。

白名单（用户值只映射到下列表达式，SQL 不拼接用户输入）：

| 类别 | 值 → 表达式 |
| --- | --- |
| metric | visitors → `uniqExact(visitor_id)`；sessions → `uniqExact(session_id)`；pageviews → `countIf(event_type='pageview')`；events → `countIf(event_type='event')` |
| granularity | hour → `toStartOfHour(ts,'UTC')`；day → `toStartOfDay(ts,'UTC')` |
| dimension | page → `url_path`；referrer → `referrer_domain`；source / medium / campaign → `utm_*`；browser / os / device / country / region / city / language → 同名列；event → `event_name` + `event_type='event'` |

查询形态（SQL 细节在 dao）：

- Q1 概览：CTE 取区间事件，按 session 聚合 pageviews / 秒数，再用标量子查询算 6 指标；`if(count()=0,...)` 防零。
- Q2 趋势：`bucket_expr` + `metric_expr`，按 bucket 分组；SQL 只返回非空桶，补零在 service。
- Q3 TopN：维度值 + 三个指标，`visitors DESC, pageviews DESC, value ASC`，`LIMIT ?`；空维度剔除；`dimension=event` 额外加 `event_type='event'`。
- Q4 实时：窗口内 `uniqExact(visitor_id)`；`since=now-windowMinutes`。
- Q5 事件：按 `ts DESC` 取 12 列，`LIMIT ? OFFSET ?`；E4 复用，`name=''`、`limit=20`、`offset=0`。

绑定与安全：

- 值全部 `?`；表名常量；列名 / 指标 / 维度 / 分桶只来自白名单 `switch`；`LIMIT` 也走占位符；不接收排序字段。
- DAO 包装 `fmt.Errorf("uba: ...: %w", err)`；handler 统一映射；`defer rows.Close()` + `rows.Err()`；时间入参 `.UTC()`。
- 写入 SQL 只在 `cmd/seed`（prepared INSERT / mutation 删除），本服务不提供写接口。

性能与语义：

- 月份分区裁剪；单站点用 `site_id` 前缀；全站扫所有相关分区。
- `uniqExact` 精确但占内存；范围 / 点数 / TopN / 页大小 / 窗口上限是成本闸门。
- Q1 多标量子查询，数据量大时改一次聚合或物化视图；Q5 深 offset 线性变慢，看板固定 offset 0。
- 无缓存 / 预聚合；轮询直接打 ClickHouse；前端一次 6 个查询；连接池 8 打开 / 4 空闲。
- 跨区间会话被截断；跳出只看 pageview；趋势桶 / TopN 行不可相加；TopN 剔除空维度；重复行放大指标；空 visitor / session 被合并；`site_id=''` 只在全站可见；`page` 不含查询串；全部 UTC。

## 6. 实现

Service：

```text
ResolveRange(site, from, to, now):
  to = to ?? now; from = from ?? to-7d
  from < to; span <= 366d; return {trim(site), from.UTC(), to.UTC()}
Timeseries:
  granularity ?? (span <= 48h ? hour : day)
  span > 5000*step -> ErrGranularityTooFine
  query -> fillPoints -> > 5000 -> ErrGranularityTooFine
fillPoints:
  start = truncateUTC(from); end = truncateUTC(to-1ns); fill 0
```

- `Breakdown` 校验 dimension / limit；`Events` 校验 limit / offset；`Realtime` 校验 window。
- service 只接收 `Range`、枚举、limit、now；不读 `http.Request`。
- `EventsDAO` 是测试 seam，测试用 fake DAO，不连 ClickHouse。

```go
type EventsDAO interface {
    Overview(ctx, filter) (Overview, error)
    Timeseries(ctx, filter, metric, granularity) ([]Point, error)
    Breakdown(ctx, filter, dimension, limit) ([]BreakdownItem, error)
    ActiveVisitors(ctx, siteID, since, until) (int64, error)
    Events(ctx, filter, name, limit, offset) ([]Event, error)
}
```

DAO 只做 SQL / 绑定 / 扫描；业务校验、事务不在 dao；连接池在 `cmd/uba/analytics.go`；`/readyz` 用 `PingContext`；请求取消与 25s 服务端超时会传到 ClickHouse。

改动入口：

| 改什么 | 改哪里 | 同步 |
| --- | --- | --- |
| 指标 / 维度 / 分桶 | service 枚举、dao 白名单 | OpenAPI → 生成 → `web/src/api.ts` → 测试 |
| API 参数 / 响应 | `openapi.yaml` | 生成 → handler → service → 前端 |
| 表结构 / 索引 | 新迁移 | README 宽表、本文 DDL |
| 查询 SQL | `dao/events.go` | service 规则、测试、性能验证 |
| 看板 / 依赖 / 端口 | `web/src`、`package.json` | `web/README.md`、本文、CI |
| 运行 / 配置 / 探针 | `cmd/uba`、`server-sdk` | README 配置、本文 |

运行：

- 启动：`config.FromEnv` → 校验 `CLICKHOUSE_DSN` → `migrations.Run` → `ui.Resolve` → `server.New` → `registerAnalytics` → 探针 → `Run`。
- `PORT=8090` / `HEALTH_PORT=8091` 是约定；`config` 默认 8080 / 8081，两端口相同会启动失败。
- 业务服务与健康探针独立；探针不经过 chi。服务端中间件：25s 超时、1 MiB 请求体、256 并发（超出 503）。
- UI：`UI_DIR`（必须含 `index.html`）→ 向上 `ui/index.html` → 向上 `solutions/uba/web/dist/index.html`；缺失只 WARN。
- 迁移或 ClickHouse Ping 失败直接退出；运行中掉线 → API 500、`/readyz` 503。
- 静态：`assets/` immutable，其它 `no-cache`；无扩展名回退 `index.html`；`/api/*` 未命中 404。
- 启动即跑迁移，应用账号需要建库 / 建表权限；生产可拆独立迁移任务。

## 7. 前端

```text
Header（范围 tabs / 站点输入 / 应用 / 刷新）
SummaryCards（6）
[TimeseriesChart 2/3 | RealtimePanel 1/3]
BreakdownPanel
EventsPanel
Footer
```

状态：`rangeKey`（默认 7d）、`metric`（visitors）、`dimension`（page）、`eventName`（空）、`siteInput` / `siteId`（demo）、`now`（范围终点 + 20s 轮询）。

一次加载 6 个请求：

| 接口 | 参数 |
| --- | --- |
| `/overview` | siteId, from, to |
| `/timeseries` | siteId, metric, granularity, from, to |
| `/breakdown` | siteId, dimension, limit=10, from, to |
| `/breakdown` | siteId, dimension=event, limit=20, from, to |
| `/realtime` | siteId（window 默认 5） |
| `/events` | siteId, name, limit=30, from, to |

`useDashboard`：

- key = siteId + from + to + metric + granularity + dimension + eventName；key 变则重拉。
- `Promise.all` 并发；`AbortController` 清理；失败保留旧数据，下一次请求开始隐藏旧错误。
- `loading = snapshot.requestKey !== requestKey`；不在 effect 里先置 true。
- 无请求库 / 缓存库 / 状态库 / 路由。

图表与展示：

- 纯 SVG，`viewBox 780x240`，padding 18/12/32/52；5 条 y 刻度；柱宽 `max(3, slot*0.62)`。
- x 标签每 `ceil(n/8)` 个，首尾必显；小时 `HH:00`，天 `MM-DD`，均 UTC。
- 空数据空状态；正值柱最小 1px；`<title>` tooltip。
- 维度只暴露 8 个：page、referrer、source、browser、os、device、country、event；API 支持 13 个。
- 事件表最多 30 条、offset 0；实时面板渲染最多 20 条中的前 6 条。
- 只读：无登录 / 导出 / 下钻 / 任意日期 / 时区选择。
- tabs `role=tablist/tab` + `aria-selected`；SVG `role=img` + `aria-label`；表格用 `th`；错误用 `Alert`。

## 8. 测试与完成

| 层 | 覆盖 |
| --- | --- |
| `dao/events_test.go` | 白名单表达式、`whereFor` |
| `service/analytics_test.go` | 范围、粒度、补零、所有枚举 / limit / window / offset 校验 |
| `server/rest/analytics_test.go` | 默认值、坏范围、错误 target、补零响应、500 映射 |

```bash
go -C solutions/uba/server vet ./...
go -C solutions/uba/server test ./...
pnpm -C solutions/uba/web typecheck
pnpm -C solutions/uba/web lint
pnpm -C solutions/uba/web build
```

未覆盖：真实 ClickHouse 集成、SQL golden、前端单测 / E2E、并发 / 超时 / 限流、鉴权、数据质量。

完成标准：检查全绿；契约改动已重新生成并同步 `api.ts`；SQL 改动在真实 ClickHouse 跑过 E1–E5；新迁移已加且 `cmd/uba` / `cmd/seed` 能启动；README / 本文已同步。

快速验证：

```bash
go -C solutions/uba/server run ./cmd/seed -dsn clickhouse://127.0.0.1:9000 -days 30 -reset
CLICKHOUSE_DSN=clickhouse://127.0.0.1:9000 PORT=8090 HEALTH_PORT=8091 APP_NAME=uba \
  go -C solutions/uba/server run ./cmd/uba
curl -s http://127.0.0.1:8091/readyz
curl -s 'http://127.0.0.1:8090/api/uba/v1/overview?siteId=demo'
```

## 9. 演进与风险

| 方向 | 要点 |
| --- | --- |
| 采集接入 | 批量写 API、schema、鉴权、限流、幂等键 |
| 去重 | ReplacingMergeTree 按 event_id，或写入前去重 |
| 会话表 | 物化会话，避免区间截断 |
| 留存 / 漏斗 | 基于会话 / 事件序列的新端点 / 页面 |
| 站点权限 | 站点表、密钥、按站点授权 |
| 预聚合 / TTL | 小时 / 天聚合、分区 TTL |
| 前端客户端 | OpenAPI 生成，替换手工维护的 `api.ts` |

| 风险 | 影响 | 缓解 |
| --- | --- | --- |
| 单宽表冗余 | 存储 / 写入放大 | 生产评估模型 |
| MergeTree 不去重 | 重复投放放大指标 | 上游幂等；后续去重 |
| 区间截断会话 | 边界日跳出率 / 时长失真 | 会话表 |
| `uniqExact` 内存 | 大范围 / 高基数 OOM | 范围 / 点数上限；预聚合 |
| 全站查询失前缀 | 扫描多站点分区 | 默认站点筛选；限范围 |
| 无认证 | 任意可达者可查 | 网关鉴权；默认绑本机 |
| 无缓存 | 20s 轮询压力 | 预聚合 / 缓存 |
| 无 TTL | 数据无限增长 | 生产加 TTL / 归档 |

已知未修：`web/src/App.tsx` 页脚契约路径少了 `rest/analytics`（应为 `solutions/uba/server/api/rest/analytics/openapi.yaml`）。
