# DocPilot Plan

## Part 1: Project Plan


### 1. Goal

#### One-line Goal

Upload PDF documents, ask questions in natural language, and receive answers with page-numbered citations.

#### Project Purpose

DocPilot is a portfolio project designed to demonstrate:

- Go backend development
- Python AI/RAG development
- API design
- PostgreSQL and vector search
- Docker and cloud deployment
- CI/CD workflows

#### Scope

- Single user
- PDF documents
- Résumés and technical documentation
- Local development environment
- Source-aware question answering

#### Out of Scope

- Multi-tenancy
- User management
- Real-time collaboration
- Enterprise features
- Multi-document comparison

---

### 2. Architecture

```text
DocPilot/
├── cmd/
│   ├── api/            # Go API: healthz, upload, call Python service (Phase 1–2)
│   ├── cli/            # CLI: upload / ask (Phase 7)
│   └── worker/         # Ingestion worker (Phase 3+, currently empty)
├── internal/
│   ├── api/            # HTTP routes and handlers (Phase 1–2)
│   ├── documents/      # Document metadata (Phase 2, 6)
│   ├── storage/        # Local file storage local.go (Phase 2, exists)
│   ├── chunking/       # Chunk result queries (Phase 3)
│   └── observability/  # Structured logging, request IDs (Phase 10)
├── src/
│   └── docpilot/       # Python RAG Service (FastAPI)
│       ├── main.py     # Entry: /healthz, /upload (Phase 1–2, exists)
│       ├── services/
│       │   ├── pdf_service.py   # PDF parsing and chunking (Phase 2–3, empty file exists)
│       │   └── rag_service.py   # Retrieval, generation, citations (Phase 4–5, empty file exists)
│       └── ...         # Later: db.py (pgvector), citations.py (Phase 5–6)
├── docs/
│   ├── 2026-12-09.md   # Task checklists per phase (dated)
│   └── archive/        # Historical plans
├── migrations/
│   └── 001_init.sql    # documents / document_chunks / pgvector (Phase 6, exists)
├── web/                # Web UI (Phase 7)
├── tests/              # Go and Python tests (Phase 8)
├── uploads/            # Local PDF storage directory (Phase 2, created at runtime)
├── Makefile            # test / vet / fmt / check
├── docker-compose.yml  # PostgreSQL + pgvector, Redis (Phase 8)
└── pyproject.toml      # Python dependencies (uv)
```

#### Responsibilities

**Go API**

- Public API endpoints
- File upload
- Request validation
- Metadata management
- Service orchestration
- Authentication and rate limiting (Phase 10)
- Audit logging

**Python RAG Service**

- PDF parsing
- Text extraction
- Text chunking
- Embeddings
- Retrieval
- Answer generation
- Citation generation

#### Go / Python Boundary

| Layer | Owner | Responsibility |
| --- | --- | --- |
| API Gateway & Upload | Go (`cmd/api`) | `POST /documents`, `GET /documents/{id}`, forwards questions to the Python service |
| Ingestion Pipeline | Go (`cmd/worker`) | Pops jobs from a Redis queue → text extraction → chunking → batch embeddings → insert into `document_chunks` |
| Agent Orchestrator | Python (`src/docpilot`) | Embeds the question → cosine search in Postgres → intent routing → type-specific analyzer → answer with citations |

#### Question Answering Design

**Intent routing**: each question is routed to one analyzer by keyword match.

| Intent | Trigger examples | Behavior |
| --- | --- | --- |
| `subject_42` | mandatory, forbidden, evaluation, turn in | Summarize goal, mandatory features, forbidden rules, evaluation criteria |
| `resume` | jd, resume, cv, fit | Extract skills and experience, evaluate fit against a JD |
| `general_qa` | (default) | Answer strictly from the provided context |

**Citation format**: each cited source is labeled `[p. X, Section]`. Duplicate `(page, section)` pairs are merged into one citation.

---

### 3. Technology Choices

