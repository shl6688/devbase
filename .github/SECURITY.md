# 安全策略

## 支持范围

当前仓库处于脚手架阶段，只为 `main` 分支提供安全更新。历史提交、`dist/` 与 `.build/` 构建产物不在支持范围内。

## 报告漏洞

请**不要**通过公开 Issue、Discussion 或 Pull Request 披露安全漏洞。

推荐使用 GitHub 的私下报告渠道：

<https://github.com/shl6688/devbase/security/advisories/new>

报告中请尽量包含：

- 受影响的 Go module 或前端
- 复现步骤或最小复现仓库
- 影响评估（鉴权绕过、任意文件读写、远程代码执行等）
- 已尝试的缓解措施

维护者会尽快确认收到并评估影响。在修复发布前，请避免公开细节。

## 插件供应链

插件同时包含 Go 与 JS：

- Go 侧通过 `modules/server/internal/plugins/registry.go` 的编译期 import 进入二进制；审查 module 路径与 factory。
- JS 侧构建为 ESM chunk，写入 `plugins.json` 并嵌入二进制；审查 `plugin.json` 的 `client.entry`、构建产物与 loader 路径。
- 插件 JS 不得在运行时从任意 URL 下载代码；生产只加载嵌入清单中的 chunk。
- 本地插件放在 `extensions/`，不要直接修改 `modules/` 中的上游框架代码。

未来的动态插件安装必须增加签名、完整性校验与权限隔离，不能直接执行未验证的第三方代码。

## 嵌入资源

- `modules/server/internal/web/dist` 是生成目录，不提交；构建时只接受本次构建产生的资源。
- 静态服务必须区分 `/api/*`、`/health` 与 SPA fallback，避免把 API 误当静态文件。
- 单二进制发布前检查嵌入清单与插件 chunk，防止遗漏或带入开发期文件。

## 依赖安全

- Dependabot 每周检查 npm、Go modules 与 GitHub Actions。
- 合并依赖升级前，CI 必须通过。
- 不引入来源不明的包、二进制或安装脚本；pnpm 已在 `ui/pnpm-workspace.yaml` 中显式声明允许执行构建脚本的依赖。
- 新 Go module 加入 `go.work` 前需确认 module path 与仓库来源。

## 密钥管理

- 本地密钥放在未跟踪的 `.env` 或系统环境变量中。
- GitHub Actions 使用 Repository/Environment Secrets。
- 不要将 token、数据库连接串、TLS 私钥写入日志、前端源码或构建产物。
- 一旦发现密钥泄露，立即轮换，并检查 Git 历史与构建日志。