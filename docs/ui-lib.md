# UI 库

`ui/ui-lib/` 是 shadcn registry 源：只提供组件源码、共享主题与 `cn`，**不是运行时 npm 包**。仓库内消费方是预览站 `ui/ui-example/` 与 UBA 仪表盘 `solutions/uba/web/`。

## 1. 目录

```text
ui/ui-lib/
├── registry.json                 # 总索引
├── registry/
│   ├── lib/utils.ts              # 唯一的 cn（clsx + tailwind-merge）
│   └── components/*.tsx          # 组件源
├── scripts/check-registry.mjs    # 条目契约校验
├── styles.css                    # 主题 token + @source ./registry
├── eslint.config.js
└── package.json                  # 依赖清单 + lint / check
```

没有 lockfile / 构建脚本；依赖由两个消费方 install 到 `ui/ui-lib/node_modules`。

## 2. 条目契约

| 字段 | 要求 |
| --- | --- |
| `name` | 小写短名，`shadcn add @devbase/<name>` 的标识 |
| `type` | 组件 `registry:ui`；工具 `registry:lib` |
| `title` / `description` | 人读；description 写“是什么、何时用” |
| `dependencies` | 条目 import 的外部 npm 包（`react` 除外） |
| `registryDependencies` | 依赖的其他条目（`dialog → @devbase/button`、组件 → `utils`） |
| `files[].path` | 相对该 `registry.json` 的源文件 |
| `files[].target` | 安装位置 `src/components/ui/<file>` 或 `src/lib/utils.ts` |

编写规则：

- 一个条目一个组件文件；共享文件单独成条目。
- 只 import `@/lib/utils` 的 `cn`、`@base-ui/react/*`、`class-variance-authority`、`react`。
- 引用本 registry 条目写 `@devbase/<name>`；`utils` 保留裸名（shadcn 内置）。
- 只用主题 token；具名导出组件与 props 类型。
- 改条目后跑 `pnpm -C ui/ui-lib check`；两个消费方 `build` 都会先跑。

## 3. 组件

当前条目：`button`、`card`、`badge`、`dialog`、`input`、`field`、`alert`、`password-input`、`auth-page`、`login-form`、`register-form`，共享 `utils`。

- `auth-page`：登录 / 注册页框架；`xl` 以上显示右侧品牌面板。
- `login-form` / `register-form`：只收集与本地校验，接收 `onSubmit`、`error`、`fieldErrors`；不调用 `/api/*`。
- 预览站的认证演示用本地假数据；仓库暂无认证后端，接入时由消费方接 `onSubmit`。

## 4. 消费

- 消费方直接 import `ui/ui-lib/registry` 源码，不把 `ui-lib` 变成运行时依赖。
- `@/lib/utils` 精确别名到 `registry/lib/utils.ts`；`styles.css` 只 `@import` 共享主题，registry 由共享文件的 `@source` 扫描。
- 仓库外消费方按 shadcn 约定复制源码，并声明条目的 `dependencies`。

## 5. 命令

```bash
pnpm -C ui/ui-example install          # 同时装 ui-lib 依赖
pnpm -C ui/ui-lib check                # registry 契约校验
pnpm -C ui/ui-example registry         # 生成 public/r/*.json（仓库根 cwd 调 shadcn）
pnpm -C ui/ui-example dev              # 5174
pnpm -C ui/ui-example build            # registry + Vite
pnpm -C solutions/uba/web dev          # 5175，/api → 8090
pnpm -C solutions/uba/web build        # dist/
```

## 6. 缺口与不做

- 无组件测试、无版本 / 发布流程；副本漂移靠评审与 `check`。
- 不做运行时组件库、第二套设计系统、Storybook。
- 不把 `ui-lib` 变成运行时依赖；静态产物由 Go、网关或 CDN 托管。
