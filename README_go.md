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



internal/api/handler.go
```bash

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"docpilot/internal/agent"
	"docpilot/internal/storage"
)

const JobQueueKey = "docpilot:jobs"

type Handler struct {
	db     *pgxpool.Pool
	rdb    *redis.Client
	store  storage.Store
	orchestrator *agent.Orchestrator
}

func NewHandler(db *pgxpool.Pool, rdb *redis.Client, store storage.Store, orch *agent.Orchestrator) *Handler {
	return &Handler{db: db, rdb: rdb, store: store, orchestrator: orch}
}

func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/documents", h.UploadDocument)
	mux.HandleFunc("GET /v1/documents/{id}", h.GetDocument)
	mux.HandleFunc("POST /v1/ask", h.Ask)
	return mux
}

func (h *Handler) UploadDocument(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<20) // 32 MB max
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid multipart form"})
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "file field is required"})
		return
	}
	defer file.Close()

	magic := make([]byte, 5)
	n, _ := io.ReadFull(file, magic)
	if n < 5 || string(magic) != "%PDF-" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "uploaded file must be a valid PDF"})
		return
	}

	docType := strings.TrimSpace(r.FormValue("doc_type"))
	if docType == "" {
		docType = "subject_42"
	}

	docID := uuid.NewString()
	combinedReader := io.MultiReader(bytes.NewReader(magic[:n]), file)
	storagePath, err := h.store.SavePDF(docID, combinedReader)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to save PDF"})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	_, err = h.db.Exec(ctx, `
		INSERT INTO documents (id, filename, doc_type, storage_path, status)
		VALUES ($1, $2, $3, $4, 'queued')
	`, docID, header.Filename, docType, storagePath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to insert document"})
		return
	}

	if err := h.rdb.LPush(ctx, JobQueueKey, docID).Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to enqueue job"})
		return
	}

	writeJSON(w, http.StatusAccepted, map[string]string{
		"id":       docID,
		"doc_type": docType,
		"status":   "queued",
	})
}

func (h *Handler) GetDocument(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var doc struct {
		ID           string    `json:"id"`
		Filename     string    `json:"filename"`
		DocType      string    `json:"doc_type"`
		Status       string    `json:"status"`
		ErrorMessage string    `json:"error_message"`
		CreatedAt    time.Time `json:"created_at"`
	}

	err := h.db.QueryRow(r.Context(), `
		SELECT id, filename, doc_type, status, error_message, created_at
		FROM documents WHERE id = $1
	`, id).Scan(&doc.ID, &doc.Filename, &doc.DocType, &doc.Status, &doc.ErrorMessage, &doc.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "document not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "query failed"})
		return
	}
	writeJSON(w, http.StatusOK, doc)
}

func (h *Handler) Ask(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DocumentID string `json:"document_id"`
		Question   string `json:"question"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || strings.TrimSpace(req.Question) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "question is required"})
		return
	}

	resp, err := h.orchestrator.Answer(r.Context(), req.DocumentID, req.Question)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

```

cmd/api/main.go

```bash

package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"docpilot/internal/agent"
	"docpilot/internal/api"
	"docpilot/internal/storage"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbURL := mustEnv("DATABASE_URL", "postgres://docpilot:docpilot_password@localhost:5432/docpilot?sslmode=disable")
	redisAddr := mustEnv("REDIS_ADDR", "localhost:6379")
	uploadDir := mustEnv("UPLOAD_DIR", "./data/uploads")

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer pool.Close()

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer rdb.Close()

	store, err := storage.NewLocalStore(uploadDir)
	if err != nil {
		log.Fatalf("storage: %v", err)
	}

	orch := agent.NewOrchestrator(pool, os.Getenv("OPENAI_API_KEY"))
	h := api.NewHandler(pool, rdb, store, orch)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           h.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Println("API listening on :8080")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
}

func mustEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

```

2. Worker Ingestion (internal/parsing, internal/chunking, internal/embedding, cmd/worker)
internal/parsing/pdf.go (uses pdftotext form-feed \f page breaks cleanly and reliably; add a fallback library if needed)

```bash

package parsing