| Area | Choice |
| --- | --- |
| API Backend | Go (net/http) |
| RAG Service | Python + FastAPI |
| Dependency Management | uv |
| PDF Parsing | PyMuPDF |
| Text Chunking | LangChain Text Splitters |
| Vector Database | PostgreSQL + pgvector |
| Storage | Local filesystem → Object Storage |
| Models | Scaleway Generative APIs |
| Cloud | Scaleway |
| Containers | Docker |
| CI/CD | GitHub Actions |
| Infrastructure | Terraform (later) |

---

### 4. Phases

| Phase | Name | Status | Acceptance |
| --- | --- | --- | --- |
| 0 | Foundation | ✅ | Repository, Go module, Python project, Makefile |
| 1 | Service Skeleton | ✅ | Go and Python start; health checks return HTTP 200 |
| 2 | Document Upload | 🚧 | Valid PDF uploads; invalid files are rejected |
| 3 | Text Extraction & Chunking | 🚧 | PDF is split into chunks; page numbers are preserved |
| 4 | Retrieval | Planned | Relevant chunks returned with correct page references |
| 5 | Question Answering | Planned | Answers contain source pages; no hallucination when evidence is missing |
| 6 | Persistence | Planned | Chunks stored permanently; semantic search works |
| 7 | User Interface | Planned | Full flow (upload → ask → citations) can be demonstrated |
| 8 | Containers & CI/CD | Planned | Project builds automatically |
| 9 | Cloud Deployment | Planned | Public URL; upload and ask work online |
| 10 | Production Readiness | Planned | Observability, security, reliability, and backup in place |
| 11 | Evaluation | Planned | Evaluation report with retrieval, citation, and refusal metrics |

#### Cloud and Model Decisions

**Chosen**: Scaleway (Personal Project account), Serverless Containers, Managed PostgreSQL with pgvector, Object Storage, and Generative APIs through the OpenAI-compatible interface.

- Serverless models are currently hosted only in Paris (fr-par); a fixed region needs Dedicated Deployment.
- Record model deprecation dates so a retirement does not break the service.

**Alternatives**

| Option | Notes | Status |
| --- | --- | --- |
| GCP | Cloud Run + Cloud SQL + GCS + Vertex AI | Backup |
| STACKIT | German; serves only businesses and public bodies | Not usable for individuals |
| DigitalOcean DB + backend | Managed PostgreSQL supports pgvector (extension `vector`); US company, check DPA; models stay on Scaleway | Backup |
| OVHcloud | French, EU hosting; AI Endpoints in Gravelines; no direct Serverless Containers equivalent | Backup |
| IONOS AI Model Hub | Inference in Germany; serves only businesses | Not usable for individuals |

#### Production Requirements

- **Observability**: structured logs with request IDs, metrics, distributed tracing, LLM tracing (Langfuse or LangSmith)
- **Security**: API key authentication, rate limiting, audit log, service-to-service auth, secrets from a secret manager
- **Data**: retention policy for uploads and logs, deletion endpoint, encryption at rest
- **Reliability**: timeouts, retries with backoff, and request size limits on outbound calls
- **Infrastructure**: Terraform, CI/CD to staging, tested backup and restore, runbook

---

### 5. Milestones

| Milestone | Success Criteria |
| --- | --- |
| M1 | Go ↔ Python communication works |
| M2 | Upload PDF and extract text |
| M3 | Display chunks with page numbers |
| M4 | Answer questions with citations |
| M5 | Vector search works |
| M6 | Deploy to Scaleway |
| M7 | Production-ready demo with a published evaluation report |

---

### 6. Open Questions

- LangGraph or custom workflow?
- PostgreSQL immediately or later?
- Local models or Scaleway APIs during development?
- Which TypeScript framework and build tooling should the web UI use?
- Verify pgvector support on Scaleway PostgreSQL
- Keep `/v1` API versioning or use unversioned paths?
- Redis job queue or direct in-process ingestion?
- Naming of the 42 subject analyzer (`subject_42`) and resume analyzer (`resume`)
- Service-to-service: HTTP or gRPC?
- Service-to-service auth: signed token or mTLS?
- LLM tracing tool: Langfuse (self-hosted) or LangSmith?

## Part 2: Development Plan (v2)


### 1. Goal

