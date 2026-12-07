# Changelog

本项目遵循 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/) 与 [Semantic Versioning](https://semver.org/lang/zh-CN/)。

## [Unreleased]

### Added

- Go 多模块 workspace（`go.work`）：运行时 module 在 `modules/`，插件 module 在 `plugins/`
- `modules/kernel` 插件契约、注册表与配置
- `modules/server` Go HTTP 运行时：插件注册、健康检查、插件列表、优雅关闭
- `modules/cli` Go CLI 骨架
- `plugins/foundation` 示例插件（当前 Go route；client 入口待补）
- `modules/server` Go 应用装配根与编译期插件注册表
- `ui/` 单一 React 19 + Vite 前端（Console、API 代理、状态页）
- `ui/package.json`、`ui/pnpm-lock.yaml`、`ui/node_modules` 承载 JS 依赖与包管理
- Tailwind 4 + Base UI + shadcn registry
- `ui/ui-library/`：button / card / badge / dialog 组件源、预览站与本地 registry
- Go 单测与 Go + pnpm 双工具链 CI
- `docs/architecture.md`、`docs/plugin-development.md`、`docs/project.md`、`docs/changelog.md`
- 根 `templates/` 应用模板元数据

### Planned

- 生产单 Go 二进制：前端与插件 JS 通过 `go:embed` 嵌入
- 插件双端结构：`plugin.json` + Go 侧 + `ui/src` 下的 client 入口
- 插件 JS 构建为独立 ESM chunk，生成 `plugins.json` 并由客户端 loader 加载
- 构建期把前端/插件资源复制到 `modules/server/internal/web/dist`
- 单二进制构建脚本与部署说明

### Changed

- 仓库重写为 Go 主运行时 + 单 React 前端工程
- 删除 `apps/`、`packages/`、前端 workspace 与 Turbo
- 插件移出 `modules/plugins`，根目录统一为 `plugins/`；本地扩展约定为 `extensions/`
- JS 入口、源码、UI Library、依赖、lockfile、`.npmrc`、`.nvmrc` 收敛到 `ui/`；根 `package.json` 只保留编排脚本
- `templates/` 保持在根目录；社区文档收进 `.github/`，changelog 收进 `docs/`
- Go 构建产物改到 `.build/bin/`，不再在根目录生成 `bin/`
- 前端组件收敛到 `ui/ui-library` registry，应用保留安装副本
- 插件模型调整为双端插件：Go 提供 API，`ui/src/plugins` 下提供 client 界面
- 插件 Go 侧仍为编译期注册表，动态安装列入后续路线

### Removed

- 旧的纯 TS 运行时、示例 SDK、样板间页面与多包编排
- 前端独立部署文件与相关脚本（生产目标改为单 Go 二进制）

## [0.0.0] - 2026-11-26

### Added

- 仓库初始化