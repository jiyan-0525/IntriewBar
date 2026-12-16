<div align="center">

# 📄 DocPilot

**Upload a PDF, ask in natural language, get answers with page-numbered citations.**  

[![Go](https://img.shields.io/badge/Go-1.26+-00ADD8.svg?style=flat-square&logo=go&logoColor=white)](https://go.dev)
[![Python](https://img.shields.io/badge/Python-3.14-3776AB.svg?style=flat-square&logo=python&logoColor=white)](https://www.python.org/)
[![FastAPI](https://img.shields.io/badge/FastAPI-009688.svg?style=flat-square&logo=fastapi&logoColor=white)](https://fastapi.tiangolo.com)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6.svg?style=flat-square&logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL%20%28pgvector%29-4169E1.svg?style=flat-square&logo=postgresql&logoColor=white)](https://github.com/pgvector/pgvector)
[![Docker](https://img.shields.io/badge/Docker-2496ED.svg?style=flat-square&logo=docker&logoColor=white)](https://www.docker.com)
[![Cloud](https://img.shields.io/badge/%20Cloud-4285F4?style=flat-square&logo=cloudflare&logoColor=white)](https://cloud.io)
<!--[![Scaleway](https://img.shields.io/badge/Scaleway-4F0599?style=flat-square&logo=scaleway&logoColor=white)](https://www.scaleway.com)-->
<!--[![DigitalOcean](https://img.shields.io/badge/DigitalOcean-0080FF?style=flat-square&logo=digitalocean&logoColor=white)](https://www.digitalocean.com)-->

<!--*Go API • Python RAG • TypeScript web UI (planned) • PostgreSQL + pgvector • Docker • Scaleway*-->
<br />
<!-- ![DocPilot UI Overview](docs/images/ui-overview.png) -->
</div>
DocPilot is a RAG (retrieval-augmented generation) system for PDF documents. It has a Go API for uploads and metadata, a Python service that parses and chunks the text, and PostgreSQL with pgvector for semantic search. A planned TypeScript web UI will let users upload documents and ask questions. Every answer cites the page and section it came from, so you can check the source instead of trusting the model. Upload and text extraction work today; chunking, retrieval, and question answering are in progress (see [Status](#status)).

> **Latest update — 15.12.2026:** SQLAlchemy has been added to the Python service (`src/docpilot/db.py`). `/upload` now persists documents and page-numbered chunks to PostgreSQL + pgvector when `DATABASE_URL` is set. See [docs/15.12.2026.md](docs/15.12.2026.md) for what changed, how to run it, and how it was verified.

## Overview

DocPilot is a portfolio project that demonstrates:

- Go backend development (API gateway, ingestion)
- Python RAG services (parsing, chunking, retrieval, generation)
- TypeScript web UI (planned; see Phase 7 in the [development plan](DEV_PLAN.md)
- PostgreSQL + pgvector for vector search
- Docker, CI/CD, and cloud deployment (Scaleway)

## Demo

### Upload (working now)

```bash
curl -F "file=@sample.pdf" http://localhost:8000/upload
```

Response from a two-page test PDF:

```json
{
  "filename": "sample.pdf",
  "saved_to": "uploads/sample.pdf",
  "pages": 2,
  "chunks": 1,
  "preview": "DocPilot sample document. Page one describes the mandatory features.\nPage two lists evaluation criteria and forbidden rules.\n"
}
```

### Question answering (planned, Phase 5)

Answers will cite the page and section of every claim. The format is:

```text
Q: What are the mandatory features?

A: The project must implement user login and file upload [p. 1, Mandatory features].
   Evaluation focuses on error handling [p. 2, Evaluation criteria].
```

A web UI screenshot will be added in Phase 7.

## Architecture

```text
User
 │
 ▼
TypeScript Web UI (planned, Phase 7)
 │
 ▼
Go API (cmd/api)                  upload, metadata, validation, auth (planned)
 │
 ▼
Python RAG Service (src/docpilot) parse, chunk, embed, retrieve, generate
 │
 ├── PostgreSQL + pgvector        document metadata, chunks, vectors
 ├── Local storage (uploads/)     raw PDFs (object storage later)
 └── LLM / embedding API          Scaleway Generative APIs
```

| Layer | Language | Responsibility |
| --- | --- | --- |
| Web UI | TypeScript | Document upload, question entry, answer and citation display (planned) |
| API gateway | Go | Public endpoints, upload validation, metadata, forwarding questions to Python |
| Ingestion worker | Go (`cmd/worker`) | Queue jobs: extract → chunk → embed → store (planned) |
| RAG service | Python (FastAPI) | PDF parsing, chunking, retrieval, answer generation, citations |
| Data | PostgreSQL + pgvector | Metadata, chunks, cosine similarity search |

See [docs/archive/DEV_PLAN.md](docs/archive/DEV_PLAN.md) for the full design and roadmap.

## Getting Started

### Prerequisites

- [Docker](https://docs.docker.com/get-docker/) (for PostgreSQL + pgvector and Redis)
- [uv](https://docs.astral.sh/uv/) with Python 3.14
- Go 1.26+

### 1. Start the database and Redis

```bash
docker compose up -d
```

This starts PostgreSQL 16 with pgvector on port `5432` and Redis on port `6379`. The default development credentials are in `docker-compose.yml` and are for local use only.

Apply the schema and point the Python service at the database (persistence via SQLAlchemy is opt-in — if `DATABASE_URL` is unset, uploads are not stored in PostgreSQL):

```bash
docker compose exec -T postgres psql -U docpilot -d docpilot < migrations/001_init.sql
export DATABASE_URL=postgresql+psycopg://docpilot:docpilot_password@localhost:5432/docpilot
```

### 2. Run the Python RAG service

```bash
uv sync
uv run uvicorn docpilot.main:app --port 8000 --reload
```

Check it is running:

```bash
curl http://localhost:8000/healthz
# {"status":"ok"}
```

Upload a PDF:

```bash
curl -F "file=@sample.pdf" http://localhost:8000/upload
```

Uploaded files are saved to `uploads/`, which is git-ignored.

### 3. Run the Go side

```bash
go run ./cmd/api
```

Currently this calls the Python `/healthz` endpoint and prints the response, which verifies Go → Python communication. The Go HTTP server is planned for Phase 2.

### 4. Run checks

```bash
make check   # gofmt, go vet, go test
```

## Project Layout

```text
cmd/api/           Go API entry point
cmd/cli/           CLI (planned, Phase 7)
cmd/worker/        Ingestion worker (planned)
web/               TypeScript web UI (planned, Phase 7)
internal/storage/  Local file storage
src/docpilot/      Python RAG service (FastAPI)
migrations/        PostgreSQL schema
tests/             Python tests (pytest)
docs/              Development plan, dated notes (e.g. docs/15.12.2026.md), and archived plans
```

## Tech Stack

| Area | Technology |
| --- | --- |
| API | Go |
| Web UI | TypeScript (planned) |
| RAG | Python + FastAPI |
| PDF parsing | PyMuPDF |
| Chunking | LangChain Text Splitters |
| Database | PostgreSQL + pgvector |
| ORM | SQLAlchemy (Python service; schema source of truth is `migrations/001_init.sql`) |
| Cloud | Scaleway |
| CI/CD | GitHub Actions |
| Containers | Docker |
| MCP | Model Context Protocol (`FastMCP` / Python SDK, planned) |

## MCP Integration (Planned)

- **DocPilot as an MCP Server:** Expose RAG capabilities (`list_documents`, `search_documents`, `ask_question` with page-numbered citations) as MCP tools/resources from `src/docpilot` so MCP-compatible clients (Claude Desktop, Cursor, IDEs) can query uploaded PDFs directly.
- **DocPilot as an MCP Client:** Allow the Python RAG service to connect to external MCP servers during question answering to pull in additional context alongside PostgreSQL + pgvector chunks.

## Status

**Completed**

- Python FastAPI service with health check
- PDF upload and local storage
- PDF text extraction
- SQLAlchemy models for documents/chunks (`src/docpilot/db.py`); `/upload` persists them when `DATABASE_URL` is set
- Page-by-page chunking with page numbers (`extract_page_chunks` in `src/docpilot/services/pdf_service.py`)
- Go → Python communication

**In progress**

- Embeddings and pgvector storage (Phase 4)
- Go upload endpoint (`POST /documents`)

See [docs/archive/DEV_PLAN.md](docs/archive/DEV_PLAN.md) for the full roadmap.