- **One-line goal**: Upload PDF documents, ask questions in natural language, and get answers with source page citations.
- **Architecture principle**: RAG / agent logic in Python; the public API, document management, auth, and scheduling in Go; the whole system deployed to a public cloud.
- **MVP scope**: Single user, 1–2 document types (carried over from plan.md: résumés and technical docs), focused on the Go backend.
- **Out of MVP scope**: Multi-tenancy and full user management, real-time transaction data, credit decisions, multi-document comparison.

### 2. System Architecture

```
            ┌──────────────┐
  User ───► │  Go API      │  upload / query / auth / rate limit / audit log
            └──────┬───────┘
                   │ HTTP (or gRPC)
            ┌──────▼───────┐        ┌──────────────────┐
            │ Python RAG   │ ─────► │ Vector store     │
            │ parse/chunk/ │        │ pgvector         │
            │ retrieve     │        │ (managed Postgres)│
            │ agent/LLM    │        └──────────────────┘
            └──────┬───────┘
                   │
            ┌──────▼───────┐        ┌──────────────────┐
            │ Object       │        │ LLM / Embedding  │
            │ storage      │        │ Scaleway / Vertex│
            │ raw PDFs     │        │ AI or self-hosted│
            │ (S3-compat.) │        └──────────────────┘
            └──────────────┘
```

**Responsibilities**

| Module | Language | Responsibility |
| --- | --- | --- |
| Go API | Go (`net/http` or chi) | Public endpoints, upload validation, document metadata, calling the RAG service, audit log, health checks |
| RAG service | Python (FastAPI) | PDF parsing, chunking, embeddings, retrieval, agent orchestration, LLM calls |
| Data store | PostgreSQL + pgvector | Document metadata, chunks, vectors |
| File storage | Scaleway Object Storage (GCS as alternative; local directory for development) | Raw PDFs |
| Models | Scaleway Generative APIs (alternatives: Vertex AI, self-hosted open models) | Answer generation and embeddings |

**Service contract**: HTTP JSON between Go and Python (MVP). The contract lives in `api/openapi.yaml`, and each side generates or validates against it. gRPC can come later.

### 3. Technology Choices

| Area | Choice | Status |
| --- | --- | --- |
| Backend API | Go + `net/http` (or chi) | Decided |
| RAG service | Python 3.12 + FastAPI | Decided |
| Agent orchestration | LangGraph | Open (alternative: hand-written flow) |
| PDF parsing | pypdf / pdfplumber (tables) | Open |
| Database | PostgreSQL 16 + pgvector | Decided (pgvector on Scaleway still to be verified) |
| Vector search | pgvector (from stage 4) | Decided |
| Models | Scaleway Generative APIs (chosen); alternatives: Vertex AI, self-hosted (Ollama, vLLM) | Decided (Scaleway) |
| Frontend | TypeScript web UI | Planned (Phase 7; framework and build tooling to be decided) |
| Deployment | Docker + Scaleway (Serverless Containers / Kapsule + Managed PostgreSQL); alternatives: GCP, STACKIT, DigitalOcean, OVHcloud | Decided (Scaleway) |
| CI/CD | GitHub Actions | Decided |

### 4. Phase Plan

#### Phase 0: Repository and engineering basics

- [x] Go directory layout (`cmd/api`, `internal/...`)
- [x] `go test` and `make check`
- [x] README run instructions
- [ ] Add a `rag/` directory: Python project (uv or poetry), ruff, pytest
- [ ] Add `api/openapi.yaml`: define the interface between Go and Python
- [ ] `docker-compose.yml`: run Postgres + pgvector locally

#### Phase 1: Both services skeleton

- [ ] Go: `cmd/api` starts the HTTP server, `GET /healthz`
- [ ] Python: FastAPI starts, `GET /healthz`
- [ ] Go calls Python `/healthz`, end-to-end connection works
- [ ] Test: both health checks return 200

#### Phase 2: Document upload (Go)

- [ ] `POST /documents` accepts PDF (multipart)
- [ ] Validate file type (magic bytes) and size
- [ ] Save the raw file to a local directory (switch to object storage later)
- [ ] Write document metadata (ID, file name, size, time, status)
- [ ] Test: valid PDF succeeds, non-PDF is rejected, oversized file is rejected

#### Phase 3: Text extraction and chunking (Python)

