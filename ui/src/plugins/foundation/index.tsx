import { useEffect, useState } from "react";

import type { ClientPlugin } from "@devbase/app-client";

interface PluginSummary {
  name: string;
  displayName?: string;
  version: string;
  description?: string;
  capabilities?: string[];
}

interface PluginListResponse {
  plugins: PluginSummary[];
  count: number;
}

function FoundationCard() {
  const [plugins, setPlugins] = useState<PluginSummary[]>([]);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let cancelled = false;

    fetch("/api/foundation/plugins")
      .then((response) => {
        if (!response.ok) {
          throw new Error(`/api/foundation/plugins returned HTTP ${response.status}`);
        }

        return response.json() as Promise<PluginListResponse>;
      })
      .then((data) => {
        if (!cancelled) {
          setPlugins(data.plugins);
        }
      })
      .catch((cause: unknown) => {
        if (!cancelled) {
          setError(cause instanceof Error ? cause.message : String(cause));
        }
      });

    return () => {
      cancelled = true;
    };
  }, []);

  return (
    <section className="space-y-2 rounded-lg border border-border p-4">
      <h2 className="text-sm font-semibold">已安装插件</h2>

      {error === null ? null : <p className="text-xs text-danger">{error}</p>}

      {plugins.length === 0 && error === null ? (
        <p className="text-xs text-muted">加载中…</p>
      ) : (
        <ul className="space-y-1 text-xs text-muted">
          {plugins.map((plugin) => (
            <li key={plugin.name}>
              <span className="font-medium text-foreground">
                {plugin.displayName ?? plugin.name}
              </span>{" "}
              v{plugin.version}
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}

const plugin = {
  name: "@devbase/plugin-foundation",
  version: "0.1.0",
  setup(ctx) {
    ctx.slots.register("dashboard.settings", () => <FoundationCard />);
  },
} satisfies ClientPlugin;

export default plugin;