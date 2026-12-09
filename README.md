# DocPilot

A Go + Python RAG system for PDF question answering with source citations.

Upload a PDF, ask questions in natural language, and get answers that point back to the page they came from.

> 🚧 **Work in progress.** Upload and text extraction work. Chunking, retrieval, and question answering are in development. See [Status](#status).

## Overview

DocPilot is a portfolio project that demonstrates:

- Go backend development (API gateway, ingestion)
- Python RAG services (parsing, chunking, retrieval, generation)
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
internal/storage/  Local file storage
src/docpilot/      Python RAG service (FastAPI)
migrations/        PostgreSQL schema
docs/              Development plan and archived plans
```

## Tech Stack

| Area | Technology |
| --- | --- |
| API | Go |
| RAG | Python + FastAPI |
| PDF parsing | PyMuPDF |
| Chunking | LangChain Text Splitters |
| Database | PostgreSQL + pgvector |
| Cloud | Scaleway |
| CI/CD | GitHub Actions |
| Containers | Docker |

## Status

**Completed**

- Python FastAPI service with health check
- PDF upload and local storage
- PDF text extraction
- Go → Python communication

**In progress**

- Text chunking with page numbers
- Go upload endpoint (`POST /documents`)

See [docs/archive/DEV_PLAN.md](docs/archive/DEV_PLAN.md) for the full roadmap.