- [ ] Python: accept a file path or bytes, extract text and tables per page
- [ ] Chunk by paragraph or fixed length, with overlap
- [ ] Return chunk list with page numbers
- [ ] Go exposes an endpoint to view chunks, forwarded to Python
- [ ] Test: chunk length, overlap, empty pages, correct page numbers

#### Phase 4: Retrieval (Python; Go forwards)

- [ ] Start with keyword retrieval (BM25 or simple matching)
- [ ] Connect the embedding model and write vectors to pgvector
- [ ] Implement top-k vector search returning chunks and page numbers
- [ ] Test: correct ranking and correct source pages

#### Phase 5: Q&A and agent (Python; Go exposes)

- [ ] `POST /ask`: Go receives the question → calls Python → returns answer and sources
- [ ] Python connects to the LLM (a placeholder implementation is fine for the MVP)
- [ ] Agent flow: retrieve → check whether there is evidence → generate answer → attach citations
- [ ] When there is no evidence, clearly answer "not found in the document"
- [ ] Test: answers include sources; no fabrication when there is no evidence

#### Phase 6: Security and audit (mainly Go)

- [ ] Simple API key auth (MVP)
- [ ] Request rate limiting
- [ ] Audit log: who asked what and which sources were cited (mask sensitive fields)
- [ ] Test: requests without a key are rejected

#### Phase 7: Evaluation

- [ ] Prepare 20–30 questions with reference answers and source pages
- [ ] Metrics: retrieval hit rate, citation accuracy, correct refusal rate
- [ ] Store results in `docs/eval/` and compare them in CI

#### Phase 8: Containers and CI

- [ ] `Dockerfile.api` (Go, multi-stage build)
- [ ] `Dockerfile.rag` (Python, multi-stage build)
- [ ] GitHub Actions: `go test` + `pytest` + `ruff` + TypeScript type-check/tests/build → build images → push to the container registry

#### Phase 8b: Observability, security, and operations

- [ ] Structured JSON logs in Go and Python, with a request ID passed through every call
- [ ] Metrics (request count, latency, error rate, token usage) exposed for scraping
- [ ] Distributed tracing with OpenTelemetry across Go → Python → model API
- [ ] LLM tracing: record prompts, retrieved chunks, and answers (mask personal data); evaluate options such as Langfuse (self-hosted) or LangSmith
- [ ] Service-to-service auth between Go and Python (signed token or mTLS) instead of an open internal endpoint
- [ ] Timeouts, retries with backoff, and request size limits on every outbound call
- [ ] Data policy: retention period for uploads and logs, deletion endpoint, encryption at rest
- [ ] Secrets only from environment or the cloud secret manager; no secrets in the repository (add secret scanning to CI)
- [ ] Infrastructure as code (Terraform) for the chosen cloud, so the environment can be recreated
- [ ] CI/CD: automated tests, lint, image build, and deploy to a staging environment on merge
- [ ] Backup and restore: test restoring the database and the object storage bucket once
- [ ] Runbook: short document on how to deploy, roll back, and check health

#### Phase 9: Cloud deployment (Scaleway chosen; GCP, STACKIT, DigitalOcean, OVHcloud as alternatives)

**Option A: GCP (alternative)**

- [ ] Cloud Run: deploy the Go API and the Python RAG service (two services, private networking between them)
- [ ] Cloud SQL (PostgreSQL + pgvector)
- [ ] GCS for raw PDFs
- [ ] Secret Manager for secrets
- [ ] Least-privilege IAM, separate service accounts
- [ ] Models: start with Vertex AI; for a local model, use a GPU VM or GKE node

**Option B: Scaleway (current choice; French company, personal project account available, data processed in the EU)**

