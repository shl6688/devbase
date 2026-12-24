import { useEffect, useMemo, useState } from "react";

import { Alert, AlertDescription, AlertTitle } from "@ui/components/alert";
import { Badge } from "@ui/components/badge";
import { Button } from "@ui/components/button";
import { Card } from "@ui/components/card";
import { Input } from "@ui/components/input";

import {
  granularityFor,
  rangeFor,
  type Dimension,
  type Metric,
  type RangeKey,
} from "./api";
import { BreakdownPanel } from "./components/breakdown-panel";
import { EventsPanel } from "./components/events-panel";
import { RealtimePanel } from "./components/realtime-panel";
import { SummaryCards } from "./components/summary-cards";
import { TimeseriesChart } from "./components/timeseries-chart";
import { cn } from "@/lib/utils";
import { useDashboard } from "./use-dashboard";

const RANGES: { value: RangeKey; label: string }[] = [
  { value: "24h", label: "24 小时" },
  { value: "7d", label: "7 天" },
  { value: "30d", label: "30 天" },
];

// Realtime and the rest of the page share one fetch pass; polling the whole
// page keeps every panel on the same window without a second code path. A new
// `now` also moves the range forward, so the effect refetches exactly once.
const REFRESH_INTERVAL = 20_000;

export default function App() {
  const [rangeKey, setRangeKey] = useState<RangeKey>("7d");
  const [metric, setMetric] = useState<Metric>("visitors");
  const [dimension, setDimension] = useState<Dimension>("page");
  const [eventName, setEventName] = useState("");
  const [siteInput, setSiteInput] = useState("demo");
  const [siteId, setSiteId] = useState("demo");
  const [now, setNow] = useState(() => new Date());

  const range = useMemo(() => rangeFor(rangeKey, now), [rangeKey, now]);
  const { data, loading, error } = useDashboard({
    siteId,
    range,
    metric,
    granularity: granularityFor(rangeKey),
    dimension,
    eventName,
  });

  useEffect(() => {
    const timer = window.setInterval(() => {
      setNow(new Date());
    }, REFRESH_INTERVAL);

    return () => window.clearInterval(timer);
  }, []);

  const applySite = () => {
    const next = siteInput.trim();
    if (next !== siteId) {
      setSiteId(next);
    }
  };

  return (
    <main className="mx-auto flex w-full max-w-[1400px] flex-col gap-5 px-5 py-8">
      <header className="flex flex-col gap-4 lg:flex-row lg:items-end lg:justify-between">
        <div>
          <div className="flex items-center gap-2 text-xs uppercase tracking-[0.18em] text-muted">
            <span>DevBase</span>
            <span aria-hidden>·</span>
            <Badge tone="success">UBA demo</Badge>
          </div>
          <h1 className="mt-2 text-3xl font-semibold tracking-tight">用户行为分析</h1>
          <p className="mt-1 text-sm text-muted">
            站点 <span className="font-mono">{siteId || "全部"}</span> · 数据来自 ClickHouse 宽表
            <span className="font-mono"> uba.events</span>
            {loading && data !== null ? <span className="ml-2">同步中…</span> : null}
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div
            className="flex rounded-lg border border-border bg-card p-1"
            role="tablist"
            aria-label="时间范围"
          >
            {RANGES.map((item) => (
              <button
                key={item.value}
                type="button"
                role="tab"
                aria-selected={rangeKey === item.value}
                onClick={() => setRangeKey(item.value)}
                className={cn(
                  "rounded-md px-3 py-1.5 text-xs font-semibold",
                  rangeKey === item.value
                    ? "bg-primary text-primary-foreground"
                    : "text-muted hover:bg-background hover:text-foreground",
                )}
              >
                {item.label}
              </button>
            ))}
          </div>

          <Input
            value={siteInput}
            onChange={(event) => setSiteInput(event.target.value)}
            onKeyDown={(event) => {
              if (event.key === "Enter") {
                applySite();
              }
            }}
            placeholder="站点 id，留空为全部"
            aria-label="站点 id"
            className="h-9 w-44"
          />
          <Button variant="secondary" size="sm" onClick={applySite}>
            应用
          </Button>
          <Button
            variant="secondary"
            size="sm"
            onClick={() => setNow(new Date())}
            disabled={loading}
          >
            {loading ? "刷新中…" : "刷新"}
          </Button>
        </div>
      </header>

      {error !== null ? (
        <Alert variant="destructive">
          <AlertTitle>接口请求失败</AlertTitle>
          <AlertDescription>
            {error}
            <span className="ml-1">
              确认 UBA 服务已在 8090 端口启动，且 ClickHouse 可用。
            </span>
          </AlertDescription>
        </Alert>
      ) : null}

      {data === null ? (
        <Card className="grid min-h-64 place-items-center p-10 text-sm text-muted">
          {loading ? "正在加载演示数据…" : "没有可显示的数据。"}
        </Card>
      ) : (
        <div className="flex flex-col gap-5">
          <SummaryCards overview={data.overview} />

          <section className="grid gap-4 xl:grid-cols-3">
            <div className="xl:col-span-2">
              <TimeseriesChart
                timeseries={data.timeseries}
                metric={metric}
                onMetricChange={setMetric}
                loading={loading}
              />
            </div>
            <RealtimePanel realtime={data.realtime} />
          </section>

          <BreakdownPanel
            breakdown={data.breakdown}
            dimension={dimension}
            onDimensionChange={setDimension}
          />

          <EventsPanel
            events={data.events}
            eventNames={data.eventNames}
            name={eventName}
            onNameChange={setEventName}
          />
        </div>
      )}

      <footer className="pb-4 text-xs text-muted">
        只读演示：漏斗 / 留存 / 会话详情不在本期范围 · 时间均为 UTC · 接口契约见
        <span className="font-mono"> solutions/uba/server/api/openapi.yaml</span>
      </footer>
    </main>
  );
}
