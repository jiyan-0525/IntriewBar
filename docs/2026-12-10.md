# DocPilot Dev Plan

## Development Workflow

- Run `make check` before every commit (gofmt, go vet, go test)
- Python: `uv run pytest` and `uv run ruff check` once tests exist
- TypeScript: run the frontend type-check, tests, and production build once the frontend is initialized
- Each phase ends with its acceptance tests passing

---

## Phase 0 — Foundation ✅

- [x] Go directory layout (`cmd/api`, `internal/...`)
- [x] Go module initialized
- [x] Python project initialized (uv)
- [x] `make check` (gofmt, vet, test)
- [x] README run instructions
- [ ] Configure ruff and pytest for the Python project in `src/docpilot/`
- [ ] `docker-compose.yml`: run PostgreSQL + pgvector locally

## Phase 1 — Service Skeleton ✅

**Go**

- [x] `cmd/api` starts the HTTP server
- [x] `GET /healthz`

**Python**

- [x] FastAPI starts
- [x] `GET /healthz`

**Integration**

- [x] Go calls Python `/healthz`
- [x] End-to-end communication works

**Tests**

- [x] Both health checks return 200

## Phase 2 — Document Upload 🚧

**Go**

- [ ] `POST /documents` accepts PDF (multipart)
- [ ] Validate file type (magic bytes) and size
- [ ] Save the raw file to a local directory (switch to object storage later)
- [ ] Write document metadata (ID, file name, size, time, status)

**Python**

- [x] PDF upload endpoint
- [x] PDF saved to local storage

**Tests**

- [x] Valid PDF uploads successfully
- [ ] Non-PDF is rejected
- [ ] Oversized file is rejected

## Phase 3 — Text Extraction & Chunking

**Python**

- [x] PDF text extraction
- [ ] Page-level extraction
- [ ] Extract tables per page
- [x] Chunk by paragraph or fixed length, with overlap
- [ ] Return chunk list with page numbers

**Go**

- [ ] Endpoint to view chunk results, forwarded to Python

**Tests**

- [ ] Chunk length, overlap, empty pages, correct page numbers

## Phase 4 — Retrieval

- [ ] Keyword retrieval (BM25 or simple matching)
- [ ] `top-k` chunks with page numbers
- [ ] Connect the embedding model
- [ ] Write embeddings to pgvector
- [ ] Vector search returns chunks and page numbers

**Tests**

- [ ] Correct ranking
- [ ] Correct source pages

## Phase 5 — Question Answering

- [ ] `POST /ask`: Go receives the question → calls Python → returns answer and sources
- [ ] Intent routing: `subject_42`, `resume`, `general_qa`
- [ ] Citation builder: `[p. X, Section]`, merge duplicate `(page, section)` pairs
- [ ] Connect the LLM (placeholder implementation is fine at first)
- [ ] Agent flow: retrieve → check evidence → generate → attach citations
- [ ] Return "not found in the document" when there is no evidence

**Tests**

- [ ] Answers include sources
- [ ] No fabrication when there is no evidence

## Phase 6 — Persistence

- [ ] PostgreSQL: document metadata and chunk metadata
- [ ] Apply `migrations/001_init.sql`
- [ ] pgvector: store vectors
- [ ] Cosine similarity search (`<=>`)
- [ ] Optional filter by `document_id`

**Tests**

- [ ] Chunks persist across restarts
- [ ] Semantic search works

## Phase 7 — User Interface

**CLI**

- [ ] `docpilot upload`
- [ ] `docpilot ask`

**Web UI (TypeScript)**

- [ ] Choose and document the frontend framework and build tooling
- [ ] Initialize the frontend with TypeScript and strict type checking
- [ ] Add a typed API client and request/response types for the Go API
- [ ] Upload PDF documents and show upload progress and validation errors
- [ ] Submit questions and display answers with page/section citations
- [ ] Add loading, empty, and error states
- [ ] Add frontend type-check, test, and production-build commands

**Tests**

- [ ] Test API client behavior and key UI states
- [ ] Full flow can be demonstrated: upload → ask → inspect citations

## Phase 8 — Containers & CI/CD

**Docker**

- [ ] `Dockerfile.api` (Go, multi-stage build)
- [ ] `Dockerfile.rag` (Python, multi-stage build)
- [ ] `docker-compose` runs the full stack
- [ ] Add a frontend build/container strategy after the framework and deployment shape are selected

**GitHub Actions**

- [ ] `go test`
- [ ] `pytest`
- [ ] `ruff`
- [ ] TypeScript type-check, tests, and frontend build
- [ ] Build images and push to the container registry

**Tests**

- [ ] Project builds automatically

## Phase 9 — Cloud Deployment

- [x] Create a Scaleway account (Personal Project)
- [ ] Complete Scaleway identity verification
- [ ] Verify pgvector on a Scaleway Managed PostgreSQL instance
- [ ] Deploy the Go API and the Python RAG service on Serverless Containers
- [ ] Object Storage for raw PDFs (S3-compatible SDK)
- [ ] Connect Generative APIs via the OpenAI-compatible interface
- [ ] Record model deprecation dates
- [ ] Store secrets in Secret Manager
- [ ] Smoke test: upload a PDF in production and ask a question

## Phase 10 — Production Readiness

**Observability**

- [ ] Structured JSON logs in Go and Python, with a request ID on every call
- [ ] Metrics: request count, latency, error rate, token usage
- [ ] OpenTelemetry tracing across Go → Python → model API
- [ ] LLM tracing: record prompts, retrieved chunks, and answers (mask personal data)

**Security**

- [ ] API key authentication
- [ ] Request rate limiting
- [ ] Audit log (mask sensitive fields)
- [ ] Service-to-service auth between Go and Python
- [ ] Secret scanning in CI
- [ ] Data retention policy, deletion endpoint, encryption at rest

**Reliability**

- [ ] Timeouts, retries with backoff, and request size limits on outbound calls

**Infrastructure**

- [ ] Terraform for the chosen cloud
- [ ] CI/CD: tests, lint, image build, staging deploy on merge
- [ ] Restore the database and object storage bucket once as a test
- [ ] Runbook: deploy, roll back, check health

**Tests**

- [ ] Requests without an API key are rejected

## Phase 11 — Evaluation

- [ ] Prepare 20–30 questions with reference answers and source pages
- [ ] Measure retrieval hit rate, citation accuracy, correct refusal rate
- [ ] Store results in `docs/eval/`
- [ ] Compare results in CI

---

## Progress Log

### 2026-12-09

**Completed**

- Python FastAPI project setup
- PDF upload endpoint
- PDF storage
- PDF text extraction
- Python health endpoint
- Go health endpoint
- Go → Python communication

**Current Status**

Phase 0 ✅ Phase 1 ✅ Phase 2 🚧 Phase 3 🚧

**Next Step**

Implement chunking using LangChain Text Splitters.
