import { useEffect, useState } from "react";

import {
  api,
  errorMessage,
  type Breakdown,
  type Dimension,
  type EventList,
  type Granularity,
  type Metric,
  type Overview,
  type Realtime,
  type TimeRange,
  type Timeseries,
} from "./api";

export interface DashboardData {
  overview: Overview;
  timeseries: Timeseries;
  breakdown: Breakdown;
  eventNames: Breakdown;
  realtime: Realtime;
  events: EventList;
}

export interface DashboardState {
  data: DashboardData | null;
  loading: boolean;
  error: string | null;
}

interface DashboardSnapshot {
  /** The request identity the snapshot was loaded for. */
  requestKey: string;
  data: DashboardData | null;
  error: string | null;
}

export interface DashboardOptions {
  siteId: string;
  range: TimeRange;
  metric: Metric;
  granularity: Granularity;
  dimension: Dimension;
  eventName: string;
}

// useDashboard loads the whole page in one pass. Every query shares the range,
// so the cards, the chart and the tables never describe different windows.
// `loading` is derived from the request identity instead of being written
// inside the effect: changing a filter shows the pending state on the first
// render, and the effect only sets state from the request's callbacks.
export function useDashboard(options: DashboardOptions): DashboardState {
  const { siteId, metric, granularity, dimension, eventName } = options;
  const { from, to } = options.range;
  const requestKey = [
    siteId,
    from,
    to,
    metric,
    granularity,
    dimension,
    eventName,
  ].join("|");
  const [snapshot, setSnapshot] = useState<DashboardSnapshot>({
    requestKey: "",
    data: null,
    error: null,
  });

  useEffect(() => {
    const controller = new AbortController();
    const range = { from, to };

    Promise.all([
      api.overview(siteId, range, controller.signal),
      api.timeseries(siteId, metric, granularity, range, controller.signal),
      api.breakdown(siteId, dimension, 10, range, controller.signal),
      api.breakdown(siteId, "event", 20, range, controller.signal),
      api.realtime(siteId, controller.signal),
      api.events(siteId, range, eventName, 30, controller.signal),
    ])
      .then(([overview, timeseries, breakdown, eventNames, realtime, events]) => {
        setSnapshot({
          requestKey,
          data: { overview, timeseries, breakdown, eventNames, realtime, events },
          error: null,
        });
      })
      .catch((error: unknown) => {
        if (controller.signal.aborted) {
          return;
        }
        setSnapshot((previous) => ({
          requestKey,
          data: previous.data,
          error: errorMessage(error),
        }));
      });

    return () => controller.abort();
  }, [requestKey, siteId, from, to, metric, granularity, dimension, eventName]);

  const loading = snapshot.requestKey !== requestKey;
  return {
    data: snapshot.data,
    loading,
    // A stale error belongs to the previous request; hide it while refetching.
    error: loading ? null : snapshot.error,
  };
}
