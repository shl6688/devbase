import { useCallback, useEffect, useState } from "react";

import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import {
  Dialog,
  DialogCloseButton,
  DialogContent,
  DialogDescription,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";

interface HealthResponse {
  status: string;
  app: string;
  version: string;
  plugins: number;
  time: string;
}

interface PluginManifest {
  name: string;
  displayName: string;
  version: string;
  description?: string;
  capabilities?: string[];
}

interface PluginListResponse {
  plugins: PluginManifest[];
}

export default function App() {
  const [health, setHealth] = useState<HealthResponse | null>(null);
  const [plugins, setPlugins] = useState<PluginManifest[]>([]);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  const load = useCallback(async () => {
    setLoading(true);
    setError(null);

    try {
      const [healthResponse, pluginsResponse] = await Promise.all([
        fetch("/health"),
        fetch("/api/plugins"),
      ]);

      if (!healthResponse.ok) {
        throw new Error(`/health returned HTTP ${healthResponse.status}`);
      }

      if (!pluginsResponse.ok) {
        throw new Error(`/api/plugins returned HTTP ${pluginsResponse.status}`);
      }

      setHealth((await healthResponse.json()) as HealthResponse);
      setPlugins(
        ((await pluginsResponse.json()) as PluginListResponse).plugins,
      );
    } catch (cause) {
      setHealth(null);
      setPlugins([]);
      setError(cause instanceof Error ? cause.message : String(cause));
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    void load();
  }, [load]);

  return (
    <main className="mx-auto flex min-h-screen w-full max-w-5xl flex-col gap-8 px-6 py-12">
      <header className="space-y-4">
        <div className="flex flex-wrap gap-2">
          <Badge tone="success">Go runtime</Badge>
          <Badge tone="neutral">single frontend</Badge>
          <Badge tone="neutral">shadcn registry</Badge>
        </div>

        <div className="flex flex-wrap items-end justify-between gap-4">
          <div className="space-y-2">
            <h1 className="text-3xl font-semibold tracking-tight">
              DevBase Console
            </h1>
            <p className="max-w-2xl text-sm leading-6 text-muted">
              React + Tailwind + Base UI。组件安装在
              <code className="mx-1 rounded bg-card px-1.5 py-0.5 text-xs">
                src/components/ui
              </code>
              ，源在
              <code className="mx-1 rounded bg-card px-1.5 py-0.5 text-xs">
                ui-library/registry
              </code>
              。
            </p>
          </div>

          <div className="flex flex-wrap gap-2">
            <Button disabled={loading} onClick={() => void load()}>
              {loading ? "刷新中..." : "刷新状态"}
            </Button>
            <Dialog>
              <DialogTrigger
                className={buttonVariants({ variant: "secondary" })}
              >
                关于 ui-library
              </DialogTrigger>
              <DialogContent>
                <DialogTitle>UI Library</DialogTitle>
                <DialogDescription>
                  这里是 shadcn registry 的预览入口。执行{" "}
                  <code>pnpm ui:registry</code> 生成可安装的组件 JSON，执行{" "}
                  <code>pnpm ui:dev</code> 打开预览站。
                </DialogDescription>
                <div className="mt-6 flex justify-end">
                  <DialogCloseButton>知道了</DialogCloseButton>
                </div>
              </DialogContent>
            </Dialog>
          </div>
        </div>
      </header>

      {error === null ? null : (
        <Card className="border-danger/40 bg-danger/5">
          <CardContent className="p-4 text-sm text-danger">{error}</CardContent>
        </Card>
      )}

      <div className="grid gap-4 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>服务端</CardTitle>
            <CardDescription>来自 /health</CardDescription>
          </CardHeader>
          <CardContent>
            {health === null ? (
              <p className="text-sm text-muted">暂无数据</p>
            ) : (
              <dl className="grid grid-cols-[6rem_1fr] gap-x-3 gap-y-1 text-sm">
                <dt className="text-muted">app</dt>
                <dd>{health.app}</dd>
                <dt className="text-muted">version</dt>
                <dd>{health.version}</dd>
                <dt className="text-muted">status</dt>
                <dd>
                  <Badge
                    tone={health.status === "ok" ? "success" : "warning"}
                  >
                    {health.status}
                  </Badge>
                </dd>
                <dt className="text-muted">plugins</dt>
                <dd>{health.plugins}</dd>
                <dt className="text-muted">time</dt>
                <dd className="break-all">{health.time}</dd>
              </dl>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>已注册插件</CardTitle>
            <CardDescription>来自 /api/plugins</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {plugins.length === 0 ? (
              <p className="text-sm text-muted">暂无插件</p>
            ) : (
              plugins.map((plugin) => (
                <div key={plugin.name} className="space-y-1">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-sm font-semibold">
                      {plugin.displayName}
                    </span>
                    <Badge tone="neutral">v{plugin.version}</Badge>
                  </div>
                  <p className="text-xs text-muted">{plugin.name}</p>
                  {plugin.description === undefined ? null : (
                    <p className="text-xs leading-5 text-muted">
                      {plugin.description}
                    </p>
                  )}
                  {plugin.capabilities === undefined ? null : (
                    <div className="flex flex-wrap gap-1.5 pt-1">
                      {plugin.capabilities.map((capability) => (
                        <Badge key={capability} tone="neutral">
                          {capability}
                        </Badge>
                      ))}
                    </div>
                  )}
                </div>
              ))
            )}
          </CardContent>
        </Card>
      </div>

      <p className="text-xs text-muted">
        前端只有一个工程；组件源通过{" "}
        <code className="rounded bg-card px-1 py-0.5">ui-library/registry</code>{" "}
        维护。
      </p>
    </main>
  );
}