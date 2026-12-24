import { Card } from "@ui/components/card";

import type { Overview } from "../api";
import { formatDuration, formatNumber, formatPercent } from "../lib/format";

interface MetricCard {
  label: string;
  value: string;
  hint: string;
}

export function SummaryCards({ overview }: { overview: Overview }) {
  const cards: MetricCard[] = [
    { label: "访客", value: formatNumber(overview.visitors), hint: "去重 visitor_id" },
    { label: "会话", value: formatNumber(overview.sessions), hint: "去重 session_id" },
    { label: "浏览量", value: formatNumber(overview.pageviews), hint: "pageview 事件" },
    { label: "自定义事件", value: formatNumber(overview.events), hint: "event_type=event" },
    { label: "跳出率", value: formatPercent(overview.bounceRate), hint: "只有 1 次浏览的会话" },
    {
      label: "平均会话时长",
      value: formatDuration(overview.avgSessionSeconds),
      hint: "会话首末事件时间差",
    },
  ];

  return (
    <section aria-label="概览指标" className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6">
      {cards.map((card) => (
        <Card key={card.label} className="p-4">
          <div className="text-xs font-medium uppercase tracking-wide text-muted">{card.label}</div>
          <div className="mt-2 text-2xl font-semibold tabular-nums">{card.value}</div>
          <div className="mt-1 text-xs text-muted">{card.hint}</div>
        </Card>
      ))}
    </section>
  );
}