import (
	"bytes"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type PageText struct {
	PageNumber int
	Text       string
}

func ExtractPages(pdfPath string) ([]PageText, error) {
	cmd := exec.Command("pdftotext", "-layout", pdfPath, "-")
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("pdftotext failed (%s): %w", strings.TrimSpace(stderr.String()), err)
	}

	rawPages := strings.Split(out.String(), "\f")
	pages := make([]PageText, 0, len(rawPages))
	for i, raw := range rawPages {
		cleaned := strings.TrimSpace(raw)
		if cleaned == "" {
			continue
		}
		pages = append(pages, PageText{
			PageNumber: i + 1,
			Text:       cleaned,
		})
	}
	if len(pages) == 0 {
		return nil, strconv.ErrSyntax
	}
	return pages, nil
}

```

internal/chunking/chunker.go

```bash

package chunking

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"docpilot/internal/parsing"
)

type Chunk struct {
	ChunkIndex int
	PageNumber int
	Section    string
	Content    string
}

var sectionPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?im)^(chapter\s+[ivx\d]+[^\n]*)`),
	regexp.MustCompile(`(?im)^(mandatory\s+part[^\n]*)`),
	regexp.MustCompile(`(?im)^(forbidden\s+functions?[^\n]*)`),
	regexp.MustCompile(`(?im)^(external\s+function\(s\)[^\n]*)`),
	regexp.MustCompile(`(?im)^(bonus\s+part[^\n]*)`),
	regexp.MustCompile(`(?im)^(turn-in\s+dir[^\n]*)`),
}

func detectSection(text, current string) string {
	for _, re := range sectionPatterns {
		if m := re.FindStringSubmatch(text); len(m) > 1 {
			return strings.TrimSpace(m[1])
		}
	}
	if current == "" {
		return "General"
	}
	return current
}

func SplitPages(pages []parsing.PageText, maxRunes, overlapRunes int) []Chunk {
	if maxRunes <= 0 {
		maxRunes = 700
	}
	if overlapRunes < 0 || overlapRunes >= maxRunes {
		overlapRunes = 100
	}

	var chunks []Chunk
	idx := 0
	currentSection := "General"

	for _, p := range pages {
		currentSection = detectSection(p.Text, currentSection)
		runes := []rune(p.Text)
		if len(runes) == 0 {
			continue
		}

		start := 0
		for start < len(runes) {
			end := start + maxRunes
			if end > len(runes) {
				end = len(runes)
			}
			content := strings.TrimSpace(string(runes[start:end]))
			if utf8.ValidString(content) && content != "" {
				chunks = append(chunks, Chunk{
					ChunkIndex: idx,
					PageNumber: p.PageNumber,
					Section:    currentSection,
					Content:    content,
				})
				idx++
			}
			if end >= len(runes) {
				break
			}
			start = end - overlapRunes
		}
	}
	return chunks
}

```

internal/embedding/client.go (OpenAI-compatible /v1/embeddings batch client; swap URL/key for any compatible provider)

```bash

package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	apiKey     string
	baseURL    string
	model      string
	httpClient *http.Client
}

func NewOpenAIClient(apiKey string) *Client {
	return &Client{
		apiKey:     apiKey,
		baseURL:    "https://api.openai.com/v1",
		model:      "text-embedding-3-small",
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}

	payload, err := json.Marshal(map[string]any{
		"model": c.model,
		"input": texts,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/embeddings", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("embedding api status %d", resp.StatusCode)
	}

	var parsed struct {
		Data []struct {
			Embedding []float32 `json:"embedding"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, err
	}
	if len(parsed.Data) != len(texts) {
		return nil, fmt.Errorf("expected %d embeddings, got %d", len(texts), len(parsed.Data))
	}

	out := make([][]float32, len(parsed.Data))
	for i, item := range parsed.Data {
		out[i] = item.Embedding
	}
	return out, nil
}

```

cmd/worker/main.go

```bash

