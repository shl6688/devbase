# DESIGN.md

前端视觉唯一说明。生成页面前读本文件；工程约束见 `docs/frontend.md`，组件条目见 `docs/ui-lib.md`。token 源是 `ui/ui-lib/styles.css`，组件样式源是 `ui/ui-lib/registry/components/*`。与代码冲突时以代码为准。

## 1. 主题

- **工具而非海报**：内部数据 / 控制台前端，信息密度中高，装饰最少，按钮与数据优先。
- **纸面感**：冷调浅灰蓝底，纯白卡片 + 1px 描边；无大色带、无营销 hero。
- **两层环境光**：`body` 固定两个大半径低透明度径向光晕（左上 `primary` 14%，右下 `success` 12%），不在其他容器重复。
- **单一强调色**：`primary` 只给主行动、选中态、焦点环；状态色只做语义状态。
- **边框与圆角优先**：控件 8px、卡片 16px、徽标全圆角；层次靠边框 / 底色，不靠重阴影。
- **跟随系统深浅色**：无手动开关；dark 是重新配平，不是反色。
- **无外部资产**：不加载 webfont / 图标字体 / 图表库；图标内联 SVG，图表手绘 SVG。
- **中文优先**：文案中文、句短、动词开头；ID / 路径 / 时间戳用等宽；时间按 UTC。

## 2. 色彩

| Token | Light | Dark | 角色 |
| --- | --- | --- | --- |
| `background` | `#f4f6fb` | `#0c111d` | 页面底、hover 面、中性徽标底 |
| `foreground` | `#101828` | `#f2f4f7` | 正文、标题、图标 |
| `card` | `#ffffff` | `#111827` | 卡片、输入、次要按钮 |
| `border` | `#e4e7ec` | `#283544` | 描边、分隔线 |
| `primary` | `#2f6fed` | `#84adff` | 主行动、选中、数据主色、焦点环 |
| `primary-foreground` | `#ffffff` | `#0b1220` | primary 上的文字 / 图标 |
| `muted` | `#667085` | `#98a2b3` | 次要文字、说明、轴标签、占位 |
| `success` | `#12805c` | `#75e0b7` | 成功、在线、健康 |
| `warning` | `#b54708` | `#fec84b` | 警告、降级 |
| `danger` | `#c01048` | `#fda4af` | 错误、失败、无效输入 |

规则：

- 只用 token 类（`bg-card`、`text-muted`、`border-border`、`ring-primary/40`）；禁止 hex / `rgb()` / `hsl()` 与 Tailwind 调色板。
- 一个视图一个 `primary` 按钮或一个选中段；其余用 secondary / ghost。
- 状态色不用于装饰、标题、图表系列；徽标用 `/10` 底 + 实色文字。
- `muted` 不承担正文；正文用 `foreground`。
- 唯一例外：模态遮罩 `bg-black/40` + `backdrop-blur-sm`。
- 悬浮只改颜色：primary `hover:bg-primary/90`，secondary `hover:bg-background`，ghost `hover:bg-background hover:text-foreground`。
- 新颜色必须同时给 light / dark，先在 `styles.css` 加变量，再同步本表。

## 3. 排版

字体用系统 sans + mono，不加载 webfont。

| 角色 | 类 | 字号 / 行高 | 字重 |
| --- | --- | --- | --- |
| 页面标题 | `text-3xl tracking-tight` | 30 / 36 | 600 |
| 认证页标题 | `text-2xl tracking-tight` | 24 / 32 | 600 |
| 区块标题 / 对话框标题 | `text-lg tracking-tight` | 18 / 28 | 600 |
| 卡片标题 | `text-base tracking-tight` | 16 / 24 | 600 |
| 指标数值 | `text-2xl tabular-nums` | 24 / 32 | 600 |
| 正文 | `text-sm` | 14 / 20 | 400 |
| 表格正文 | `text-xs sm:text-sm` | 12–14 | 400 |
| 说明 / 次要 | `text-sm text-muted` | 14 / 20 | 400 |
| eyebrow / 页脚 | `text-xs` | 12 / 16 | 400–500 |
| ID / 路径 / 时间 | `font-mono text-xs` | 12 | 400 |

