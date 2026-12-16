package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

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

// Close releases all pooled connections.
func (s *PostgresStore) Close() {
	s.pool.Close()
}

// InterviewSession represents a row in interview_sessions.
type InterviewSession struct {
	ID         string
	TargetRole string
	Status     string
	CreatedAt  time.Time
}

// CreateSession inserts a new interview session.
func (s *PostgresStore) CreateSession(ctx context.Context, id, targetRole string) error {
	_, err := s.pool.Exec(ctx, "INSERT INTO interview_sessions (id, target_role) VALUES ($1, $2)", id, targetRole)
	if err != nil {
		return fmt.Errorf("create session: %w", err)
	}
	return nil
}

// GetSession fetches an interview session by ID.
func (s *PostgresStore) GetSession(ctx context.Context, id string) (*InterviewSession, error) {
	var sess InterviewSession
	err := s.pool.QueryRow(ctx, "SELECT id, target_role, status, created_at FROM interview_sessions WHERE id = $1", id).Scan(&sess.ID, &sess.TargetRole, &sess.Status, &sess.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("get session: %w", err)
	}
	return &sess, nil
}
