import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@ui/components/card";

import type { Breakdown, Dimension } from "../api";
import { formatNumber } from "../lib/format";

const DIMENSIONS: { value: Dimension; label: string }[] = [
  { value: "page", label: "页面" },
  { value: "referrer", label: "来源域名" },
  { value: "source", label: "投放渠道" },
  { value: "browser", label: "浏览器" },
  { value: "os", label: "操作系统" },
  { value: "device", label: "设备" },
  { value: "country", label: "国家" },
  { value: "event", label: "事件" },
];

export function BreakdownPanel({
  breakdown,
  dimension,
  onDimensionChange,
}: {
  breakdown: Breakdown;
  dimension: Dimension;
  onDimensionChange: (dimension: Dimension) => void;
}) {
  const max = Math.max(1, ...breakdown.items.map((item) => item.visitors));

  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 p-4 pb-2">
        <div>
          <CardTitle>维度 TopN</CardTitle>
          <CardDescription>按访客数排序，最多 10 项</CardDescription>
        </div>
        <div className="flex flex-wrap gap-1" role="tablist" aria-label="维度">
          {DIMENSIONS.map((item) => (
            <button
              key={item.value}
              type="button"
              role="tab"
              aria-selected={dimension === item.value}
              onClick={() => onDimensionChange(item.value)}
              className={
                dimension === item.value
                  ? "rounded-md bg-primary px-2.5 py-1 text-xs font-semibold text-primary-foreground"
                  : "rounded-md px-2.5 py-1 text-xs font-medium text-muted hover:bg-background hover:text-foreground"
              }
            >
              {item.label}
            </button>
          ))}
        </div>
      </CardHeader>
      <CardContent className="p-4 pt-2">
        {breakdown.items.length === 0 ? (
          <div className="grid h-40 place-items-center text-sm text-muted">该范围内没有数据</div>
        ) : (
          <ul className="space-y-1.5">
            {breakdown.items.map((item) => (
              <li
                key={item.value}
                className="relative overflow-hidden rounded-lg border border-border/60 bg-background/50"
              >
                <div
                  aria-hidden
                  className="absolute inset-y-0 left-0 bg-primary/10"
                  style={{ width: `${(item.visitors / max) * 100}%` }}
                />
                <div className="relative flex items-center justify-between gap-3 px-3 py-2">
                  <span className="truncate font-mono text-xs sm:text-sm">{item.value || "(空)"}</span>
                  <span className="shrink-0 text-xs tabular-nums text-muted">
                    访客 {formatNumber(item.visitors)} · 浏览 {formatNumber(item.pageviews)}
                  </span>
                </div>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}