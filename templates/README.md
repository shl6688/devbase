# 应用模板元数据

模板目录。模板是**可以复制出去**的完整应用骨架，不是运行库。

当前只定义默认模板的描述，不包含模板页面代码：

```text
templates/default/
├── README.md
└── template.json
```

后续 `devbase create` 会读取模板元数据，把 Go 服务端、React 前端与选中的双端插件装配成新项目，并生成生产构建所需的嵌入资源。