# DocPilot

Upload a PDF, ask questions in natural language, and get answers with source citations (page numbers and sections).

> Status: early development (phase 0). The CLI is a prototype, and the API, ingestion worker, and RAG service are not implemented yet.

## What it does

1. You upload a PDF through the Go API.
2. A worker extracts the text page by page, splits it into chunks, and creates embeddings.
3. The chunks and their vectors are stored in PostgreSQL with pgvector.
4. When you ask a question, the Python agent finds the most relevant chunks and writes an answer that cites its sources, such as `[p. 3, Mandatory Part]`.

## Tech stack

| Area | Technology |
| --- | --- |
| Backend API and worker | Go (`net/http`, pgx) |
| RAG and agent service | Python 3.12, FastAPI |
| Database | PostgreSQL 16 + pgvector |
| Job queue | Redis (planned) |
| PDF parsing | `pdftotext` (Poppler) |
| Models | Scaleway Generative APIs (planned; OpenAI-compatible) |
| Cloud | Scaleway (planned) |
| Local services | Docker Compose |

## Project plan

The full plan, with phases, milestones, and open decisions, is in [plan1.md](plan1.md). The older plan is in [plan.md](plan.md).

## Quick start

### Prerequisites

- Go 1.26 or newer
- [uv](https://docs.astral.sh/uv/) (Python package manager), with Python 3.12
- Docker and Docker Compose (needed for the database; optional until phase 1)
- `make` (optional)

### 1. Check the Go code

```bash
make check
```

This runs the formatting check, `go vet`, and `go test`.

### 2. Run the CLI prototype

```bash
go run ./cmd/cli ask "What are the mandatory features?"
```

For now it prints a placeholder answer.

### 3. Start the database (optional until phase 1)

```bash
docker compose up -d
```

This starts PostgreSQL with pgvector and Redis. Stop them with `docker compose down`.

### 4. Run the Python service (coming in phase 1)

```bash
cd rag
uv run uvicorn app.main:app --reload
```

## Project structure

```text
cmd/
├── api/       # HTTP API entry point (not implemented yet)
├── cli/       # Command-line interface (prototype)
└── worker/    # Ingestion worker entry point (not implemented yet)
internal/
└── storage/   # Stores uploaded PDFs on local disk
migrations/    # Database schema (SQL)
rag/           # Python RAG and agent service (in progress)
```

## Design notes

- [README_python.md](README_python.md): Python agent design and Go/Python responsibilities
