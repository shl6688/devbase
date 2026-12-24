# UBA 解决方案

`solutions/uba` 是场景化应用案例：用一张 ClickHouse 宽表做只读用户行为分析，`server/` 是独立 Go 服务，`web/` 是由同一进程托管的仪表盘。指标口径参考 Umami / Plausible。

## 宽表

`uba.events`，DDL 在 [`server/migrations/clickhouse/00001_events.sql`](server/migrations/clickhouse/00001_events.sql)，启动时由 goose 执行。

| 列 | 说明 |
| --- | --- |
| `event_id` / `site_id` | 事件 UUID / 站点；`siteId` 空=全站 |
| `visitor_id` / `session_id` | 访问者 / 会话 |
| `event_type` / `event_name` | `pageview` / `event`；自定义事件名，pageview 为空 |
| `ts` | `DateTime('UTC')` |
| `url_path` / `url_query` / `page_title` | 页面 |
| `referrer_domain` | 来源；直接访问为空 |
| `utm_source` / `utm_medium` / `utm_campaign` | 投放 |
| `browser` / `os` / `device` / `screen` / `language` | 客户端 |
| `country` / `region` / `city` | 地域 |

排序键 `(site_id, toStartOfHour(ts), session_id, ts)`；分区 `toYYYYMM(ts)`；一行一个事件，维度写入时反范式化。

## 指标

| 指标 | 口径 |
| --- | --- |
| visitors | `uniqExact(visitor_id)` |
| sessions | `uniqExact(session_id)` |
| pageviews | `countIf(event_type='pageview')` |
| events | `countIf(event_type='event')` |
| bounceRate | 只有 1 次 pageview 的 session / 全部 session |
| avgSessionSeconds | 每 session 首末事件时间差均值 |

区间 `[from, to)`；无数据返回 0；去重一律 `uniqExact`；趋势每桶、TopN 每行不可跨桶 / 跨行相加；TopN 剔除空维度。

## 结构

```text
server/
├── api/rest/analytics/       OpenAPI + 生成 handler
├── server/rest/analytics.go  路由与错误映射
├── service/analytics.go      范围 / 枚举校验、granularity、补零
├── dao/events.go             ClickHouse SQL + 指标 / 维度白名单
├── migrations/               cmd/uba 与 cmd/seed 共用
├── cmd/uba/                  装配、探针、UI 托管
└── cmd/seed/                 演示数据
```

`cmd/uba` 按 `server-example` 的架构设计装配（复用其 `server` 包）：`config → migrations → ui.Resolve → server.New → registerAnalytics → App.Mount → serveHealth → Run`。API 不写 SQL，dao 不做校验。

## API

契约在 [`server/api/rest/analytics/openapi.yaml`](server/api/rest/analytics/openapi.yaml)；改完跑 `sh solutions/uba/server/api/rest/analytics/generate.sh`。全部 `GET`，基础路径 `/api/uba/v1`。

| 路径 | 参数 | 返回 |
| --- | --- | --- |
| `/overview` | `siteId`、`from`、`to` | 6 个概览指标 |
| `/timeseries` | `metric`、`granularity`（默认按范围选）、`from`、`to` | 补零后的 `points[]` |
| `/breakdown` | `dimension`、`limit`（默认 10，上限 100） | 按 visitors 排序的 TopN |
| `/realtime` | `windowMinutes`（默认 5，上限 60） | 活跃访客 + 最新事件 |
| `/events` | `name`、`limit`（50/200）、`offset` | 最新事件分页 |

错误统一为 `server-sdk/errors` 封装：

```json
{"error":{"code":"InvalidArgument","message":"request validation failed","details":[{"code":"InvalidArgument","target":"metric","message":"unknown metric"}]}}
```

## 仪表盘

`web/` 是独立 Vite + React + Tailwind 工程，读 `/api/uba/v1/*`：概览卡片、SVG 趋势图、维度 TopN、实时面板、事件表；整页 20s 刷新。组件直接引用 `ui/ui-lib/registry` 源码，图表用标准 SVG，不引图表 / 请求库。

## 运行

```bash
# ClickHouse（示例）
curl https://clickhouse.com/ | sh && ./clickhouse server

# 造数
go -C solutions/uba/server run ./cmd/seed -dsn clickhouse://127.0.0.1:9000 -days 30 -reset

# 构建仪表盘 + 启动
pnpm -C solutions/uba/web build
CLICKHOUSE_DSN=clickhouse://127.0.0.1:9000 PORT=8090 HEALTH_PORT=8091 APP_NAME=uba \
  go -C solutions/uba/server run ./cmd/uba
```

浏览器打开 <http://127.0.0.1:8090/>；`/readyz` 会 ping ClickHouse。

```bash
go -C solutions/uba/server vet ./... && go -C solutions/uba/server test ./...
pnpm -C solutions/uba/web lint
pnpm -C solutions/uba/web typecheck && pnpm -C solutions/uba/web build
```

## 边界

- 只读，无采集接口；演示数据由 `cmd/seed` 生成，真实数据由 ETL 写同一宽表。
- 无漏斗、留存、会话详情、画像、权限；`siteId` 不是租户隔离。
- UTC；范围上限 366 天，timeseries 最多 5000 桶，超出 400。
- 仪表盘单页只读，无路由 / 登录 / 导出 / 自定义报表。
