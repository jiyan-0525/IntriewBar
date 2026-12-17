package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	ibmCp "interviewbar/internal/mcp"
	"interviewbar/internal/sandbox"
	"interviewbar/internal/storage"
)

func init() {
	gin.SetMode(gin.TestMode)
}

type fakeSessionStore struct {
	pingErr     error
	sessions    map[string]*storage.InterviewSession
	documents   map[string]string
	submissions map[string][]storage.CodeSubmission
	nextSubID   int64
}

func newFakeSessionStore() *fakeSessionStore {
	return &fakeSessionStore{
		sessions:    map[string]*storage.InterviewSession{},
		documents:   map[string]string{},
		submissions: map[string][]storage.CodeSubmission{},
		nextSubID:   1,
	}
}

func (f *fakeSessionStore) Ping(_ context.Context) error { return f.pingErr }

func (f *fakeSessionStore) CreateSessionWithResume(_ context.Context, id, resumeID, targetRole string) error {
	f.sessions[id] = &storage.InterviewSession{
		ID:         id,
		ResumeID:   resumeID,
		TargetRole: targetRole,
		Status:     "active",
		CreatedAt:  time.Now().UTC(),
	}
	return nil
}

func (f *fakeSessionStore) GetSession(_ context.Context, id string) (*storage.InterviewSession, error) {
	sess, ok := f.sessions[id]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return sess, nil
}

func (f *fakeSessionStore) SaveDocument(_ context.Context, id, filename, _, storagePath string) error {
	f.documents[id] = filename + ":" + storagePath
	return nil
}

func (f *fakeSessionStore) SaveCodeSubmission(_ context.Context, sub storage.CodeSubmission) (int64, error) {
	id := f.nextSubID
	f.nextSubID++
	sub.ID = id
	sub.CreatedAt = time.Now().UTC()
	f.submissions[sub.SessionID] = append([]storage.CodeSubmission{sub}, f.submissions[sub.SessionID]...)
	return id, nil
}

func (f *fakeSessionStore) ListCodeSubmissions(_ context.Context, sessionID string) ([]storage.CodeSubmission, error) {
	return f.submissions[sessionID], nil
}

type fakeStateStore struct {
	pingErr error
	data    map[string]string
}

func newFakeStateStore() *fakeStateStore {
	return &fakeStateStore{data: map[string]string{}}
}

func (f *fakeStateStore) Ping(_ context.Context) error { return f.pingErr }

func (f *fakeStateStore) SetSessionState(_ context.Context, sessionID, state string, _ time.Duration) error {
	f.data[sessionID] = state
	return nil
}

func (f *fakeStateStore) GetSessionState(_ context.Context, sessionID string) (string, error) {
	v, ok := f.data[sessionID]
	if !ok {
		return "", errors.New("cache miss")
	}
	return v, nil
}

type fakeFileStore struct {
	saved map[string][]byte
}

func newFakeFileStore() *fakeFileStore {
	return &fakeFileStore{saved: map[string][]byte{}}
}

func (f *fakeFileStore) SavePDF(docID string, r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	f.saved[docID] = data
	return "/tmp/" + docID + ".pdf", nil
}

func (f *fakeFileStore) OpenPDF(_ string) (io.ReadCloser, error) {
	return nil, errors.New("not implemented")
}

type fakeRunner struct {
	res *sandbox.RunResult
	err error
}

func (f *fakeRunner) Run(_ context.Context, req sandbox.RunRequest) (*sandbox.RunResult, error) {
	if f.err != nil {
		return nil, f.err
	}
	if f.res != nil {
		return f.res, nil
	}
	return &sandbox.RunResult{
		Language:   req.Language,
		Stdout:     "hello world\n",
		ExitCode:   0,
		DurationMs: 15,
	}, nil
}

func (f *fakeRunner) SupportedLanguages() []sandbox.LanguageInfo {
	return []sandbox.LanguageInfo{
		{Language: sandbox.LanguageGo, Image: "golang:1.22-alpine", DefaultTimeout: "25s", MemoryMB: 256},
		{Language: sandbox.LanguagePython, Image: "python:3.12-alpine", DefaultTimeout: "25s", MemoryMB: 256},
	}
}

func newTestServer() (*Server, *fakeSessionStore, *fakeStateStore, *fakeFileStore) {
	store := newFakeSessionStore()
	state := newFakeStateStore()
	files := newFakeFileStore()
	srv := NewServer(Deps{
		Store:    store,
		State:    state,
		Files:    files,
		Runner:   &fakeRunner{},
		Problems: ibmCp.DefaultProblemBank(),
	})
	return srv, store, state, files
}

