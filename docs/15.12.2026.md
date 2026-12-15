# 15.12.2026 — SQLAlchemy Added to the Python Service

## Summary

DocPilot did **not** use SQLAlchemy before today: it was not in
`pyproject.toml` / `uv.lock`, there were no SQLAlchemy imports in `src/`, and
the Python service did not talk to the database at all. The database was only
defined as PostgreSQL + pgvector (Docker Compose + `migrations/001_init.sql`).

SQLAlchemy has now been added to the Python RAG service. Documents and chunks
uploaded through `POST /upload` can be persisted to PostgreSQL when
`DATABASE_URL` is configured.

## What Changed

### Dependencies (`pyproject.toml`, `uv.lock`)

Added via `uv add`:

- `sqlalchemy>=2.1.10` — ORM / database toolkit
- `psycopg[binary]>=3.3.10` — PostgreSQL driver (`postgresql+psycopg://...`)
- `pgvector>=0.5.1` — provides the `Vector` column type for embeddings

### New database layer (`src/docpilot/db.py`)

- `Document` and `DocumentChunk` SQLAlchemy models mirroring
  `migrations/001_init.sql`. The migration file remains the source of truth
  for the schema — the models do not create the pgvector extension or the
  `ivfflat` index.
- `embedding` uses pgvector's `Vector(1536)` type and is nullable: it stays
  `NULL` until embeddings are computed (Phase 4).
- `SessionLocal` session factory, a `get_db()` FastAPI dependency, and a
  `save_document()` helper that stores a document plus its
  `(page_number, content)` chunks in one transaction.
- Chunk `id` is `BIGSERIAL` on PostgreSQL (matching the migration) and
  `INTEGER` on SQLite via `with_variant`, because SQLite autoincrement only
  works for `INTEGER PRIMARY KEY`. This lets the tests run on SQLite.

### Upload endpoint (`src/docpilot/main.py`)

- The inline PDF parsing in `main.py` was replaced by the shared
  `pdf_service` code.
- If `DATABASE_URL` is set, `/upload` now saves the document and its chunks
  through SQLAlchemy and returns the new document id:

  ```json
  {
    "filename": "sample.pdf",
    "saved_to": "uploads/sample.pdf",
    "pages": 2,
    "chunks": 2,
    "preview": "...",
    "document_id": "44e904e3-7ebd-458b-b105-91b7ee0bc792"
  }
  ```

- If `DATABASE_URL` is **not** set, nothing is stored and `document_id` is
  `null` — persistence is opt-in, so the service still runs without a
  database. If `DATABASE_URL` *is* set but PostgreSQL is unreachable or the
  migration was not applied, `/upload` returns a 500 error.

### Page-by-page chunking (`src/docpilot/services/pdf_service.py`)

- New `extract_page_chunks()` returns `(pages, full_text, page_chunks)`,
  where each chunk is a `(page_number, chunk_text)` pair (1-based). Chunks
  now keep the page they came from, which is required for storage and for
  page citations later.
- The existing `extract_chunks()` function is kept as a wrapper returning
  `(pages, [chunk_text, ...])`, so old callers keep working.
- Note: because chunks no longer span page boundaries, the `chunks` count
  in the `/upload` response can differ slightly from before for multi-page
  PDFs.
- Added `src/docpilot/services/__init__.py` so the subpackage is packaged
  correctly.

### Tests (`tests/`)

New Python tests (the project had none before):

- `tests/test_db.py` — models mirror the migration tables; `save_document()`
  persists a document and its chunks with correct page numbers on SQLite.
- `tests/test_pdf_service.py` — per-page chunking preserves page numbers;
  `extract_chunks()` stays backward compatible.

### Docs and repo hygiene

- `README.md` — SQLAlchemy setup instructions (`DATABASE_URL` + applying
  `migrations/001_init.sql`), ORM row in the tech-stack table, updated
  status, and a link to this note.
- `.gitignore` — ignore `.venv/`.

## How to Use

```bash
docker compose up -d postgres
docker compose exec -T postgres psql -U docpilot -d docpilot < migrations/001_init.sql
export DATABASE_URL=postgresql+psycopg://docpilot:docpilot_password@localhost:5432/docpilot

uv sync
uv run uvicorn docpilot.main:app --port 8000 --reload
curl -F "file=@sample.pdf" http://localhost:8000/upload
```

Without the `DATABASE_URL` export (and migration), uploads behave as before
and are not stored in PostgreSQL.

## Verification (15.12.2026)

- `uv run pytest -q` — **4 passed**.
- `uv run ruff check` — clean on the new/touched Python files. (Two
  pre-existing findings remain in `main.py`: `File(...)` in argument
  defaults and blocking file I/O in the async handler — both patterns were
  already in the original code.)
- **End-to-end on real PostgreSQL + pgvector** (Docker): applied
  `migrations/001_init.sql`, uploaded a generated 2-page PDF, and confirmed
  `POST /upload` returned `200` with a `document_id` and that the rows were
  stored in `documents` / `document_chunks` with the right page numbers.
- Also verified through SQLAlchemy on PostgreSQL: writing a 1536-dimension
  embedding to `document_chunks.embedding` and reading it back, and a
  `cosine_distance` nearest-neighbour query. The test database was removed
  afterwards (`docker compose down -v`).
- `go test ./...` passes. `make check` still fails on **pre-existing**
  `gofmt` issues in `cmd/api/main.go` and `internal/client/rag.go`, which
  this change did not touch.

## Next Steps

- Phase 4: compute embeddings and fill `document_chunks.embedding`.
- Use `get_db()` for retrieval queries (cosine search with citations).
- The Go side still has no database code; it declares `pgx` / `pgvector-go`
  in `go.mod` (indirect, unused) for the planned ingestion worker.