package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
	"github.com/redis/go-redis/v9"

	"docpilot/internal/api"
	"docpilot/internal/chunking"
	"docpilot/internal/embedding"
	"docpilot/internal/parsing"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dbURL := envOr("DATABASE_URL", "postgres://docpilot:docpilot_password@localhost:5432/docpilot?sslmode=disable")
	redisAddr := envOr("REDIS_ADDR", "localhost:6379")
	apiKey := os.Getenv("OPENAI_API_KEY")

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("db pool: %v", err)
	}
	defer pool.Close()

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	defer rdb.Close()

	embClient := embedding.NewOpenAIClient(apiKey)
	log.Println("Worker started, waiting on", api.JobQueueKey)

	for ctx.Err() == nil {
		res, err := rdb.BRPop(ctx, 5*time.Second, api.JobQueueKey).Result()
		if err == redis.Nil || ctx.Err() != nil {
			continue
		}
		if err != nil {
			log.Printf("brpop error: %v", err)
			continue
		}
		if len(res) < 2 {
			continue
		}
		docID := res[1]
		if err := processDocument(ctx, pool, embClient, docID); err != nil {
			log.Printf("doc %s failed: %v", docID, err)
			_, _ = pool.Exec(context.Background(), `
				UPDATE documents SET status = 'failed', error_message = $2, updated_at = NOW()
				WHERE id = $1
			`, docID, err.Error())
		}
	}
}

