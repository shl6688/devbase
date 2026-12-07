# DevBase Default Template

默认模板由四部分组成：

- `modules/server`：Go 应用装配根，生成插件注册表、嵌入前端/插件资源并启动 HTTP 运行时。
- `ui/index.html`、`ui/src/`：单一 React 管理端；JS 包管理也在 `ui/`。
- `modules/server、modules/cli、modules/kernel`、`modules/kernel`：模板依赖的运行时和基础库。
- `plugins/*`、`extensions/*`：双端插件（Go 侧在插件目录，client 入口在 `ui/src/`）。

生产目标是把前端与插件 JS 嵌入 Go 二进制；开发期 Go 与 Vite 分离。当前仓库阶段只保留元数据，不生成模板代码。`devbase create` 实现后，会复制本目录并替换应用名、端口与插件清单。