package api

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	ibmCp "interviewbar/internal/mcp"
	"interviewbar/internal/sandbox"
	"interviewbar/internal/storage"
)

const (
	defaultSessionStateTTL = 24 * time.Hour
	maxResumeUploadBytes   = 10 << 20 // 10 MiB
)

// SessionStore defines the relational persistence operations required by the API.
type SessionStore interface {
	Ping(ctx context.Context) error
	CreateSessionWithResume(ctx context.Context, id, resumeID, targetRole string) error
	GetSession(ctx context.Context, id string) (*storage.InterviewSession, error)
	SaveDocument(ctx context.Context, id, filename, docType, storagePath string) error
	SaveCodeSubmission(ctx context.Context, sub storage.CodeSubmission) (int64, error)
	ListCodeSubmissions(ctx context.Context, sessionID string) ([]storage.CodeSubmission, error)
}

// StateStore defines the fast session-state cache operations required by the API.
type StateStore interface {
	Ping(ctx context.Context) error
	SetSessionState(ctx context.Context, sessionID, state string, ttl time.Duration) error
	GetSessionState(ctx context.Context, sessionID string) (string, error)
}

// Deps groups the dependencies injected into the Gin API Server.
type Deps struct {
	Store    SessionStore
	State    StateStore
	Files    storage.Store
	Runner   sandbox.Runner
	Problems ibmCp.ProblemBank
}

// Server exposes InterviewBar's HTTP API gateway powered by Gin.
type Server struct {
	deps   Deps
	engine *gin.Engine
}

// NewServer constructs the Gin engine and registers all InterviewBar routes.
func NewServer(deps Deps) *Server {
	if deps.Problems == nil {
		deps.Problems = ibmCp.DefaultProblemBank()
	}

	engine := gin.New()
	engine.Use(gin.Logger(), gin.Recovery())
	engine.MaxMultipartMemory = maxResumeUploadBytes

	s := &Server{
		deps:   deps,
		engine: engine,
	}
	s.registerRoutes()
	return s
}

// Engine returns the underlying Gin engine (implements http.Handler).
func (s *Server) Engine() *gin.Engine {
	return s.engine
}

// ServeHTTP delegates HTTP handling to the Gin engine.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.engine.ServeHTTP(w, r)
}

func (s *Server) registerRoutes() {
	s.engine.GET("/healthz", s.handleHealth)

	if s.deps.Runner != nil {
		mcpHandler := gin.WrapH(ibmCp.NewHTTPHandler(s.deps.Runner, s.deps.Problems))
		s.engine.Any("/mcp", mcpHandler)
	}

	v1 := s.engine.Group("/api/v1")
	{
		v1.GET("/languages", s.handleListLanguages)
		v1.GET("/problems", s.handleListProblems)
		v1.GET("/problems/:id", s.handleGetProblem)

		v1.POST("/resumes", s.handleUploadResume)

		v1.POST("/sessions", s.handleCreateSession)
		v1.GET("/sessions/:id", s.handleGetSession)
		v1.POST("/sessions/:id/code", s.handleSubmitCode)
		v1.GET("/sessions/:id/submissions", s.handleListSubmissions)
	}
}