func processDocument(ctx context.Context, pool *pgxpool.Pool, emb *embedding.Client, docID string) error {
	var storagePath string
	err := pool.QueryRow(ctx, `
		UPDATE documents SET status = 'processing', error_message = '', updated_at = NOW()
		WHERE id = $1 RETURNING storage_path
	`, docID).Scan(&storagePath)
	if err != nil {
		return err
	}

	pages, err := parsing.ExtractPages(storagePath)
	if err != nil {
		return err
	}

	chunks := chunking.SplitPages(pages, 700, 100)
	if len(chunks) == 0 {
		return nil
	}

	texts := make([]string, len(chunks))
	for i, c := range chunks {
		texts[i] = c.Content
	}

	vectors, err := emb.EmbedBatch(ctx, texts)
	if err != nil {
		return err
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, `DELETE FROM document_chunks WHERE document_id = $1`, docID)
	if err != nil {
		return err
	}

	for i, c := range chunks {
		_, err = tx.Exec(ctx, `
			INSERT INTO document_chunks (document_id, chunk_index, page_number, section, content, embedding)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, docID, c.ChunkIndex, c.PageNumber, c.Section, c.Content, pgvector.NewVector(vectors[i]))
		if err != nil {
			return err
		}
	}

	_, err = tx.Exec(ctx, `
		UPDATE documents SET status = 'indexed', updated_at = NOW() WHERE id = $1
	`, docID)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

```

3. Cosine Retrieval + SubjectAnalyzer + Citations (internal/retrieval, internal/agent)
internal/retrieval/retriever.go

```bash

package retrieval

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pgvector/pgvector-go"
)

type Match struct {
	ID         int64   `json:"id"`
	DocumentID string  `json:"document_id"`
	ChunkIndex int     `json:"chunk_index"`
	PageNumber int     `json:"page_number"`
	Section    string  `json:"section"`
	Content    string  `json:"content"`
	Similarity float64 `json:"similarity"`
}

type Retriever struct {
	db *pgxpool.Pool
}

func New(db *pgxpool.Pool) *Retriever {
	return &Retriever{db: db}
}

func (r *Retriever) SearchByVector(ctx context.Context, queryVec []float32, docID string, limit int) ([]Match, error) {
	if limit <= 0 {
		limit = 6
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, document_id, chunk_index, page_number, section, content,
		       1 - (embedding <=> $1::vector) AS similarity
		FROM document_chunks
		WHERE ($2 = '' OR document_id = $2)
		ORDER BY embedding <=> $1::vector
		LIMIT $3
	`, pgvector.NewVector(queryVec), docID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var matches []Match
	for rows.Next() {
		var m Match
		if err := rows.Scan(&m.ID, &m.DocumentID, &m.ChunkIndex, &m.PageNumber, &m.Section, &m.Content, &m.Similarity); err != nil {
			return nil, err
		}
		matches = append(matches, m)
	}
	return matches, rows.Err()
}

```

internal/agent/orchestrator.go

```bash

package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"docpilot/internal/embedding"
	"docpilot/internal/retrieval"
)

type Citation struct {
	PageNumber int    `json:"page_number"`
	Section    string `json:"section"`
	Label      string `json:"label"`
}

type AnswerResponse struct {
	Intent    string     `json:"intent"`
	Answer    string     `json:"answer"`
	Citations []Citation `json:"citations"`
}

type Orchestrator struct {
	emb        *embedding.Client
	retriever  *retrieval.Retriever
	apiKey     string
	baseURL    string
	chatModel  string
	httpClient *http.Client
}

func NewOrchestrator(db *pgxpool.Pool, apiKey string) *Orchestrator {
	return &Orchestrator{
		emb:        embedding.NewOpenAIClient(apiKey),
		retriever:  retrieval.New(db),
		apiKey:     apiKey,
		baseURL:    "https://api.openai.com/v1",
		chatModel:  "gpt-4o-mini",
		httpClient: &http.Client{Timeout: 45 * time.Second},
	}
}

func routeIntent(question string) string {
	q := strings.ToLower(question)
	keywords := []string{"mandatory", "forbidden", "allowed", "evaluation", "turn in", "norminette", "必做", "禁止", "评分", "要求", "必须实现"}
	for _, kw := range keywords {
		if strings.Contains(q, kw) {
			return "subject_42_analysis"
		}
	}
	return "general_qa"
}

func (o *Orchestrator) Answer(ctx context.Context, docID, question string) (*AnswerResponse, error) {
	intent := routeIntent(question)

	queries := []string{question}
	if intent == "subject_42_analysis" {
		queries = append(queries, "mandatory part forbidden functions external functions evaluation criteria turn-in directory")
	}

	vecs, err := o.emb.EmbedBatch(ctx, queries)
	if err != nil {
		return nil, fmt.Errorf("embed query: %w", err)
	}

	seen := map[int64]bool{}
	var combined []retrieval.Match
	for _, v := range vecs {
		hits, err := o.retriever.SearchByVector(ctx, v, docID, 6)
		if err != nil {
			return nil, fmt.Errorf("retrieve chunks: %w", err)
		}
		for _, h := range hits {
			if !seen[h.ID] {
				seen[h.ID] = true
				combined = append(combined, h)
			}
		}
	}

	citations := buildCitations(combined)
	var ctxBuilder strings.Builder
	for _, m := range combined {
		fmt.Fprintf(&ctxBuilder, "[p. %d | %s]\n%s\n\n", m.PageNumber, m.Section, m.Content)
	}

	systemPrompt := "You are a technical assistant. Answer strictly from the provided PDF context and cite page numbers like [p. 3]."
	if intent == "subject_42_analysis" {
		systemPrompt = `You are a 42 School subject analyzer. Using ONLY the provided context, organize your response into:
1. Goal (项目目标)
2. Mandatory Features & Turn-in Rules (必做功能与提交要求)
3. Forbidden Functions & Constraints (禁止事项与规范限制)
4. Evaluation Criteria / Bonus (评分标准与加分项)
Cite [p. X] for every point and state clearly if something is not mentioned in the context.`
	}

	answer, err := o.chat(ctx, systemPrompt, fmt.Sprintf("Question:\n%s\n\nContext:\n%s", question, ctxBuilder.String()))
	if err != nil {
		return nil, err
	}

	return &AnswerResponse{
		Intent:    intent,
		Answer:    answer,
		Citations: citations,
	}, nil
}

func buildCitations(matches []retrieval.Match) []Citation {
	type key struct {
		page    int
		section string
	}
	visited := map[key]bool{}
	var out []Citation
	for _, m := range matches {
		k := key{page: m.PageNumber, section: m.Section}
		if visited[k] {
			continue
		}
		visited[k] = true
		label := fmt.Sprintf("[p. %d, %s]", m.PageNumber, m.Section)
		out = append(out, Citation{
			PageNumber: m.PageNumber,
			Section:    m.Section,
			Label:      label,
		})
	}
	return out
}

func (o *Orchestrator) chat(ctx context.Context, systemPrompt, userPrompt string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":       o.chatModel,
		"temperature": 0.2,
		"messages": []map[string]string{
			{"role": "system", "content": systemPrompt},
			{"role": "user", "content": userPrompt},
		},
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+o.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return "", fmt.Errorf("chat api status %d", resp.StatusCode)
	}

	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return "", err
	}
	if len(parsed.Choices) == 0 {
		return "", fmt.Errorf("empty chat response")
	}
	return parsed.Choices[0].Message.Content, nil
}

```
