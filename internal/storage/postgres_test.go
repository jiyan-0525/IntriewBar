package storage

import (
	"context"
	"testing"
	"time"
)

func TestPostgresStore_SessionLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	dsn := "postgres://interviewbar:interviewbar_password@localhost:5432/interviewbar?sslmode=disable"
	store, err := NewPostgresStore(ctx, dsn)
	if err != nil {
		t.Fatalf("NewPostgresStore failed: %v", err)
	}
	defer store.Close()

	sessionID := "test-sess-" + time.Now().Format("20060102150405.000")
	if err := store.CreateSession(ctx, sessionID, "Go Backend Engineer"); err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	sess, err := store.GetSession(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}

	if sess.ID != sessionID {
		t.Errorf("expected ID %q, got %q", sessionID, sess.ID)
	}
	if sess.TargetRole != "Go Backend Engineer" {
		t.Errorf("expected TargetRole %q, got %q", "Go Backend Engineer", sess.TargetRole)
	}
	if sess.Status != "active" {
		t.Errorf("expected Status %q, got %q", "active", sess.Status)
	}
}
