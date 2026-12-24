# 前端工程约束

适用于 `ui/ui-example`、`solutions/*/web` 与 `ui/ui-lib` 的 registry 源码。与代码冲突时以代码为准，并修正本文件。

## 1. 技术栈

| 类别 | 选择 | 约束 |
| --- | --- | --- |
| 运行时 / 包管理 | Node.js 22/24、pnpm 12 | 版本以各工程 `.nvmrc` 为准，不在代码里探测 |
| 构建 | Vite 6 | 只产出静态 `dist/`，不开 SSR |
| UI | React 19 + TypeScript 5（strict、`noUncheckedIndexedAccess`） | 函数组件 + Hooks，不写 class |
| 样式 | Tailwind CSS 4 | 只写 utility，token 在 `ui/ui-lib/styles.css` |
| 组件源 | shadcn registry + Base UI + CVA | 源码引用，不做运行时组件包 |
| 类名 | clsx + tailwind-merge，统一走 `ui-lib/registry/lib/utils.ts` 的 `cn` | 不手写字符串拼接 |
| 检查 | ESLint 9 flat config + typescript-eslint + jsx-a11y | 每个工程一份配置 |
| 测试 | 无 | 新增测试框架属于基础设施变更，先讨论 |

不新增路由、全局状态、数据请求、组件库、CSS-in-JS、图标库、图表库；React state + `fetch` 够用。

## 2. 布局与别名

```text
ui/ui-lib/          registry 源、theme、cn（无 lockfile / 构建脚本）
ui/ui-example/      预览站（pnpm workspace 根）
solutions/*/web/    业务前端（各自 workspace 根）
```

| 工程 | 别名 | 指向 |
| --- | --- | --- |
| `ui/ui-example` | `@/lib/utils` / `@/*` / registry | `../ui-lib/registry/lib/utils.ts` / `src/*` / 相对路径 |
| `solutions/uba/web` | `@/lib/utils` / `@ui/*` / `@/*` | `../../../ui/ui-lib/registry/lib/utils.ts` / `.../registry/*` / `src/*` |

- 两个 `tsconfig.json` 的 `include` 都要覆盖 registry 源码。
- 样式入口只 `@import "tailwindcss"` + `@import` 共享主题，不复制 token。
- 端口固定：预览站 5174（preview 4174），UBA 5175（preview 4175）；`strictPort: true`。
- 业务前端只用相对路径 `/api/<service>/...`；开发期 Vite 代理到服务，生产由同一服务或网关 / BFF 托管，不写死主机。
- 构建产物由 Go `server-sdk/ui`、网关或 CDN 托管；前端不负责托管，也不嵌入二进制。

## 3. 命名与导入

- 文件：组件 / 模块 kebab-case；入口 `App.tsx` / `main.tsx` 保持 PascalCase。
- 导出：业务组件具名导出；registry 组件一律具名导出；`App` 可 default。
- 类型：公开 props 用具名 `interface`；避免 `any`，只在 `api.ts` 的 JSON 边界用一次 `as T`。
- 命名：函数 / 变量 camelCase，类型 PascalCase，Hook `use*`，CSS 变量 / registry 条目 kebab-case。
- 导入顺序：外部依赖 → `@ui/*` 或 registry 相对路径 → 本工程相对路径 → 工程内别名。
- `import type` 必须；值 / 类型导入不混写（`import { useState, type X }` 例外）。
- 未使用变量报错；忽略的参数 / 错误用 `_` 前缀。
- registry 源码只允许 `@/lib/utils`、`@base-ui/react/*`、`class-variance-authority`、`react` 与同目录组件。

## 4. 样式

- 唯一 token 源：`ui/ui-lib/styles.css`；light / dark 两套，`@theme inline` 映射。
- 只写 token 类（`bg-card`、`text-muted`、`border-border`、`ring-primary/40`）；禁止 hex / `rgb()` / `hsl()` 和 Tailwind 调色板。
- 任意值只用于布局尺寸；颜色、字号、阴影不用任意值。
- 条件类名用 `cn`；组件必须接受并透传 `className`。
- 暗色跟随系统，不写切换状态，不用 `dark:` 逐条覆盖。
- 不做 CSS-in-JS、不新增组件级 `.css`、不覆盖 token 语义；新颜色先加 token 再同步 `DESIGN.md`。

## 5. 组件

- 优先复用 `ui/ui-lib/registry/components/*`；缺组件按 [ui-lib.md](ui-lib.md) 新增，不在业务工程复制再改。
- 组件保持展示性：只接 props / 回调，不发请求、不读全局状态、不依赖路由。
- 表单组件只收集与本地校验，提交由消费方接后端；不在组件内调用 `/api/*`。
- 新增组件顺序：组件源 → `registry.json` 条目（含依赖）→ 预览站渲染 → `typecheck` / `lint` / `build`。
- `pnpm -C ui/ui-lib check` 校验条目、target、依赖、import、写死颜色；两个 `build` 都会先跑。

