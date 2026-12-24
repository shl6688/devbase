# UBA 仪表盘

`solutions/uba/web` 是 UBA 只读看板：Vite + React 19 + Tailwind 4，数据来自 `solutions/uba/server` 的 `/api/uba/v1/*`。

```text
src/
├── api.ts              # 类型、fetch、错误封装
├── use-dashboard.ts    # 一次并发加载整页
├── App.tsx             # 页头、筛选、区块、20s 轮询
├── components/         # summary-cards / timeseries-chart / breakdown-panel / realtime-panel / events-panel
├── lib/format.ts       # 数字 / 百分比 / 时长 / UTC
└── styles.css          # @import tailwind + ui-lib 主题
```

- 组件从 `ui/ui-lib/registry` 按需 import（`@ui`）；`@/lib/utils` 指向共享 `cn`。
- 图表用标准 SVG；请求用 `fetch` + `AbortController`；时间按 UTC。
- 开发期 5175，`/api` 代理到 8090；生产由 `cmd/uba` 通过 `server-sdk/ui` 托管 `dist/`。

```bash
pnpm -C solutions/uba/web install
pnpm -C solutions/uba/web dev        # 5175，先启动 8090
pnpm -C solutions/uba/web build      # dist/
pnpm -C solutions/uba/web lint
pnpm -C solutions/uba/web typecheck
```

`cmd/uba` 的 UI 查找顺序：`UI_DIR` → 二进制旁 `ui/` → `solutions/uba/web/dist/`；找不到只告警，API 继续可用。
