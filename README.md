# 简单 RAG 项目 (基于 Eino)

基于 Eino 和 Go 实现，用于演示文档加载、索引、检索和简单聊天模型集成, 仅用于学习or快速原型。

快速开始：`go run .`

配置：[config/](./config/)

代码结构（简要）：
- `main.go`：程序入口。
- `config/`：配置相关。
- `dal/`：数据访问层（ Redis 支持）。
- `rag/`：RAG 相关实现（loader、indexer、retriever、chatmodel 等）。
- `testdata/`：示例知识库文档.


