package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"interviewbar/internal/sandbox"
	"interviewbar/internal/storage"
)

type createSessionRequest struct {
	TargetRole string `json:"target_role" binding:"required"`
	ResumeID   string `json:"resume_id,omitempty"`
}

type sessionState struct {
	SessionID  string `json:"session_id"`
	TargetRole string `json:"target_role"`
	ResumeID   string `json:"resume_id,omitempty"`
	Status     string `json:"status"`
	Turn       int    `json:"turn"`
}

type submitCodeRequest struct {
	Language       string `json:"language" binding:"required"`
	Code           string `json:"code" binding:"required"`
	Stdin          string `json:"stdin,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty"`
}

func (s *Server) handleHealth(c *gin.Context) {
	ctx := c.Request.Context()
	checks := map[string]string{
		"api": "ok",
	}
	healthy := true

	if s.deps.Store != nil {
		if err := s.deps.Store.Ping(ctx); err != nil {
			checks["postgres"] = "error: " + err.Error()
			healthy = false
		} else {
			checks["postgres"] = "ok"
		}
	}
	if s.deps.State != nil {
		if err := s.deps.State.Ping(ctx); err != nil {
			checks["redis"] = "error: " + err.Error()
			healthy = false
		} else {
			checks["redis"] = "ok"
		}
	}

	status := http.StatusOK
	overall := "ok"
	if !healthy {
		status = http.StatusServiceUnavailable
		overall = "degraded"
	}
	c.JSON(status, gin.H{
		"status": overall,
		"checks": checks,
	})
}

func (s *Server) handleListLanguages(c *gin.Context) {
	if s.deps.Runner == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sandbox runner not configured"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"languages": s.deps.Runner.SupportedLanguages(),
	})
}

func (s *Server) handleListProblems(c *gin.Context) {
	difficulty := c.Query("difficulty")
	role := c.Query("role")
	c.JSON(http.StatusOK, gin.H{
		"problems": s.deps.Problems.List(difficulty, role),
	})
}

func (s *Server) handleGetProblem(c *gin.Context) {
	p, err := s.deps.Problems.Get(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (s *Server) handleUploadResume(c *gin.Context) {
	if s.deps.Files == nil || s.deps.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "resume storage not configured"})
		return
	}

	fh, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing form file 'file'"})
		return
	}
	if fh.Size <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "uploaded file is empty"})
		return
	}
	if fh.Size > maxResumeUploadBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "file exceeds 10MB limit"})
		return
	}
	if !strings.EqualFold(filepath.Ext(fh.Filename), ".pdf") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "only PDF files are supported"})
		return
	}

	src, err := fh.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to open uploaded file"})
		return
	}
	defer src.Close()

	docID := "doc-" + uuid.NewString()[:12]
	savedPath, err := s.deps.Files.SavePDF(docID, src)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save resume file"})
		return
	}

	if err := s.deps.Store.SaveDocument(c.Request.Context(), docID, filepath.Base(fh.Filename), "resume", savedPath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to record resume metadata"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":       docID,
		"filename": filepath.Base(fh.Filename),
		"doc_type": "resume",
		"status":   "ready",
	})
}

func (s *Server) handleCreateSession(c *gin.Context) {
	if s.deps.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session store not configured"})
		return
	}

	var req createSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: target_role is required"})
		return
	}
	req.TargetRole = strings.TrimSpace(req.TargetRole)
	req.ResumeID = strings.TrimSpace(req.ResumeID)
	if req.TargetRole == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "target_role must not be empty"})
		return
	}

	sessionID := "sess-" + uuid.NewString()[:12]
	ctx := c.Request.Context()
	if err := s.deps.Store.CreateSessionWithResume(ctx, sessionID, req.ResumeID, req.TargetRole); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create interview session"})
		return
	}

	initialState := sessionState{
		SessionID:  sessionID,
		TargetRole: req.TargetRole,
		ResumeID:   req.ResumeID,
		Status:     "active",
		Turn:       0,
	}
	if s.deps.State != nil {
		if raw, err := json.Marshal(initialState); err == nil {
			_ = s.deps.State.SetSessionState(ctx, sessionID, string(raw), defaultSessionStateTTL)
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"id":          sessionID,
		"target_role": req.TargetRole,
		"resume_id":   req.ResumeID,
		"status":      "active",
	})
}

func (s *Server) handleGetSession(c *gin.Context) {
	if s.deps.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session store not configured"})
		return
	}

	sessionID := c.Param("id")
	ctx := c.Request.Context()
	sess, err := s.deps.Store.GetSession(ctx, sessionID)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load session"})
		return
	}

	var cachedState any
	if s.deps.State != nil {
		if raw, err := s.deps.State.GetSessionState(ctx, sessionID); err == nil {
			var parsed map[string]any
			if json.Unmarshal([]byte(raw), &parsed) == nil {
				cachedState = parsed
			} else {
				cachedState = raw
			}
		}
	}

	submissions, err := s.deps.Store.ListCodeSubmissions(ctx, sessionID)
	if err != nil {
		submissions = nil
	}
	if submissions == nil {
		submissions = []storage.CodeSubmission{}
	}

	c.JSON(http.StatusOK, gin.H{
		"session":     sess,
		"state":       cachedState,
		"submissions": submissions,
	})
}

func (s *Server) handleSubmitCode(c *gin.Context) {
	if s.deps.Store == nil || s.deps.Runner == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "sandbox or session store not configured"})
		return
	}

	sessionID := c.Param("id")
	ctx := c.Request.Context()
	if _, err := s.deps.Store.GetSession(ctx, sessionID); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify session"})
		return
	}

	var req submitCodeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body: language and code are required"})
		return
	}

	var timeout time.Duration
	if req.TimeoutSeconds > 0 {
		timeout = time.Duration(req.TimeoutSeconds) * time.Second
	}

	res, err := s.deps.Runner.Run(ctx, sandbox.RunRequest{
		Language: sandbox.Language(strings.ToLower(strings.TrimSpace(req.Language))),
		Code:     req.Code,
		Stdin:    req.Stdin,
		Timeout:  timeout,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	passed := !res.TimedOut && res.ExitCode == 0
	subID, err := s.deps.Store.SaveCodeSubmission(ctx, storage.CodeSubmission{
		SessionID: sessionID,
		Language:  string(res.Language),
		Code:      req.Code,
		Stdout:    res.Stdout,
		Stderr:    res.Stderr,
		Passed:    passed,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save code submission"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"submission_id": subID,
		"session_id":    sessionID,
		"passed":        passed,
		"result":        res,
	})
}

func (s *Server) handleListSubmissions(c *gin.Context) {
	if s.deps.Store == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "session store not configured"})
		return
	}

	sessionID := c.Param("id")
	ctx := c.Request.Context()
	if _, err := s.deps.Store.GetSession(ctx, sessionID); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "session not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to verify session"})
		return
	}

	submissions, err := s.deps.Store.ListCodeSubmissions(ctx, sessionID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list code submissions"})
		return
	}
	if submissions == nil {
		submissions = []storage.CodeSubmission{}
	}

	c.JSON(http.StatusOK, gin.H{
		"session_id":  sessionID,
		"submissions": submissions,
	})
}
