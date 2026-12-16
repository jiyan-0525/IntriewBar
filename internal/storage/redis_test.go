package storage

import (
	"context"
	"testing"
	"time"
)

func TestRedisStore_SessionState(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	store, err := NewRedisStore(ctx, "localhost:6379")
	if err != nil {
		t.Fatalf("NewRedisStore failed: %v", err)
	}
	defer store.Close()

	sessionID := "test-redis-" + time.Now().Format("20060102150405.000")
	want := `{"turn":1,"topic":"go-concurrency"}`

	if err := store.SetSessionState(ctx, sessionID, want, time.Minute); err != nil {
		t.Fatalf("SetSessionState failed: %v", err)
	}

	got, err := store.GetSessionState(ctx, sessionID)
	if err != nil {
		t.Fatalf("GetSessionState failed: %v", err)
	}

	if got != want {
		t.Errorf("expected state %q, got %q", want, got)
	}
}
