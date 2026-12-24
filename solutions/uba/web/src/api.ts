// Types and the transport for the /api/uba/v1 endpoints. They mirror
// solutions/uba/server/api/rest/analytics/openapi.yaml; keep both sides in sync.

export type Metric = "visitors" | "sessions" | "pageviews" | "events";

export type Granularity = "hour" | "day";

export type Dimension =
  | "page"
  | "referrer"
  | "source"
  | "medium"
  | "campaign"
  | "browser"
  | "os"
  | "device"
  | "country"
  | "region"
  | "city"
  | "language"
  | "event";

export type RangeKey = "24h" | "7d" | "30d";

export interface TimeRange {
  from: string;
  to: string;
}

export interface Overview {
  range: TimeRange;
  visitors: number;
  sessions: number;
  pageviews: number;
  events: number;
  bounceRate: number;
  avgSessionSeconds: number;
}

export interface TimePoint {
  timestamp: string;
  value: number;
}

export interface Timeseries {
  metric: Metric;
  granularity: Granularity;
  points: TimePoint[];
}

export interface BreakdownItem {
  value: string;
  visitors: number;
  sessions: number;
  pageviews: number;
}

export interface Breakdown {
  dimension: Dimension;
  items: BreakdownItem[];
}

export interface EventRow {
  timestamp: string;
  visitorId: string;
  sessionId: string;
  type: string;
  name: string;
  urlPath: string;
  pageTitle: string;
  referrerDomain: string;
  country: string;
  browser: string;
  os: string;
  device: string;
}

export interface Realtime {
  windowMinutes: number;
  activeVisitors: number;
  events: EventRow[];
}

export interface EventList {
  items: EventRow[];
  limit: number;
  offset: number;
}

const BASE = "/api/uba/v1";

const RANGE_MILLISECONDS: Record<RangeKey, number> = {
  "24h": 24 * 60 * 60 * 1000,
  "7d": 7 * 24 * 60 * 60 * 1000,
  "30d": 30 * 24 * 60 * 60 * 1000,
};

export function rangeFor(key: RangeKey, now: Date = new Date()): TimeRange {
  return {
    from: new Date(now.getTime() - RANGE_MILLISECONDS[key]).toISOString(),
    to: now.toISOString(),
  };
}

export function granularityFor(key: RangeKey): Granularity {
  return key === "24h" ? "hour" : "day";
}

export class ApiError extends Error {
  readonly status: number;

  constructor(status: number, message: string) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

interface ErrorBody {
  error?: {
    message?: string;
    details?: { message?: string }[];
  };
}

async function request<T>(
  path: string,
  params: Record<string, string | number | undefined>,
  signal?: AbortSignal,
): Promise<T> {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== "") {
      query.set(key, String(value));
    }
  }

  const search = query.toString();
  const response = await fetch(`${BASE}${path}${search === "" ? "" : `?${search}`}`, {
    signal,
    headers: { Accept: "application/json" },
  });

  if (!response.ok) {
    const body = (await response.json().catch(() => null)) as ErrorBody | null;
    const detail = body?.error?.details?.[0]?.message;
    const message = detail ?? body?.error?.message ?? `接口返回 ${response.status}`;
    throw new ApiError(response.status, message);
  }

  return (await response.json()) as T;
}

export const api = {
  overview(siteId: string, range: TimeRange, signal?: AbortSignal): Promise<Overview> {
    return request("/overview", { siteId, from: range.from, to: range.to }, signal);
  },

  timeseries(
    siteId: string,
    metric: Metric,
    granularity: Granularity,
    range: TimeRange,
    signal?: AbortSignal,
  ): Promise<Timeseries> {
    return request(
      "/timeseries",
      { siteId, metric, granularity, from: range.from, to: range.to },
      signal,
    );
  },

  breakdown(
    siteId: string,
    dimension: Dimension,
    limit: number,
    range: TimeRange,
    signal?: AbortSignal,
  ): Promise<Breakdown> {
    return request(
      "/breakdown",
      { siteId, dimension, limit, from: range.from, to: range.to },
      signal,
    );
  },

  realtime(siteId: string, signal?: AbortSignal): Promise<Realtime> {
    return request("/realtime", { siteId }, signal);
  },

  events(
    siteId: string,
    range: TimeRange,
    name: string,
    limit: number,
    signal?: AbortSignal,
  ): Promise<EventList> {
    return request("/events", { siteId, name, limit, from: range.from, to: range.to }, signal);
  },
};

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message;
  }
  if (error instanceof Error) {
    return error.message;
  }
  return String(error);
}
