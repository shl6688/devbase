# api/grpc

应用内服务之间的 gRPC 契约目录。**只对内，不对外。**

- 对外接口仍是 REST（`api/rest/<domain>` 的 OpenAPI）；浏览器 / 第三方 / 网关不接触 gRPC。
- gRPC 不挂服务端 HTTP router，不经过服务端中间件链；需要时由服务自己监听独立端口，只在内部网络暴露。
- 同一 domain 同时有 REST 与 gRPC 时共用 service：传输层只做编解码与错误映射，业务规则不复制。
- 错误用 `google.golang.org/grpc/status` + `codes.*`，不复用 REST 的 `server-sdk/errors` JSON 封装。

```text
api/grpc/<domain>/
├── <domain>.proto
├── <domain>.pb.go          # protoc-gen-go，入库
├── <domain>_grpc.pb.go     # protoc-gen-go-grpc，入库
└── generate.sh
```

- 一个 domain 一个目录；proto 与生成代码一起入库，不手改生成文件。
- `package` 用 `<app>.<domain>.v1`，`go_package` 指向本目录，包名 `<domain>pb`。
- 只用 proto3 标量，不 import well-known 类型；时间用 Unix 毫秒。
- 复制模板到别的 module 时，在该 module 的 `go.mod` 补同样的 tool 依赖。

```bash
sh modules/server-example/api/grpc/example/generate.sh   # 需要 protoc 在 PATH
```

当前只有契约与生成代码，没有 gRPC 服务端实现；接入时在服务自己的入口注册，不复用业务服务 `:8080`。
