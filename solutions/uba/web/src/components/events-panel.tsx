import { Badge } from "@ui/components/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@ui/components/card";

import type { Breakdown, EventList } from "../api";
import { formatEventTime } from "../lib/format";

export function EventsPanel({
  events,
  eventNames,
  name,
  onNameChange,
}: {
  events: EventList;
  eventNames: Breakdown;
  name: string;
  onNameChange: (name: string) => void;
}) {
  return (
    <Card>
      <CardHeader className="flex flex-col gap-3 p-4 pb-2 sm:flex-row sm:items-center sm:justify-between">
        <div>
          <CardTitle>最新事件</CardTitle>
          <CardDescription>当前范围内最近 30 条，时间均为 UTC</CardDescription>
        </div>
        <label className="flex items-center gap-2 text-xs text-muted">
          事件
          <select
            value={name}
            onChange={(event) => onNameChange(event.target.value)}
            className="h-8 rounded-lg border border-border bg-card px-2 text-xs text-foreground outline-none focus-visible:ring-2 focus-visible:ring-primary/40"
          >
            <option value="">全部</option>
            {eventNames.items.map((item) => (
              <option key={item.value} value={item.value}>
                {item.value}
              </option>
            ))}
          </select>
        </label>
      </CardHeader>
      <CardContent className="p-0">
        {events.items.length === 0 ? (
          <div className="grid h-32 place-items-center text-sm text-muted">没有匹配的事件</div>
        ) : (
          <div className="overflow-x-auto">
            <table className="w-full min-w-[720px] text-left text-xs sm:text-sm">
              <thead className="border-y border-border bg-background/60 text-xs text-muted">
                <tr>
                  <th className="px-4 py-2 font-medium">时间</th>
                  <th className="px-2 py-2 font-medium">类型</th>
                  <th className="px-2 py-2 font-medium">页面</th>
                  <th className="px-2 py-2 font-medium">来源</th>
                  <th className="px-2 py-2 font-medium">客户端</th>
                  <th className="px-4 py-2 font-medium">国家</th>
                </tr>
              </thead>
              <tbody>
                {events.items.map((event, index) => (
                  <tr
                    key={`${event.sessionId}-${event.timestamp}-${index}`}
                    className="border-b border-border/60 last:border-0"
                  >
                    <td className="whitespace-nowrap px-4 py-2 tabular-nums text-muted">
                      {formatEventTime(event.timestamp)}
                    </td>
                    <td className="px-2 py-2">
                      {event.type === "event" ? (
                        <Badge tone="success">{event.name}</Badge>
                      ) : (
                        <Badge>浏览</Badge>
                      )}
                    </td>
                    <td className="max-w-[220px] truncate px-2 py-2 font-mono">
                      {event.urlPath}
                      {event.pageTitle ? (
                        <span className="ml-2 font-sans text-muted">{event.pageTitle}</span>
                      ) : null}
                    </td>
                    <td className="px-2 py-2 text-muted">
                      {event.referrerDomain === "" ? "直接访问" : event.referrerDomain}
                    </td>
                    <td className="px-2 py-2 text-muted">
                      {event.browser} · {event.os} · {event.device}
                    </td>
                    <td className="px-4 py-2 text-muted">{event.country}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </CardContent>
    </Card>
  );
}