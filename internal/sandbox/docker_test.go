package sandbox

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestSupportedLanguages(t *testing.T) {
	r := NewDockerRunner()
	langs := r.SupportedLanguages()
	if len(langs) != 2 {
		t.Fatalf("expected 2 languages, got %d", len(langs))
	}
	if langs[0].Language != LanguageGo || langs[1].Language != LanguagePython {
		t.Fatalf("unexpected languages: %+v", langs)
	}
}

func TestBuildDockerArgs_SecurityFlags(t *testing.T) {
	r := NewDockerRunner()
	spec := r.specs[LanguagePython]
	args := r.buildDockerArgs("ib-sbx-test", "/tmp/work", spec, true)

	required := []string{
		"--rm",
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--user",
		nobodyUser,
		"-i",
		"/tmp/work:/workspace:ro",
	}
	for _, flag := range required {
		if !slices.Contains(args, flag) {
			t.Errorf("expected docker args to contain %q, got %v", flag, args)
		}
	}
}

func TestEffectiveTimeout(t *testing.T) {
	r := NewDockerRunner()
	if got := r.effectiveTimeout(0); got != r.limits.DefaultTimeout {
		t.Fatalf("expected default timeout %v, got %v", r.limits.DefaultTimeout, got)
	}
	if got := r.effectiveTimeout(5 * time.Second); got != 5*time.Second {
		t.Fatalf("expected 5s, got %v", got)
	}
	if got := r.effectiveTimeout(999 * time.Second); got != r.limits.MaxTimeout {
		t.Fatalf("expected capped max timeout %v, got %v", r.limits.MaxTimeout, got)
	}
}

func TestLimitedBuffer(t *testing.T) {
	b := newLimitedBuffer(5)
	_, _ = b.Write([]byte("hello"))
	if b.String() != "hello" {
		t.Fatalf("unexpected string: %q", b.String())
	}
	_, _ = b.Write([]byte(" world"))
	if !strings.HasPrefix(b.String(), "hello") || !strings.Contains(b.String(), "truncated") {
		t.Fatalf("expected truncated output, got %q", b.String())
	}
}

func TestRun_Validation(t *testing.T) {
	r := NewDockerRunner()
	if _, err := r.Run(context.Background(), RunRequest{Language: "rust", Code: "fn main(){}"}); err == nil {
		t.Fatal("expected error for unsupported language")
	}
	if _, err := r.Run(context.Background(), RunRequest{Language: LanguageGo, Code: "   "}); err == nil {
		t.Fatal("expected error for empty code")
	}
}

func requireDocker(t *testing.T) {
	t.Helper()
	if testing.Short() {
		t.Skip("skipping Docker integration test in -short mode")
	}
	if err := exec.Command("docker", "info").Run(); err != nil {
		t.Skipf("docker daemon unavailable: %v", err)
	}
}

func TestDockerRunner_GoExecution(t *testing.T) {
	requireDocker(t)

	r := NewDockerRunner()
	code := `package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	in := bufio.NewScanner(os.Stdin)
	in.Scan()
	fmt.Printf("hello %s\n", in.Text())
}
`
	res, err := r.Run(context.Background(), RunRequest{
		Language: LanguageGo,
		Code:     code,
		Stdin:    "interviewbar\n",
		Timeout:  20 * time.Second,
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.TimedOut {
		t.Fatalf("unexpected timeout; stderr=%s", res.Stderr)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit code 0, got %d; stderr=%s", res.ExitCode, res.Stderr)
	}
	if strings.TrimSpace(res.Stdout) != "hello interviewbar" {
		t.Fatalf("unexpected stdout: %q", res.Stdout)
	}
}

func TestDockerRunner_PythonExecution(t *testing.T) {
	requireDocker(t)

	r := NewDockerRunner()
	res, err := r.Run(context.Background(), RunRequest{
		Language: LanguagePython,
		Code:     "name = input().strip()\nprint(f'hi {name}')\n",
		Stdin:    "heilbronn\n",
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.ExitCode != 0 || res.TimedOut {
		t.Fatalf("unexpected failure: exit=%d timedOut=%v stderr=%s", res.ExitCode, res.TimedOut, res.Stderr)
	}
	if strings.TrimSpace(res.Stdout) != "hi heilbronn" {
		t.Fatalf("unexpected stdout: %q", res.Stdout)
	}
}

func TestDockerRunner_TimeoutKillsContainer(t *testing.T) {
	requireDocker(t)

	r := NewDockerRunner()
	res, err := r.Run(context.Background(), RunRequest{
		Language: LanguagePython,
		Code:     "while True:\n    pass\n",
		Timeout:  2 * time.Second,
	})
	if err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}
	if !res.TimedOut {
		t.Fatalf("expected TimedOut=true, got %+v", res)
	}
}

func TestDockerRunner_HardeningBlocksWriteAndNetwork(t *testing.T) {
	requireDocker(t)

	r := NewDockerRunner()
	code := `import socket
try:
    with open('/workspace/pwn.txt', 'w') as f:
        f.write('nope')
    print('WRITE_ALLOWED')
except OSError:
    print('WRITE_BLOCKED')

try:
    s = socket.create_connection(('1.1.1.1', 80), timeout=1)
    s.close()
    print('NET_ALLOWED')
except OSError:
    print('NET_BLOCKED')
`
	res, err := r.Run(context.Background(), RunRequest{
		Language: LanguagePython,
		Code:     code,
	})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if res.ExitCode != 0 {
		t.Fatalf("expected exit 0, got %d; stderr=%s", res.ExitCode, res.Stderr)
	}
	if !strings.Contains(res.Stdout, "WRITE_BLOCKED") || !strings.Contains(res.Stdout, "NET_BLOCKED") {
		t.Fatalf("expected both write and network to be blocked, got stdout=%q", res.Stdout)
	}
}
