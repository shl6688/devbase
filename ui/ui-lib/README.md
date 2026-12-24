# DevBase UI Library

shadcn registry 源与条目清单。`ui/ui-lib/` 是组件目录，不是运行库；预览站与 UBA 仪表盘直接引用源码，不复制副本。条目契约与消费方式见 [docs/ui-lib.md](../../docs/ui-lib.md)。

```text
ui/ui-lib/
├── registry.json
├── registry/lib/utils.ts        # 唯一的 cn
├── registry/components/         # button / card / badge / dialog / input / field / alert
├── scripts/check-registry.mjs   # 条目契约校验
├── styles.css                   # token + @source ./registry
├── eslint.config.js
└── package.json                 # 依赖 + lint / check
```

- `registry/` 是组件源；预览在 `../ui-example/src/`，真实消费在 `../../solutions/uba/web/src/`。
- 这里没有构建脚本 / lockfile；两个前端各自是 workspace 根，依赖装在 `ui/ui-lib/node_modules`。
- `check` 由两个前端的 `build` 先跑；`lint` 由消费方通过 `pnpm --filter @devbase/ui-lib lint` 触发。

```bash
pnpm -C ui/ui-example install
pnpm -C ui/ui-lib check
pnpm -C ui/ui-example registry   # 生成 public/r/*.json
pnpm -C ui/ui-example dev        # 5174
pnpm -C ui/ui-example build
```

新增组件：`registry/components/<name>.tsx` → `registry/components/registry.json` 的 `files` / `target` / 依赖 → 预览站渲染 → `typecheck` / `lint` / `build`。
