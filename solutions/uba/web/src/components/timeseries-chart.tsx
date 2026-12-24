import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@ui/components/card";

import type { Metric, Timeseries } from "../api";
import { formatBucket, formatNumber } from "../lib/format";

const METRICS: { value: Metric; label: string }[] = [
  { value: "visitors", label: "访客" },
  { value: "sessions", label: "会话" },
  { value: "pageviews", label: "浏览量" },
  { value: "events", label: "事件" },
];

const WIDTH = 780;
const HEIGHT = 240;
const PADDING = { top: 18, right: 12, bottom: 32, left: 52 };
const TICKS = [0, 0.25, 0.5, 0.75, 1];

export function TimeseriesChart({
  timeseries,
  metric,
  onMetricChange,
  loading,
}: {
  timeseries: Timeseries;
  metric: Metric;
  onMetricChange: (metric: Metric) => void;
  loading: boolean;
}) {
  const points = timeseries.points;
  const plotWidth = WIDTH - PADDING.left - PADDING.right;
  const plotHeight = HEIGHT - PADDING.top - PADDING.bottom;
  const max = Math.max(1, ...points.map((point) => point.value));
  const slot = plotWidth / Math.max(points.length, 1);
  const barWidth = Math.max(3, slot * 0.62);
  const labelEvery = Math.max(1, Math.ceil(points.length / 8));
  const metricLabel = METRICS.find((item) => item.value === timeseries.metric)?.label ?? timeseries.metric;

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 p-4 pb-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>趋势</CardTitle>
          <CardDescription>
            {metricLabel} · {timeseries.granularity === "hour" ? "按小时（UTC）" : "按天（UTC）"}
            {loading ? " · 同步中…" : ""}
          </CardDescription>
        </div>
        <div className="flex flex-wrap gap-1" role="tablist" aria-label="趋势指标">
          {METRICS.map((item) => (
            <button
              key={item.value}
              type="button"
              role="tab"
              aria-selected={metric === item.value}
              onClick={() => onMetricChange(item.value)}
              className={
                metric === item.value
                  ? "rounded-md bg-primary px-3 py-1.5 text-xs font-semibold text-primary-foreground"
                  : "rounded-md px-3 py-1.5 text-xs font-medium text-muted hover:bg-background hover:text-foreground"
              }
            >
              {item.label}
            </button>
          ))}
        </div>
      </CardHeader>
      <CardContent className="p-4 pt-2">
        {points.length === 0 ? (
          <div className="grid h-56 place-items-center text-sm text-muted">该范围内没有数据</div>
        ) : (
          <svg
            viewBox={`0 0 ${WIDTH} ${HEIGHT}`}
            className="h-56 w-full"
            role="img"
            aria-label={`${metricLabel}趋势图`}
          >
            {TICKS.map((ratio) => {
              const y = PADDING.top + plotHeight * (1 - ratio);
              return (
                <g key={ratio}>
                  <line
                    x1={PADDING.left}
                    x2={WIDTH - PADDING.right}
                    y1={y}
                    y2={y}
                    stroke="var(--border)"
                    strokeDasharray={ratio === 0 ? undefined : "3 4"}
                  />
                  <text
                    x={PADDING.left - 8}
                    y={y + 3}
                    textAnchor="end"
                    fontSize={10}
                    fill="var(--muted)"
                  >
                    {formatNumber(Math.round(max * ratio))}
                  </text>
                </g>
              );
            })}

            {points.map((point, index) => {
              const height = (point.value / max) * plotHeight;
              const x = PADDING.left + slot * index + (slot - barWidth) / 2;
              const y = PADDING.top + plotHeight - height;
              const label = formatBucket(point.timestamp, timeseries.granularity);
              const showLabel = index === 0 || index === points.length - 1 || index % labelEvery === 0;

              return (
                <g key={point.timestamp}>
                  <rect
                    x={x}
                    y={y}
                    width={barWidth}
                    height={Math.max(height, point.value > 0 ? 1 : 0)}
                    rx={2}
                    fill="var(--primary)"
                    fillOpacity={0.82}
                  >
                    <title>{`${label} · ${formatNumber(point.value)}`}</title>
                  </rect>
                  {showLabel ? (
                    <text
                      x={x + barWidth / 2}
                      y={HEIGHT - PADDING.bottom + 16}
                      textAnchor="middle"
                      fontSize={10}
                      fill="var(--muted)"
                    >
                      {label}
                    </text>
                  ) : null}
                </g>
              );
            })}
          </svg>
        )}
      </CardContent>
    </Card>
  );
}
