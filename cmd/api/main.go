package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"interviewbar/internal/api"
	ibmCp "interviewbar/internal/mcp"
	"interviewbar/internal/sandbox"
	"interviewbar/internal/storage"
)

func main() {
	addr := envOrDefault("API_ADDR", ":8080")
	dsn := envOrDefault("DATABASE_URL", "postgres://interviewbar:interviewbar_password@localhost:5432/interviewbar?sslmode=disable")
	redisAddr := envOrDefault("REDIS_ADDR", "localhost:6379")
	uploadDir := envOrDefault("UPLOAD_DIR", "./uploads")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pgStore, err := storage.NewPostgresStore(initCtx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pgStore.Close()

	redisStore, err := storage.NewRedisStore(initCtx, redisAddr)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer func() {
		if err := redisStore.Close(); err != nil {
			log.Printf("close redis: %v", err)
		}
	}()

	localStore, err := storage.NewLocalStore(uploadDir)
	if err != nil {
		log.Fatalf("init local storage: %v", err)
	}

	srv := api.NewServer(api.Deps{
		Store:    pgStore,
		State:    redisStore,
		Files:    localStore,
		Runner:   sandbox.NewDockerRunner(),
		Problems: ibmCp.DefaultProblemBank(),
	})

	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Engine(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()
		if err := httpSrv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}()

	log.Printf("InterviewBar Gin API server listening on %s", addr)
	if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("api server error: %v", err)
	}
}

func envOrDefault(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
