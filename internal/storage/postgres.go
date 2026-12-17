package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNotFound is returned when a requested record does not exist.
var ErrNotFound = errors.New("not found")

// PostgresStore wraps a pgx connection pool for InterviewBar.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore creates a connection pool and verifies connectivity with Ping.
func NewPostgresStore(ctx context.Context, dsn string) (*PostgresStore, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return &PostgresStore{pool: pool}, nil
}

// Ping verifies database connectivity.
func (s *PostgresStore) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

// Close releases all pooled connections.
func (s *PostgresStore) Close() {
	s.pool.Close()
}

// InterviewSession represents a row in interview_sessions.
type InterviewSession struct {
	ID         string    `json:"id"`
	ResumeID   string    `json:"resume_id,omitempty"`
	TargetRole string    `json:"target_role"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

// CodeSubmission represents a row in code_submissions.
type CodeSubmission struct {
	ID        int64     `json:"id"`
	SessionID string    `json:"session_id"`
	Language  string    `json:"language"`
	Code      string    `json:"code"`
	Stdout    string    `json:"stdout"`
	Stderr    string    `json:"stderr"`
	Passed    bool      `json:"passed"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateSession inserts a new interview session.
func (s *PostgresStore) CreateSession(ctx context.Context, id, targetRole string) error {
	return s.CreateSessionWithResume(ctx, id, "", targetRole)
}

// CreateSessionWithResume inserts a new interview session with an optional resume document ID.
func (s *PostgresStore) CreateSessionWithResume(ctx context.Context, id, resumeID, targetRole string) error {
	var resumeArg any
	if resumeID != "" {
		resumeArg = resumeID
	}
	_, err := s.pool.Exec(ctx,
		"INSERT INTO interview_sessions (id, resume_id, target_role) VALUES ($1, $2, $3)",
		id, resumeArg, targetRole,
	)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

// GetSession fetches an interview session by ID.
func (s *PostgresStore) GetSession(ctx context.Context, id string) (*InterviewSession, error) {
	var sess InterviewSession
	var resumeID *string
	err := s.pool.QueryRow(ctx,
		"SELECT id, resume_id, target_role, status, created_at FROM interview_sessions WHERE id = $1",
		id,
	).Scan(&sess.ID, &resumeID, &sess.TargetRole, &sess.Status, &sess.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("get session %q: %w", id, ErrNotFound)
		}
		return nil, fmt.Errorf("get session: %w", err)
	}
	if resumeID != nil {
		sess.ResumeID = *resumeID
	}
	return &sess, nil
}

// SaveCodeSubmission persists a sandbox code execution result for a session.
func (s *PostgresStore) SaveCodeSubmission(ctx context.Context, sub CodeSubmission) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx,
		`INSERT INTO code_submissions (session_id, language, code, stdout, stderr, passed)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id`,
		sub.SessionID, sub.Language, sub.Code, sub.Stdout, sub.Stderr, sub.Passed,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("save code submission: %w", err)
	}
	return id, nil
}

// ListCodeSubmissions returns all code submissions for a session, newest first.
func (s *PostgresStore) ListCodeSubmissions(ctx context.Context, sessionID string) ([]CodeSubmission, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, session_id, language, code, stdout, stderr, passed, created_at
		 FROM code_submissions
		 WHERE session_id = $1
		 ORDER BY id DESC`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list code submissions: %w", err)
	}
	defer rows.Close()

	var out []CodeSubmission
	for rows.Next() {
		var sub CodeSubmission
		if err := rows.Scan(&sub.ID, &sub.SessionID, &sub.Language, &sub.Code, &sub.Stdout, &sub.Stderr, &sub.Passed, &sub.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan code submission: %w", err)
		}
		out = append(out, sub)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate code submissions: %w", err)
	}
	return out, nil
}
