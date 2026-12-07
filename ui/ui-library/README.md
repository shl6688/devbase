# DevBase UI Library

参考 NocoBase 的 `ui-library`：这里同时维护 **shadcn registry 源** 和 **独立预览站**。

```text
ui-library/
├── registry.json                 # registry 总索引
├── registry/
│   ├── lib/                      # utils（registry:lib）
│   └── components/               # button / card / badge / dialog
├── src/                          # 预览站（Vite + React）
├── public/r/                     # shadcn build 产物（已忽略）
├── index.html
├── tsconfig.json
└── vite.config.ts
```

## 原则

- `registry/` 是组件源，`src/` 只负责预览。
- 应用安装后的副本位于 `ui/src/components/ui/`，归应用所有；升级需手动合并。
- 组件必须同时通过预览站的 TypeScript 检查和应用构建。
- JS 依赖、lockfile 与 `node_modules` 都由 `ui/` 统一管理。

## 命令

```bash
pnpm ui:registry                 # 生成 ui-library/public/r/*.json
pnpm ui:dev                      # 预览站 http://127.0.0.1:5174
pnpm build:ui                    # registry + 预览站构建
pnpm ui:preview                  # 预览构建产物
```

根 `ui/components.json` 已声明本地 registry：

```json
{
  "registries": {
    "@devbase": "http://127.0.0.1:5174/r/{name}.json"
  }
}
```

预览站运行后，在 `ui/` 目录测试安装：

```bash
cd ui
pnpm exec shadcn add @devbase/dialog --dry-run
```

## 新增组件

1. 在 `registry/components/` 添加组件源。
2. 在 `registry/components/registry.json` 声明 `files`、`target`、依赖。
3. 在预览站 `src/App.tsx` 渲染它。
4. 用 `shadcn add` 或手动复制到应用的 `ui/src/components/ui/`。
5. 跑 `pnpm typecheck`、`pnpm lint`、`pnpm build:web`、`pnpm build:ui`。

当前组件：`button`、`card`、`badge`、`dialog`，共享 `utils`。