- 字重只有 600 / 500 / 400，不用更粗。
- 不用任意字号（`text-[15px]`）；新层级先讨论。
- `tracking-tight` 只给 ≥18px 标题；eyebrow 是唯一大写 + 加字距场景。
- 数字右对齐 + `tabular-nums`；UTC 必须在标题或页脚写明。

## 4. 组件

组件源在 `ui/ui-lib/registry/components/`，状态顺序 default → hover → focus-visible → disabled；输入另有 invalid。

### Button

| 维度 | 规范 |
| --- | --- |
| 形状 | `rounded-lg text-sm font-semibold gap-2`；`h-10`（md）/ `h-8`（sm）/ `h-10 w-10`（icon） |
| primary | `bg-primary text-primary-foreground`，hover `bg-primary/90` |
| secondary | `border border-border bg-card text-foreground`，hover `bg-background` |
| ghost | `text-muted`，hover `bg-background text-foreground` |
| focus | `focus-visible:ring-2 focus-visible:ring-primary/40`，不删焦点环 |
| disabled | `disabled:opacity-50 disabled:pointer-events-none` |

### Card / Badge

- Card：`rounded-2xl border border-border bg-card shadow-sm`；`CardHeader p-6 gap-1.5`，`CardContent p-6 pt-0`；紧凑卡片用 `p-4`，不加内层卡片。
- Badge：`rounded-full px-2.5 py-0.5 text-xs font-semibold gap-1.5`；tone `neutral`（`bg-background text-muted`）或 success / warning / danger（`bg-<tone>/10` + 实色文字）。只写状态，不写分类。

### Input / PasswordInput / Field

- Input：`h-10 rounded-lg border border-border bg-card px-3 py-2 text-sm shadow-sm`；placeholder `text-muted/70`；focus `border-primary ring-2 ring-primary/20`；invalid `border-danger ring-danger/15`（由 `aria-invalid` 驱动）；disabled 50%。
- PasswordInput：右侧 32px 图标按钮，带 `aria-label` / `aria-pressed`。
- FieldGroup `grid gap-4`；Field `grid gap-2`；FieldLabel 必须带 `htmlFor`（`text-sm font-medium`）；FieldDescription `text-sm text-muted`；FieldError `text-sm text-danger` + `role="alert"` + `aria-describedby`。

### Alert / Dialog

- Alert：`rounded-lg border p-3 text-sm`；default `border-border bg-card`；destructive `border-danger/30 bg-danger/5 text-danger`。页面级错误用 destructive + AlertTitle，表单级用 FieldError。
- Dialog：遮罩 `bg-black/40 backdrop-blur-sm`；面板 `w-[min(92vw,32rem)] rounded-2xl border border-border bg-card p-6 shadow-xl`；标题 18/600；描述 `text-sm leading-6 text-muted`；关闭按钮复用 secondary + sm；z 轴遮罩 40、面板 50。

### AuthPage

`min-h-svh grid`；`xl` 起双栏；左列 `p-6 md:p-10`，表单列 `max-w-sm` 居中；右列品牌面板 `border-l`、16px 点阵 + 底部渐隐，`xl` 以下隐藏；品牌块 36px 圆角方块 + 应用名。

### 分段控件 / 表格 / 图表

