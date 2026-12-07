# 插件开发

devbase 的插件是**双端插件**：Go 侧提供 API 与服务，client 侧提供界面。两边分开存放：

- **Go 侧**：`plugins/<name>/` —— 独立 Go module，编译期接入二进制。
- **client 侧**：`ui/src/plugins/<name>/` —— 默认导出 `ClientPlugin` 的 TS 入口，构建为独立 ESM chunk。
- **契约类型**：`ui/src/app-client/` —— 插件以 `import type` 引用，构建时擦除。

> 当前只有 Go 侧可用：`plugin.json`、client 入口、JS chunk 构建与 loader 尚未实现。

## 目录

```text
plugins/foundation/
├── go.mod
├── plugin.go                   # Go 侧
├── plugin.json                 # 双端清单（目标）
└── shared/                     # 跨端契约（可选）

ui/src/plugins/foundation/
└── index.tsx                   # client 入口（目标）
```

`plugins/foundation` 对应 NocoBase 的 foundation 插件：Go 侧提供插件列表接口，client 侧把列表渲染进宿主插槽。

## 1. 创建 Go module

复制 `plugins/foundation` 为起点：

```bash
cp -r plugins/foundation plugins/acme-notes
```

`go.mod`：

```go
module github.com/shl6688/devbase/plugins/acme-notes

go 1.26

require github.com/shl6688/devbase/modules/kernel v0.0.0

replace github.com/shl6688/devbase/modules/kernel => ../../modules/kernel
```

并在根 `go.work` 的 `use (...)` 中加入 `./plugins/acme-notes`。

## 2. 实现 Go 侧

```go
package notes

import (
    "context"
    "net/http"

    "github.com/shl6688/devbase/modules/kernel/plugin"
)

type Plugin struct{}

func New() plugin.Plugin { return &Plugin{} }

func (p *Plugin) Manifest() plugin.Manifest {
    return plugin.Manifest{
        Name:         "@devbase/plugin-acme-notes",
        DisplayName:  "Acme Notes",
        Version:      "0.1.0",
        Capabilities: []string{"http.route", "client.slot"},
    }
}

func (p *Plugin) Register(_ context.Context, rt *plugin.Runtime) error {
    rt.Mux.HandleFunc("GET /api/acme/notes", func(w http.ResponseWriter, _ *http.Request) {
        w.Header().Set("content-type", "application/json; charset=utf-8")
        _, _ = w.Write([]byte(`{"items":[]}`))
    })
    return nil
}
```

约定：

- 路由统一 `/api/...`；不自行启 HTTP server，不 `os.Exit`。
- 插件只依赖 `modules/kernel`，不依赖 `modules/server`，插件之间不互相 import。
- 需要宿主能力时从 `plugin.Runtime` 取（当前有 `Logger`、`Mux`、`Config`、`Manifests`）。

## 3. 声明 `plugin.json`

```json
{
  "name": "@devbase/plugin-acme-notes",
  "displayName": "Acme Notes",
  "version": "0.1.0",
  "server": {
    "module": "github.com/shl6688/devbase/plugins/acme-notes",
    "factory": "New"
  },
  "client": {
    "entry": "ui/src/plugins/acme-notes/index.tsx",
    "order": 10
  },
  "requires": [],
  "capabilities": ["http.route", "client.slot"]
}
```

用途：

- `server`：CLI 生成 Go 注册表时使用。
- `client.entry`：指向 UI 目录下的 client 入口；构建时据此产出 chunk。
- `plugin.json` 与 `Manifest()` 的名称、版本、能力必须一致。

## 4. 接入 workspace 与 registry

根 `go.work` 加入 module 后，在 `modules/server/internal/plugins/registry.go` 登记 factory：

```go
import notes "github.com/shl6688/devbase/plugins/acme-notes"

func Register(registry *plugin.Registry) {
    registry.Add(foundation.New)
    registry.Add(notes.New)
}
```

目标是由 `devbase plugin:sync` 根据 `plugin.json` 生成，不再手写。

## 5. 实现 client 入口

`ui/src/plugins/acme-notes/index.tsx` 默认导出一个满足 `ClientPlugin` 的对象：

```tsx
import type { ClientPlugin } from "@devbase/app-client";

const plugin = {
  name: "@devbase/plugin-acme-notes",
  version: "0.1.0",
  setup(ctx) {
    ctx.slots.register("dashboard.settings", () => <NotesCard />);
  },
} satisfies ClientPlugin;

export default plugin;
```

约定：

- 类型只从 `@devbase/app-client`（`ui/src/app-client/`）以 `import type` 获取，运行时不 import 宿主包。
- `react`、`react-dom` 由宿主提供，插件 chunk 不重复打包。
- 可以注册插槽组件与顶栏按钮；路由/菜单等扩展点等 D3 决策后再加。
- 不新建 npm 包，不在插件里创建第二个 React 根。

参考 `ui/src/plugins/foundation/index.tsx`：它调用 `/api/foundation/plugins` 并渲染插件列表。

## 6. 构建与加载（目标）

所有 client 入口与 `ui/index.html` 走**同一次 Vite 多入口构建**：

```text
vite build
  ├─ index.html                  应用外壳
  ├─ assets/index-<hash>.js      应用代码
  ├─ assets/vendor-<hash>.js     react / react-dom（唯一一份）
  ├─ plugins/<name>/index.js     插件 chunk
  └─ plugins.json                清单
```

- `manualChunks` 产出唯一 vendor chunk，插件 chunk 直接引用，不需要 import map。
- `plugins.json` 记录名称、版本、chunk 路径与顺序。
- 产物复制到 `modules/server/internal/web/dist` 后由 `go:embed` 嵌入。
- 加载失败按整体失败处理：出现启动失败页，不做部分降级。
- 开发期 Vite 直接加载 `ui/src/plugins/<name>/index.tsx`，支持 HMR。

## 7. 验证

当前可用：

```bash
pnpm check
pnpm build
go -C plugins/acme-notes test ./...
go -C plugins/acme-notes vet ./...
```

JS 链路落地后追加：

```bash
pnpm build:prod
./.build/bin/devbase-server
curl http://127.0.0.1:8080/api/acme/notes
curl http://127.0.0.1:8080/plugins.json
```

开发期：

```bash
pnpm dev
# 5173 页面出现插件注册的插槽内容；8080 返回 /api/acme/notes
```

## 8. 本地私有插件

只服务当前部署的插件放 `extensions/`，布局与插件一致：

```text
extensions/acme-orders/
├── go.mod
├── plugin.go
├── plugin.json
└── orders.go

ui/src/extensions/acme-orders/
└── index.tsx
```

接入方式相同：加入 `go.work`、登记 Go factory、client 入口参与同一次构建。

## 9. 当前限制

- `plugin.json` 尚未成为正式契约，注册表仍手写。
- client 入口、JS chunk 构建与 loader 未实现。
- client 与 Go 的共享类型还没有生成机制。
- 生产 `go:embed` 与单二进制部署未实现。
- 动态安装/卸载未实现；Go 插件仍是编译期注册。