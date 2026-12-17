package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore wraps a go-redis client for InterviewBar session state.
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore creates a Redis client and verifies connectivity with Ping.
func NewRedisStore(ctx context.Context, addr string) (*RedisStore, error) {
	client := redis.NewClient(&redis.Options{Addr: addr})
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return &RedisStore{client: client}, nil
}

// Ping verifies Redis connectivity.
func (s *RedisStore) Ping(ctx context.Context) error {
	return s.client.Ping(ctx).Err()
}

// Close closes the Redis client.
func (s *RedisStore) Close() error {
	return s.client.Close()
}

// SetSessionState stores the serialized session state with a TTL.
func (s *RedisStore) SetSessionState(ctx context.Context, sessionID, state string, ttl time.Duration) error {
	return s.client.Set(ctx, "session:"+sessionID, state, ttl).Err()
}

// GetSessionState retrieves the serialized session state by session ID.
func (s *RedisStore) GetSessionState(ctx context.Context, sessionID string) (string, error) {
	return s.client.Get(ctx, "session:"+sessionID).Result()
}