- [x] Create a Scaleway account with the "Personal Project" type (personal account, no company needed)
- [ ] Runtime: deploy the Go API and the Python RAG service on Serverless Containers (or Kapsule Kubernetes for more control)
- [ ] Managed PostgreSQL for document metadata and vectors (the official tutorial uses pgvector, but verify on a real instance before relying on it)
- [ ] Object Storage for raw PDFs (S3-compatible SDK)
- [ ] Generative APIs (serverless): chat with Llama 3.3 70B or gpt-oss-120b; embeddings with qwen3-embedding-8b or bge-multilingual-gemma2; connect via the OpenAI-compatible interface (LangChain `ChatOpenAI` / `OpenAIEmbeddings`)
- [ ] Note: serverless models are currently hosted only in Paris (fr-par). For a fixed region, use Dedicated Deployment (billed by the hour)
- [ ] Model versions: record deprecation dates so a model retirement does not break the service
- [ ] Secret Manager for secrets and the API key
- [ ] Cost: serverless has a 1M-token free tier; use local PostgreSQL (Docker) during development and only create cloud databases later
- [ ] Smoke test: upload a PDF in production and ask a question successfully

**Option C: STACKIT (German, alternative, not in use)**

> Note: STACKIT only serves businesses, legal entities, and public-law bodies, so individuals cannot sign up. Enable this option only if a company is set up later.

- [ ] Confirm company registration requirements (company registration, business licence, etc.)
- [ ] Runtime: Cloud Foundry (fastest to start) or Kubernetes Engine (SKE, more control) for the Go API and the Python RAG service
- [ ] PostgreSQL Flex for document metadata and vectors; confirm pgvector support before relying on it
- [ ] Object Storage for raw PDFs (S3-compatible SDK)
- [ ] AI Model Serving: chat with Llama 3.3 70B or GPT-OSS 120B; embeddings with E5 Mistral 7B; connect via the OpenAI-compatible interface (LangChain `ChatOpenAI`)
- [ ] Model versions: record deprecation dates to avoid outages when a model is retired (e.g. Qwen3.6 27B)
- [ ] Secrets Manager / KMS for keys and AI service tokens
- [ ] Cost: use local PostgreSQL (Docker) during development; cloud managed instances later (about €90/month for a single node)
- [ ] Smoke test: upload a PDF in production and ask a question successfully

**Option D: DigitalOcean database and backend + Scaleway models (alternative)**

> Rationale: DigitalOcean is already familiar, its managed PostgreSQL officially supports pgvector, and the models stay on an EU provider. DigitalOcean is a US company, so data-processing terms need to be checked. Its serverless inference does not clearly state EU processing, so models are kept on Scaleway.

- [ ] Create a DigitalOcean Managed PostgreSQL cluster with the `vector` extension (`CREATE EXTENSION vector;`; note the name is `vector`, not `pgvector`), in a European region (e.g. Frankfurt)
- [ ] Deploy the Go API and the Python RAG service on App Platform
- [ ] Models: keep using Scaleway Generative APIs (see Option B)
- [ ] Check the DigitalOcean DPA (Data Processing Agreement) and data-location terms for personal data
- [ ] Smoke test: upload a PDF in production and ask a question successfully

**Option E: OVHcloud (alternative, French, EU hosting)**

- [ ] Public Cloud project with a payment method (required to use AI Endpoints)
- [ ] Managed PostgreSQL with pgvector (official tutorial available) and S3-compatible Object Storage (Frankfurt, Paris, and other regions)
- [ ] AI Endpoints: OpenAI-compatible API hosted in France (Gravelines)
- [ ] Runtime: OVHcloud has no direct equivalent of Serverless Containers; plan for VMs or managed Kubernetes
- [ ] Smoke test: upload a PDF in production and ask a question successfully

**Alternative: IONOS AI Model Hub (Berlin, Germany)**: all inference happens in Germany, but it serves only businesses (Gewerbetreibende), so individuals cannot use it. Not included.

#### Phase 10: Demo interface

- [ ] Minimal web page: upload, ask, show the answer and sources
- [ ] Or CLI: `docpilot upload` / `docpilot ask`

### 5. Milestones and Acceptance Criteria

| Milestone | Acceptance criteria | Estimated time |
| --- | --- | --- |
| M1: Both services skeleton | Go and Python both start; Go can call Python | TBD |
| M2: Upload and chunking | Upload one PDF and see chunks with page numbers | TBD |
| M3: Q&A | Questions return answers with page-numbered sources; refuse when there is no evidence | TBD |
| M4: Security and evaluation | API key, audit log, evaluation report | TBD |
| M5: Cloud | A live URL where you can upload and ask questions | TBD |
