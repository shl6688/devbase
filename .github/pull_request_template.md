## 变更说明

<!-- 做了什么，为什么需要。 -->

## 关联 Issue

<!-- Closes #123 -->

## 类型

- [ ] Go server-sdk / 配置
- [ ] Go migrations / 数据
- [ ] Go server / 路由
- [ ] ui/ui-lib
- [ ] ui/ui-example / 预览站
- [ ] 构建 / CI
- [ ] 文档
- [ ] 其他

## 自查

- [ ] `go -C modules/server-sdk vet ./...`、`go -C modules/server-example vet ./...` 通过
- [ ] `go -C modules/server-sdk test ./...`、`go -C modules/server-example test ./...` 通过
- [ ] 新增路由没有与宿主路由冲突
- [ ] `pnpm -C ui/ui-example typecheck`、`pnpm -C ui/ui-example build` 通过（改动 ui-lib / ui-example 时）
- [ ] 未提交 `.env`、密钥、`dist/`、`.build/`
- [ ] README / `docs/` 已同步

## 备注

<!-- 契约或配置变化、后续计划；标明哪些已实现、哪些仍是设计。 -->