## 6. 数据层

以 `solutions/uba/web/src` 为模板：

- **契约同步**：`api.ts` 与 OpenAPI 同步改；字段名、枚举、可选性以契约为准。
- **单一入口**：所有请求走 `api.ts` 的 `request<T>()`；统一 `URLSearchParams`、`Accept: application/json`、错误封装解析（优先 `error.details[0].message`）。
- **错误**：非 2xx 抛 `ApiError(status, message)`；UI 用 `errorMessage(error)`，不直接读 status。
- **可取消**：查询接 `AbortSignal`；Hook cleanup 时 abort，过期响应不回写。
- **一次加载**：页面级数据用一次 `Promise.all`，保证同一时间窗；不要每个面板各发一次。
- **loading 派生**：`requestKey` 与快照比较；effect 只在 Promise 回调里 `setSnapshot`。
- **刷新**：手动刷新与轮询只更新 `now`，`range` 由 `useMemo` 派生；不要自增 `reloadKey`。
- **错误可见性**：失败展示 `Alert variant="destructive"`；切换筛选时不展示旧错误。
- **格式化**：数字、百分比、时长、UTC 时间戳放 `lib/format.ts`。

## 7. 可访问性

- 输入必须有 `FieldLabel htmlFor` + `id`；错误用 `FieldError`（`role="alert"` + `aria-describedby`）；无效输入 `aria-invalid`。
- 禁止 `autoFocus`；由用户操作触发聚焦。
- 图标按钮加 `aria-label`；切换按钮加 `aria-pressed`；图标 `aria-hidden="true"`。
- 分段 / 标签页：`role="tablist"` + `aria-label`，选项 `role="tab"` + `aria-selected`。
- 对话框用 registry `Dialog`（Base UI 管焦点陷阱 / Esc），必须有 `DialogTitle`。
- 页面一个 `h1`，区块用 `h2`；图表 `svg role="img"` + `aria-label`。
- 焦点可见：`focus-visible:ring-2 focus-visible:ring-primary/40`，不 `outline-none` 后不留替代。
- 状态不能只靠颜色，必须有文字 / 徽标。

## 8. 构建与性能

- 纯静态 `dist/`；不写 SSR / Node 运行时 / 前端服务端逻辑。
- SVG 图表与图标自绘 / 内联，不引库；新增依赖先看 bundle。
- `sourcemap: true` 当前开启，`.map` 会被托管；部署不允许时改构建配置，先确认。
- 缓存由 `server-sdk/ui` 负责：`assets/` 长缓存，其余 `no-cache`；前端不改输出目录 / hash 规则。
- registry 是源码，不是包；没有“组件包升级 / 按需加载”路径。

## 9. 质量门

| 检查 | 命令 |
| --- | --- |
| registry 契约 | `pnpm -C ui/ui-lib check`（两个 build 内置） |
| 预览站 | `pnpm -C ui/ui-example typecheck` / `lint` / `build` |
| 仪表盘 | `pnpm -C solutions/uba/web typecheck` / `lint` / `build` |

CI：`ui` 与 `uba-web` job 分别跑 install → typecheck → lint → build（`--frozen-lockfile`）。

缺口：无组件 / 页面 / e2e / 视觉测试；无 bundle 预算；无 stylelint；Node 版本 24 / 22 不一致；registry 无版本发布。

## 10. 不做

- 不做运行时组件库、第二套设计系统、Storybook。
- 不引入路由、全局状态、请求库、组件库、CSS-in-JS、图标库、图表库。
- 不做 SSR、不把 `dist/` 提交进仓库。
- 不在 registry 组件里发请求 / 读全局状态 / 依赖业务模块。
- 不让预览站承载业务；不在业务前端复制 token 或 `utils.ts`。
- 不为“以后可能需要”预留抽象层、Provider、工厂。

## 11. 变更流程

- 改 token：`ui/ui-lib/styles.css` → `DESIGN.md` → 两个应用 build → 5174 / 5175 看 light/dark。
- 改组件：组件源 + `registry.json` → `ui-lib.md` → `check` → 预览站 → 两个应用检查。
- 改接口：OpenAPI → 重新生成 Go handler → 同步 `api.ts` → `typecheck`。
- 新增前端：在 `solutions/<name>/web` 建独立 workspace，照抄 UBA 的别名与 `include`；明确由服务还是网关托管，并约定 `/api/<service>` 前缀。