func TestHealthz(t *testing.T) {
	srv, store, _, _ := newTestServer()

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	srv.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
	}

	store.pingErr = errors.New("db down")
	w2 := httptest.NewRecorder()
	srv.ServeHTTP(w2, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if w2.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when db down, got %d", w2.Code)
	}
}

func TestLanguagesAndProblems(t *testing.T) {
	srv, _, _, _ := newTestServer()

	w := httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/languages", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "golang:1.22-alpine") {
		t.Fatalf("unexpected /languages response: %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/problems?difficulty=medium", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "token-bucket") {
		t.Fatalf("unexpected /problems response: %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/problems/two-sum", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Two Sum") {
		t.Fatalf("unexpected /problems/two-sum response: %d %s", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	srv.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/problems/unknown", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown problem, got %d", w.Code)
	}
}

func TestUploadResume(t *testing.T) {
	srv, store, _, files := newTestServer()

	// Valid PDF upload
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "resume.pdf")
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	_, _ = part.Write([]byte("%PDF-1.4 fake resume content"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/resumes", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
	if len(files.saved) != 1 || len(store.documents) != 1 {
		t.Fatalf("expected 1 saved file and document, got files=%d docs=%d", len(files.saved), len(store.documents))
	}

	// Non-PDF rejected
	var badBody bytes.Buffer
	badMW := multipart.NewWriter(&badBody)
	badPart, _ := badMW.CreateFormFile("file", "notes.txt")
	_, _ = badPart.Write([]byte("plain text"))
	_ = badMW.Close()

	badReq := httptest.NewRequest(http.MethodPost, "/api/v1/resumes", &badBody)
	badReq.Header.Set("Content-Type", badMW.FormDataContentType())
	badW := httptest.NewRecorder()
	srv.ServeHTTP(badW, badReq)
	if badW.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-PDF, got %d", badW.Code)
	}
}

func TestSessionAndCodeSubmissionLifecycle(t *testing.T) {
	srv, _, state, _ := newTestServer()

	// 1. Create session
	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/sessions", strings.NewReader(`{"target_role":"Go Backend Engineer"}`))
	createReq.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, createReq)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.ID == "" {
		t.Fatalf("invalid create response: %s", w.Body.String())
	}
	if _, ok := state.data[created.ID]; !ok {
		t.Fatalf("expected Redis state initialized for session %q", created.ID)
	}

	// 2. Submit code to session
	codeBody := `{"language":"python","code":"print('hello world')"}`
	codeReq := httptest.NewRequest(http.MethodPost, "/api/v1/sessions/"+created.ID+"/code", strings.NewReader(codeBody))
	codeReq.Header.Set("Content-Type", "application/json")
	cw := httptest.NewRecorder()
	srv.ServeHTTP(cw, codeReq)
	if cw.Code != http.StatusOK || !strings.Contains(cw.Body.String(), `"passed":true`) {
		t.Fatalf("unexpected code submission response: %d %s", cw.Code, cw.Body.String())
	}

	// 3. Fetch session with submissions
	gw := httptest.NewRecorder()
	srv.ServeHTTP(gw, httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+created.ID, nil))
	if gw.Code != http.StatusOK || !strings.Contains(gw.Body.String(), "hello world") {
		t.Fatalf("unexpected get session response: %d %s", gw.Code, gw.Body.String())
	}

	// 4. List submissions
	sw := httptest.NewRecorder()
	srv.ServeHTTP(sw, httptest.NewRequest(http.MethodGet, "/api/v1/sessions/"+created.ID+"/submissions", nil))
	if sw.Code != http.StatusOK || !strings.Contains(sw.Body.String(), "hello world") {
		t.Fatalf("unexpected list submissions response: %d %s", sw.Code, sw.Body.String())
	}

	// 5. Missing session returns 404
	mw := httptest.NewRecorder()
	srv.ServeHTTP(mw, httptest.NewRequest(http.MethodGet, "/api/v1/sessions/does-not-exist", nil))
	if mw.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for missing session, got %d", mw.Code)
	}
}

func TestMountedMCPEndpoint(t *testing.T) {
	srv, _, _, _ := newTestServer()
	ts := httptest.NewServer(srv.Engine())
	defer ts.Close()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "api-mcp-test", Version: "0.0.1"}, nil)
	session, err := client.Connect(context.Background(), &sdkmcp.StreamableClientTransport{
		Endpoint: ts.URL + "/mcp",
	}, nil)
	if err != nil {
		t.Fatalf("connect /mcp failed: %v", err)
	}
	defer session.Close()

	res, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name:      "list_languages",
		Arguments: map[string]any{},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_languages via mounted /mcp failed: err=%v res=%+v", err, res)
	}
}
