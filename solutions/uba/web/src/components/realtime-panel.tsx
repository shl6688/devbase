import { Badge } from "@ui/components/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@ui/components/card";

import type { Realtime } from "../api";
import { formatRelative } from "../lib/format";

export function RealtimePanel({ realtime }: { realtime: Realtime }) {
  return (
    <Card className="flex flex-col">
      <CardHeader className="flex flex-row items-center justify-between gap-2 p-4 pb-2">
        <div>
          <CardTitle>实时</CardTitle>
          <CardDescription>过去 {realtime.windowMinutes} 分钟</CardDescription>
        </div>
        <Badge tone="success">live</Badge>
      </CardHeader>
      <CardContent className="flex flex-1 flex-col p-4 pt-2">
        <div className="flex items-end gap-2">
          <span className="text-4xl font-semibold tabular-nums">{realtime.activeVisitors}</span>
          <span className="pb-1 text-xs text-muted">活跃访客</span>
        </div>

        {realtime.events.length === 0 ? (
          <p className="mt-4 text-xs text-muted">窗口内暂无事件</p>
        ) : (
          <ul className="mt-4 space-y-2">
            {realtime.events.slice(0, 6).map((event, index) => (
              <li key={`${event.sessionId}-${event.timestamp}-${index}`} className="flex items-center gap-2 text-xs">
                <span className="w-14 shrink-0 tabular-nums text-muted">
                  {formatRelative(event.timestamp)}
                </span>
                {event.type === "event" ? (
                  <Badge tone="success" className="shrink-0">
                    {event.name}
                  </Badge>
                ) : (
                  <Badge className="shrink-0">浏览</Badge>
                )}
                <span className="truncate font-mono text-foreground/80">{event.urlPath}</span>
              </li>
            ))}
          </ul>
        )}
      </CardContent>
    </Card>
  );
}
