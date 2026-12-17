package mcp

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"interviewbar/internal/sandbox"
)

type fakeRunner struct {
	lastReq sandbox.RunRequest
	res     *sandbox.RunResult
	err     error
}

func (f *fakeRunner) Run(_ context.Context, req sandbox.RunRequest) (*sandbox.RunResult, error) {
	f.lastReq = req
	if f.err != nil {
		return nil, f.err
	}
	return f.res, nil
}

func (f *fakeRunner) SupportedLanguages() []sandbox.LanguageInfo {
	return []sandbox.LanguageInfo{
		{Language: sandbox.LanguageGo, Image: "golang:1.22-alpine", DefaultTimeout: "25s", MemoryMB: 256},
		{Language: sandbox.LanguagePython, Image: "python:3.12-alpine", DefaultTimeout: "25s", MemoryMB: 256},
	}
}

func connectInMemory(t *testing.T, runner sandbox.Runner) *sdkmcp.ClientSession {
	t.Helper()
	ctx := context.Background()

	server := NewServer(runner, DefaultProblemBank())
	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()

	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client", Version: "0.0.1"}, nil)
	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })

	return clientSession
}

func TestMCPServer_ListToolsAndMetadata(t *testing.T) {
	session := connectInMemory(t, &fakeRunner{})

	toolsRes, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(toolsRes.Tools) != 4 {
		t.Fatalf("expected 4 tools, got %d", len(toolsRes.Tools))
	}

	names := map[string]bool{}
	for _, tool := range toolsRes.Tools {
		names[tool.Name] = true
	}
	for _, want := range []string{"run_code", "list_languages", "list_coding_problems", "get_coding_problem"} {
		if !names[want] {
			t.Errorf("missing expected tool %q", want)
		}
	}
}

func TestMCPServer_CallToolsInMemory(t *testing.T) {
	ctx := context.Background()
	fake := &fakeRunner{
		res: &sandbox.RunResult{
			Language:   sandbox.LanguagePython,
			Stdout:     "42\n",
			ExitCode:   0,
			DurationMs: 12,
		},
	}
	session := connectInMemory(t, fake)

	// 1. list_languages
	langRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "list_languages",
		Arguments: map[string]any{},
	})
	if err != nil || langRes.IsError {
		t.Fatalf("list_languages failed: err=%v res=%+v", err, langRes)
	}

	// 2. list_coding_problems with filter
	listRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "list_coding_problems",
		Arguments: map[string]any{"difficulty": "medium"},
	})
	if err != nil || listRes.IsError {
		t.Fatalf("list_coding_problems failed: err=%v res=%+v", err, listRes)
	}
	raw, _ := json.Marshal(listRes.StructuredContent)
	if !strings.Contains(string(raw), "token-bucket") {
		t.Fatalf("expected token-bucket in medium problems, got %s", string(raw))
	}

	// 3. get_coding_problem (valid & missing)
	probRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "get_coding_problem",
		Arguments: map[string]any{"id": "two-sum"},
	})
	if err != nil || probRes.IsError {
		t.Fatalf("get_coding_problem failed: err=%v res=%+v", err, probRes)
	}
	missingRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "get_coding_problem",
		Arguments: map[string]any{"id": "does-not-exist"},
	})
	if err != nil {
		t.Fatalf("unexpected protocol error for missing problem: %v", err)
	}
	if !missingRes.IsError {
		t.Fatalf("expected IsError=true for missing problem, got %+v", missingRes)
	}

	// 4. run_code
	runRes, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name: "run_code",
		Arguments: map[string]any{
			"language":        "python",
			"code":            "print(42)",
			"timeout_seconds": 5,
		},
	})
	if err != nil || runRes.IsError {
		t.Fatalf("run_code failed: err=%v res=%+v", err, runRes)
	}
	if fake.lastReq.Language != sandbox.LanguagePython || fake.lastReq.Code != "print(42)" {
		t.Fatalf("unexpected runner request: %+v", fake.lastReq)
	}
	rawRun, _ := json.Marshal(runRes.StructuredContent)
	if !strings.Contains(string(rawRun), `"stdout":"42\n"`) {
		t.Fatalf("unexpected run_code structured output: %s", string(rawRun))
	}
}

func TestMCPServer_StreamableHTTPTransport(t *testing.T) {
	ctx := context.Background()
	ts := httptest.NewServer(NewHTTPHandler(&fakeRunner{
		res: &sandbox.RunResult{Language: sandbox.LanguageGo, Stdout: "ok\n"},
	}, DefaultProblemBank()))
	defer ts.Close()

	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "http-test-client", Version: "0.0.1"}, nil)
	session, err := client.Connect(ctx, &sdkmcp.StreamableClientTransport{
		Endpoint: ts.URL,
	}, nil)
	if err != nil {
		t.Fatalf("Streamable HTTP connect failed: %v", err)
	}
	defer session.Close()

	res, err := session.CallTool(ctx, &sdkmcp.CallToolParams{
		Name:      "list_languages",
		Arguments: map[string]any{},
	})
	if err != nil || res.IsError {
		t.Fatalf("list_languages over HTTP failed: err=%v res=%+v", err, res)
	}
}

func TestMCPServer_EndToEndDockerSandbox(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping Docker integration test in -short mode")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skipf("docker daemon unavailable: %v", err)
	}

	session := connectInMemory(t, sandbox.NewDockerRunner())
	res, err := session.CallTool(context.Background(), &sdkmcp.CallToolParams{
		Name: "run_code",
		Arguments: map[string]any{
			"language": "python",
			"code":     "print(sum([1, 2, 3, 4]))",
		},
	})
	if err != nil || res.IsError {
		t.Fatalf("MCP run_code via Docker failed: err=%v res=%+v", err, res)
	}
	raw, _ := json.Marshal(res.StructuredContent)
	if !strings.Contains(string(raw), `"stdout":"10\n"`) {
		t.Fatalf("expected stdout 10, got %s", string(raw))
	}
}
