# server-example

服务端骨架 + 任务 CRUD demo，本 module 是基础应用案例。demo 只用于展示分层写法，不是生产实现，接口无认证。业务应用基于这个 example 的架构设计与 SDK 组件的最佳实践样例构建，业务各自独立。

## 运行

```bash
DATABASE_DSN=file:devbase.db go -C modules/server-example run ./cmd/devbase
# :8080 业务服务 / :8081 健康探针（/healthz、/readyz）
# 无 DATABASE_DSN 时 demo 不挂载，服务端照常启动；:memory: 不共享迁移 schema，会跳过
```

## 接口

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| `POST` | `/api/tasks` | 创建，初始 `todo` |
| `GET` | `/api/tasks` | 列表；`status`、`q`、`limit`、`offset` |
| `GET` | `/api/tasks/stats` | 各状态计数；api → dao 只读直调示例 |
| `GET` | `/api/tasks/{id}` | 单条 |
| `PATCH` | `/api/tasks/{id}` | 局部更新；`todo → doing → done → todo` |
| `DELETE` | `/api/tasks/{id}` | 删除，204 |

契约在 [`api/rest/task/openapi.yaml`](api/rest/task/openapi.yaml)，handler 由 `oapi-codegen` 生成到 `api.gen.go`。

## 结构

```text
api/rest/task/         契约 + 生成 handler
server/rest/task.go    handler（package rest）
service/task.go        校验、状态流转（package service）
dao/task.go            tasks 表 SQL（package dao）
cmd/devbase/           装配、迁移、探针
```

- 写路径：api → service → dao；`GET /api/tasks/stats` 无业务规则，走 api → dao。
- dao 不反向上层；多表事务在 service；SQL 只在 dao。
- 新领域按同样文件布局加；同层平铺、类型带 domain 前缀。

## gRPC 契约

`api/grpc/example/` 是应用内服务间 gRPC 模板（proto + 生成代码 + `generate.sh`）：只用于内部服务，不对外、不挂服务端 router；当前无 gRPC 服务端。约定见 [`api/grpc/README.md`](api/grpc/README.md)。

## 检查与生成

```bash
go -C modules/server-example vet ./... && go -C modules/server-example test ./...
golangci-lint run ./...                  # 在本目录执行
sh modules/server-example/api/rest/task/generate.sh
sh modules/server-example/api/grpc/example/generate.sh   # 需 protoc
```
