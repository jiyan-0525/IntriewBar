<div align="center">

# 🎯 InterviewBar (面试吧)

**AI-powered mock interview & coding evaluation agent with Go, Eino, MCP, and isolated Sandbox execution.**

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8.svg?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Gin](https://img.shields.io/badge/Gin-%20-00ADD8.svg?style=flat-square&logo=go&logoColor=white)](https://gin-gonic.com/)
[![Eino](https://img.shields.io/badge/Eino-5C6BC0.svg?style=flat-square&logo=go&logoColor=white)](https://www.cloudwego.io/docs/eino/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL%20%28pgvector%29-4169E1.svg?style=flat-square&logo=postgresql&logoColor=white)](https://github.com/pgvector/pgvector)
[![Redis](https://img.shields.io/badge/Redis-DC382D.svg?style=flat-square&logo=redis&logoColor=white)](https://redis.io)
[![MCP](https://img.shields.io/badge/MCP-10B981.svg?style=flat-square)](https://modelcontextprotocol.io)
[![Docker](https://img.shields.io/badge/Docker-Sandbox-2496ED.svg?style=flat-square&logo=docker&logoColor=white)](https://www.docker.com)
[![AWS](https://img.shields.io/badge/AWS-232F3E.svg?style=flat-square&logo=amazonwebservices&logoColor=white)](https://aws.amazon.com)

<br />
<!-- ![InterviewBar UI Overview](docs/images/ui-overview.png) -->
</div>

InterviewBar (面试吧) is a Go-first AI technical interview agent. It uses **Gin** as the HTTP API gateway, **Eino** to orchestrate multi-turn interviewer agents, **PostgreSQL + pgvector** for resume/question-bank RAG, **Redis** for session state and caching, **MCP** for standardized tool and context integration, and an isolated **Docker Sandbox** to safely run and evaluate live coding solutions.

> 🚧 **Work in Progress (WIP):** Storage layer (PostgreSQL + `pgvector`, Redis), hardened Docker Sandbox (`internal/sandbox`), official Go MCP Server (`internal/mcp`, `cmd/mcp-server`), and Gin API Gateway (`internal/api`, `cmd/api`) are implemented and tested; Eino Agent orchestration is currently under active development.

## Overview

InterviewBar is a portfolio project demonstrating production-oriented Go backend and AI engineering:

- **Go API & Agent Orchestration:** High-performance HTTP services with Gin and multi-step LLM workflows with Eino
- **RAG with PostgreSQL + pgvector:** Resume parsing, interview question bank indexing, and semantic retrieval
- **Session & State Management:** Fast interview state, rate limiting, and caching with Redis
- **MCP Integration:** Standardized tool/resource exposure and external context retrieval via Model Context Protocol
- **Isolated Code Sandbox:** Containerized execution environment with CPU/memory/timeout limits for live coding evaluation

## Planned Workflow

1. **Upload Resume & Select Role:** Candidate uploads a resume (PDF) and picks a target role (e.g., Go Backend Engineer).
2. **Multi-Turn AI Interview:** Eino orchestrates follow-up questions grounded in the candidate's resume and question bank (via `pgvector`).
3. **Live Coding in Sandbox:** Candidate submits code for algorithmic or system tasks; the Sandbox runs tests in an isolated container and returns execution results.
4. **Structured Feedback:** The interviewer agent scores answers and code quality with concrete improvement notes.

## Architecture

```text
User / Client (Web UI or CLI, planned)
 │
 ▼
Gin API Gateway (cmd/api)          auth, session, upload, streaming responses
 │
 ├── Redis                         interview session state, turn history, rate limiting
 ├── Eino Agent Orchestrator       interviewer, resume analyzer, code evaluator
 │    ├── MCP Client / Server      standardized tools (question bank, rubric, resume context)
 │    └── Sandbox Runner           isolated Docker container for code execution & tests
 └── PostgreSQL + pgvector         users, interview records, resume chunks & embeddings
```

| Layer | Technology | Responsibility |
| --- | --- | --- |
| API Gateway | Go + Gin | Public endpoints, session lifecycle, SSE/streaming responses |
| Agent Orchestration | Go + Eino | Multi-turn interview flow, prompt graphs, tool calling |
| Tool Protocol | MCP | Exposing & consuming standardized interview tools and resources |
| Code Execution | Docker Sandbox | Isolated code compilation, test execution, resource/timeout limits |
| Cache & State | Redis | Active interview state, short-term memory, rate limiting |
| Data & Vector Store | PostgreSQL + pgvector | Relational metadata, resume/question-bank embeddings, cosine search |

## Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) (for PostgreSQL + pgvector, Redis, and Sandbox containers)
- Go 1.26+

### 1. Start PostgreSQL (pgvector) and Redis

```bash
docker compose up -d
```

Apply the initial schema:

```bash
docker compose exec -T postgres psql -U interviewbar -d interviewbar < migrations/001_init.sql
```

### 2. Pull Sandbox Runtime Images (Go & Python)

```bash
docker pull golang:1.22-alpine
docker pull python:3.12-alpine
```

### 3. Build & Run the MCP Server

```bash
# Build the MCP server binary
go build -o bin/mcp-server ./cmd/mcp-server

# Run over Streamable HTTP (exposes /mcp and /healthz)
./bin/mcp-server -transport http -addr :8090
curl http://localhost:8090/healthz

# Or run over stdio (for CLI / IDE / Eino MCP clients)
./bin/mcp-server -transport stdio
```

### 4. Run Tests & Checks

```bash
# Fast unit tests (skips live Docker containers)
go test -short -v ./internal/sandbox/... ./internal/mcp/...

# Full Sandbox + MCP tests (runs real isolated Docker containers)
go test -v ./internal/sandbox/... ./internal/mcp/...

# Full repo checks (gofmt, go vet, go test)
make check
```

## Project Layout

```text
cmd/api/           Gin API entry point
cmd/mcp-server/    MCP server CLI (stdio & Streamable HTTP transports)
internal/agent/    Eino agent graphs and interviewer workflows (planned)
internal/mcp/      Official Go MCP SDK server, tools, and coding problem bank
internal/sandbox/  Hardened Docker-based isolated code execution runner (Go & Python)
internal/storage/  PostgreSQL (pgvector) & Redis repositories
migrations/        PostgreSQL schema
docs/              Architecture notes and development plan
```

## Tech Stack

| Area | Technology |
| --- | --- |
| Language | Go 1.26+ |
| Web Framework | Gin |
| Agent Framework | Eino (CloudWeGo) |
| Tool Protocol | MCP (Model Context Protocol) |
| Sandbox | Docker (isolated container execution) |
| Database & Vector | PostgreSQL + pgvector |
| Cache & State | Redis |
| Cloud Deployment | AWS (EC2, RDS, ElastiCache, S3 — planned) |
| CI/CD | GitHub Actions |

## AWS Deployment Plan

Because the live-coding sandbox executes user code inside ephemeral Docker containers, cloud deployment is planned in two stages:

### Stage 1 — Single-Node MVP / Demo (Cost-Effective)
- **Compute:** Single **AWS EC2** instance (Ubuntu, `t3.small` or `t3.medium`) with Docker & Docker Compose.
- **Services:** Run Gin API Gateway, MCP Server, PostgreSQL (`pgvector`), Redis, and the Docker Sandbox on the same host.
- **Ingress & TLS:** Front the API with **Caddy** or **Nginx** for automatic HTTPS termination.
- **Why EC2:** Serverless container runtimes (e.g., AWS Lambda / ECS Fargate) do not permit Docker-in-Docker; EC2 gives direct, controlled access to the Docker daemon for isolated sandbox runs.

### Stage 2 — Cloud-Native Production Architecture
- **Resume Storage (`storage.Store`):** Swap `LocalStore` for an **Amazon S3** implementation behind the existing `storage.Store` interface.
- **Database & Vector Search:** Migrate to **Amazon RDS for PostgreSQL** (with the `pgvector` extension enabled) via `DATABASE_URL`.
- **Session Cache:** Migrate to **Amazon ElastiCache (Redis)** via `REDIS_ADDR`.
- **Compute & Sandbox Isolation:** Run the stateless Gin API + Eino Agent on **ECS / EC2**, and isolate the `mcp-server` + Docker Sandbox on a dedicated EC2 instance restricted by VPC Security Groups (with optional gVisor `runsc` runtime hardening).

## Roadmap

- **Phase 1:** Gin API gateway, Redis session state, PostgreSQL + pgvector schema migration ✅
- **Phase 2:** Isolated Docker Sandbox for live coding execution (`internal/sandbox`) ✅
- **Phase 3:** Official Go MCP Server for standardized interview tools and rubrics (`internal/mcp`) ✅
- **Phase 4:** Eino multi-turn interviewer agent + resume/question-bank RAG (`internal/agent`)
- **Phase 5:** Streaming UI / CLI, CI/CD, and AWS cloud deployment
