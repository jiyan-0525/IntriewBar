| 上传的 PDF    | Agent 应该做什么                         |
| ---------- | ----------------------------------- |
| 简历         | 提取教育、技能、项目、工作经历；支持“我适合这个 JD 吗？”     |
| 42 subject | 识别目标、必做功能、禁止事项、评分标准；支持“这个项目必须实现什么？” |
| 课程讲义       | 保留章节、公式、图表说明；支持概念解释和复习题             |
| 合同         | 抽取条款、义务、期限、风险；支持条款定位和差异比较           |
| 技术文档       | 保留代码块、API、版本号；支持排障和实现指导             |
| 论文         | 抽取摘要、方法、实验、引用；支持批判性阅读               |

```text
Web UI / CLI
     ↓
Go API
     ↓
Upload Service
     ↓
Ingestion Pipeline（Go worker）
 ├─ PDF Parser
 ├─ Document Classifier
 ├─ Layout / Table Extractor
 ├─ Cleaner & Deduplicator
 ├─ Chunker
 ├─ Embedding Service
 └─ Index Writer
     ↓
PostgreSQL + pgvector
     ↓
Agent Orchestrator
 ├─ Intent Router
 ├─ RAG Retriever
 ├─ Document Tools
 ├─ Resume Analyzer
 ├─ Subject Analyzer
 └─ Citation Builder
     ↓
Answer with sources
```

## Go结构

```text
docpilot/
├── cmd/
│   ├── api/
│   └── worker/
├── internal/
│   ├── api/
│   ├── auth/
│   ├── documents/
│   ├── ingestion/
│   ├── parsing/
│   ├── chunking/
│   ├── embedding/
│   ├── retrieval/
│   ├── agent/
│   ├── tools/
│   ├── llm/
│   ├── storage/
│   └── observability/
├── migrations/
├── web/
├── tests/
└── docker-compose.yml
```

## 部署流程

```text
GitHub push
   ↓
GitHub Actions
   ├─ go test
   ├─ docker build
   ├─ push to Artifact Registry
   └─ deploy API to Cloud Run
   └─ deploy worker as Cloud Run Job
        ↓
Cloud Run API
   ↓
Cloud Storage：原始 PDF
Cloud SQL / Neon：PostgreSQL + pgvector
Redis / Cloud Tasks：异步任务
Secret Manager：LLM API key
```
