# DocPilot

上传 PDF 文档，用自然语言提问，得到带来源引用的答案。

> 项目仍在开发中，当前只有 CLI 原型和基础工程结构。

## 环境要求

- Go 1.26
- Docker 与 Docker Compose（用于 PostgreSQL + pgvector、Redis）
- make（可选）

## 快速开始

1. 启动依赖服务：

   ```bash
   docker compose up -d
   ```

2. 运行检查（格式、vet、测试）：

   ```bash
   make check
   ```

3. 运行 CLI：

   ```bash
   go run ./cmd/cli ask "你的问题"
   ```

4. 停止依赖服务：

   ```bash
   docker compose down
   ```

## 目录结构

```text
cmd/
├── api/       # HTTP 服务入口（待实现）
├── cli/       # 命令行入口
└── worker/    # 文档入库 Worker 入口（待实现）
internal/
└── storage/   # 原始 PDF 的本地存储
migrations/    # 数据库迁移脚本
```

## 设计文档

- [README_go.md](README_go.md)：Go 侧设计
- [README_python.md](README_python.md)：Python 侧设计
- [plan.md](plan.md)：开发计划