- 分段：外层 `rounded-lg border border-border bg-card p-1`；选项 `rounded-md px-3 py-1.5 text-xs font-semibold`；选中 `bg-primary text-primary-foreground`，未选中 `text-muted hover:bg-background`；`role="tablist"` + `aria-selected`。
- 表格：卡片内 `overflow-x-auto`，`min-w-[720px]`；表头 `text-xs text-muted`；数字右对齐 + `tabular-nums`；长文本 `truncate max-w-[220px] font-mono`。
- 图表：手绘 SVG，`viewBox` + `w-full`；柱 / 线 `var(--primary)`，网格 `var(--border)`，轴文字 10px `var(--muted)`；空数据居中 `text-sm text-muted`。

## 5. 布局

- 间距基数 4px，只用 `1/1.5/2/2.5/3/4/5/6/8/10/12` 档。
- 页面容器：预览站 `max-w-4xl px-6 py-12`；仪表盘 `max-w-[1400px] px-5 py-8`。
- 仪表盘主容器 `flex flex-col gap-5`；指标卡 `grid gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-6`；主图区 `grid gap-4 xl:grid-cols-3`，图表占 2 列。
- 标题 / 说明 / 表单左对齐；数字右对齐；徽标与标题 `gap-2` 垂直居中。
- 仪表盘紧凑（表格行 `py-2`、卡片 `p-4`）；预览站宽松（`gap-8`、`p-6`）。
- 不做 hero；业务页从标题 + 控件 + 数据开始。

## 6. 层次

| 层次 | 表现 |
| --- | --- |
| 页面 | `background` + 两个径向光晕 |
| 表面 | `bg-card` + `border-border` + `shadow-sm` |
| 浮层 | `bg-card` + `border` + `shadow-xl`；遮罩 `bg-black/40 backdrop-blur-sm` |
| 选中 | `bg-primary text-primary-foreground` |

- 只对话框用 `shadow-xl`；卡片不叠重阴影 / 毛玻璃 / 渐变描边。
- 悬浮不做位移 / 缩放 / 抬升。
- 层次不足先加 border 或换底色，不叠阴影。

## 7. 响应式

| 断点 | 用途 |
| --- | --- |
| `sm` ≥640 | 指标卡两列、表头横排、表格字号 14px |
| `md` ≥768 | 认证页 `p-10`、页脚左对齐 |
| `lg` ≥1024 | 页头横排、指标卡三列 |
| `xl` ≥1280 | 指标卡六列、主图 2:1、认证页双栏 |
| `2xl` ≥1536 | 未使用；内容宽由 `max-w-[1400px]` 控制 |

- 默认单列，`sm` 起加列；不为手机单独写布局。
- 表格横向滚动，不隐藏列、不折叠成卡片。
- 触控目标 ≥40px；`sm` 档 32px 只用于桌面密集工具栏。
- 只有表格字号随断点变；标题只用 `text-2xl` / `text-3xl`。
- 图表等比缩放，轴标签抽稀不旋转；认证页 `xl` 以下隐藏品牌栏，不做抽屉。

## 8. 检查清单

- 只用 token；无 hex / rgb / hsl / Tailwind 调色板。
- 一屏一个 primary；错误用 `Alert destructive` 或 `FieldError`；状态用 `Badge`。
- 数字 `tabular-nums`；路径 / ID `font-mono`；时间写 UTC。
- 焦点环可见；图标按钮 `aria-label`；表单标签 `htmlFor`；不用 `autoFocus`。
- 不嵌套超过两层卡片；不给卡片叠重阴影 / 毛玻璃 / 渐变描边。
- 不引第二字体 / 图标库 / 图表库 / CSS-in-JS；不用任意字号 / `!important` / 负 letter-spacing。
- 不做手动深色开关；不把 dark 当反色。
- 不在 registry 组件发请求或依赖业务 API；表单只暴露 `onSubmit`。
- light / dark 都看过；`pnpm -C ui/ui-example lint`、`typecheck`、`build` 通过。

维护：token 改动改 `styles.css` → 同步第 2、3 节 → 两个应用 build；组件改动改 registry → 同步第 4 节 → 跑 `ui/ui-lib check`。本文件只描述现状。
