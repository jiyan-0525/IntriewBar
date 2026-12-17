package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	ibmCp "interviewbar/internal/mcp"
	"interviewbar/internal/sandbox"
)

func main() {
	transport := flag.String("transport", "stdio", "MCP transport to use: stdio or http")
	addr := flag.String("addr", ":8090", "Listen address when using -transport http")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	runner := sandbox.NewDockerRunner()
	bank := ibmCp.DefaultProblemBank()

	switch *transport {
	case "stdio":
		server := ibmCp.NewServer(runner, bank)
		if err := server.Run(ctx, &sdkmcp.StdioTransport{}); err != nil && !errors.Is(err, context.Canceled) {
			log.Fatalf("mcp stdio server error: %v", err)
		}

	case "http":
		mux := http.NewServeMux()
		mux.Handle("/mcp", ibmCp.NewHTTPHandler(runner, bank))
		mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok\n"))
		})

		srv := &http.Server{
			Addr:              *addr,
			Handler:           mux,
			ReadHeaderTimeout: 10 * time.Second,
		}

		go func() {
			<-ctx.Done()
			shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = srv.Shutdown(shutdownCtx)
		}()

		log.Printf("InterviewBar MCP Streamable HTTP server listening on %s/mcp", *addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("mcp http server error: %v", err)
		}

	default:
		log.Fatalf("unsupported transport %q (expected stdio or http)", *transport)
	}
}
