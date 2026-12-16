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
[![DigitalOcean](https://img.shields.io/badge/DigitalOcean-0080FF.svg?style=flat-square&logo=digitalocean&logoColor=white)](https://www.digitalocean.com)

<br />
<!-- ![InterviewBar UI Overview](docs/images/ui-overview.png) -->
</div>

InterviewBar (面试吧) is a Go-first AI technical interview agent. It uses **Gin** as the HTTP API gateway, **Eino** to orchestrate multi-turn interviewer agents, **PostgreSQL + pgvector** for resume/question-bank RAG, **Redis** for session state and caching, **MCP** for standardized tool and context integration, and an isolated **Docker Sandbox** to safely run and evaluate live coding solutions.

> 🚧 **Work in Progress (WIP):** Storage layer (PostgreSQL + `pgvector`, Redis) and database migrations are implemented and tested; Docker Sandbox, MCP tools, Eino Agent orchestration, and Gin API endpoints are currently under active development.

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
docker compose exec -T postgres psql -U docpilot -d docpilot < migrations/001_init.sql
```

### 2. Run the Go API

```bash
go run ./cmd/api
```

### 3. Run checks

```bash
make check   # gofmt, go vet, go test
```

## Project Layout

```text
cmd/api/           Gin API entry point
internal/agent/    Eino agent graphs and interviewer workflows (planned)
internal/mcp/      MCP server/client tools & resources (planned)
internal/sandbox/  Docker-based isolated code execution runner (planned)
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
| CI/CD | GitHub Actions |

## Roadmap

- **Phase 1:** Gin API skeleton, Redis session state, PostgreSQL + pgvector schema migration
- **Phase 2:** Eino multi-turn interviewer agent + resume/question-bank RAG
- **Phase 3:** MCP integration for standardized interview tools and rubrics
- **Phase 4:** Isolated Docker Sandbox for live coding execution and automated grading
- **Phase 5:** Streaming UI / CLI, CI/CD, and end-to-end demo
