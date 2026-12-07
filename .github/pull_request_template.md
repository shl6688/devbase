## 变更说明

<!-- 简要说明这个 PR 做了什么，以及为什么需要它。 -->

## 关联 Issue

<!-- 例如：Closes #123 -->

## 变更类型

- [ ] Go 运行时 / kernel
- [ ] 双端插件（Go + client JS）
- [ ] 前端应用（ui/src）
- [ ] UI Library（ui-library registry / 预览站）
- [ ] 单二进制 / 嵌入资源
- [ ] 本地扩展
- [ ] CI / 部署
- [ ] 构建 / CI / CLI
- [ ] 文档
- [ ] 其他（请说明）

## 自检

- [ ] `pnpm install:ui` 成功
- [ ] `pnpm build` 通过
- [ ] `pnpm lint` 通过
- [ ] `pnpm typecheck` 通过
- [ ] `pnpm go:test` 通过
- [ ] 新增 Go module 已加入根 `go.work`
- [ ] 新增插件已在 `modules/server/internal/plugins/registry.go` 登记
- [ ] 插件 `plugin.json`、Go `Manifest()`、`plugins.json` 名称/版本一致（涉及双端插件时）
- [ ] 插件 JS chunk 已构建，loader 路径可验证（涉及 JS 时）
- [ ] 嵌入资源已从 module 内目录打包，并验证 `/`、`/assets/*`、`/plugins/*`、SPA fallback（涉及单二进制时）
- [ ] UI 组件改动已同步 `ui/ui-library/registry` 与 `ui/src/components/ui`
- [ ] 仍未新增 `apps/` / `packages/`，前端保持单一应用
- [ ] 未提交 `.env`、密钥或构建产物

## 备注

<!-- 数据结构、协议变更、后续计划等。给 reviewer 的重点：目标架构哪些已实现、哪些仍是设计。 -->