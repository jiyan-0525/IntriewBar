package sandbox

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	containerWorkspace = "/workspace"
	nobodyUser         = "65534:65534"
)

// DockerRunner executes code in ephemeral, security-hardened Docker containers.
type DockerRunner struct {
	dockerBin string
	limits    Limits
	specs     map[Language]LanguageSpec
}

// Option configures a DockerRunner.
type Option func(*DockerRunner)

// WithLimits overrides the default resource limits.
func WithLimits(l Limits) Option {
	return func(r *DockerRunner) {
		r.limits = l
	}
}

// WithDockerBinary overrides the docker CLI binary path (useful for testing).
func WithDockerBinary(bin string) Option {
	return func(r *DockerRunner) {
		r.dockerBin = bin
	}
}

// WithLanguageSpec registers or overrides a language runtime spec.
func WithLanguageSpec(spec LanguageSpec) Option {
	return func(r *DockerRunner) {
		r.specs[spec.Language] = spec
	}
}

// DefaultLanguageSpecs returns the built-in Go and Python sandbox runtimes.
func DefaultLanguageSpecs() map[Language]LanguageSpec {
	return map[Language]LanguageSpec{
		LanguageGo: {
			Language: LanguageGo,
			Image:    "golang:1.22-alpine",
			Filename: "main.go",
			Command:  []string{"go", "run", "-p", "2", "/workspace/main.go"},
			Env: []string{
				"HOME=/tmp",
				"TMPDIR=/tmp",
				"GOCACHE=/tmp/gocache",
				"GOPATH=/tmp/gopath",
				"CGO_ENABLED=0",
				"GOMAXPROCS=2",
			},
			// Go compiles a temporary binary in /tmp and executes it; Docker
			// mounts tmpfs with noexec by default, so we explicitly pass exec
			// while keeping nosuid and nodev.
			TmpfsOpts: "/tmp:rw,exec,nosuid,nodev,size=128m",
		},
		LanguagePython: {
			Language: LanguagePython,
			Image:    "python:3.12-alpine",
			Filename: "main.py",
			Command:  []string{"python3", "-I", "/workspace/main.py"},
			Env: []string{
				"HOME=/tmp",
				"PYTHONDONTWRITEBYTECODE=1",
				"PYTHONUNBUFFERED=1",
			},
			// Python does not execute binaries from /tmp, so noexec is safe.
			TmpfsOpts: "/tmp:rw,noexec,nosuid,nodev,size=64m",
		},
	}
}

// NewDockerRunner creates a DockerRunner with hardened defaults.
func NewDockerRunner(opts ...Option) *DockerRunner {
	r := &DockerRunner{
		dockerBin: "docker",
		limits:    DefaultLimits(),
		specs:     DefaultLanguageSpecs(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// SupportedLanguages returns metadata for all configured sandbox languages.
func (r *DockerRunner) SupportedLanguages() []LanguageInfo {
	infos := make([]LanguageInfo, 0, len(r.specs))
	for _, spec := range r.specs {
		infos = append(infos, LanguageInfo{
			Language:       spec.Language,
			Image:          spec.Image,
			DefaultTimeout: r.limits.DefaultTimeout.String(),
			MemoryMB:       r.limits.MemoryMB,
		})
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].Language < infos[j].Language
	})
	return infos
}

// Run executes the requested code in a fresh, isolated Docker container.
func (r *DockerRunner) Run(ctx context.Context, req RunRequest) (*RunResult, error) {
	spec, ok := r.specs[req.Language]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %q", req.Language)
	}
	if strings.TrimSpace(req.Code) == "" {
		return nil, errors.New("code must not be empty")
	}

	timeout := r.effectiveTimeout(req.Timeout)

	workDir, err := os.MkdirTemp("", "interviewbar-sandbox-*")
	if err != nil {
		return nil, fmt.Errorf("create temp workspace: %w", err)
	}
	defer os.RemoveAll(workDir)

	// Make workspace readable by the unprivileged container user (65534:65534).
	if err := os.Chmod(workDir, 0o755); err != nil {
		return nil, fmt.Errorf("chmod workspace: %w", err)
	}
	srcPath := filepath.Join(workDir, spec.Filename)
	if err := os.WriteFile(srcPath, []byte(req.Code), 0o644); err != nil {
		return nil, fmt.Errorf("write source file: %w", err)
	}

	containerName := "ib-sbx-" + uuid.NewString()[:12]
	args := r.buildDockerArgs(containerName, workDir, spec, req.Stdin != "")

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, r.dockerBin, args...)
	if req.Stdin != "" {
		cmd.Stdin = strings.NewReader(req.Stdin)
	}

	stdout := newLimitedBuffer(r.limits.MaxOutputBytes)
	stderr := newLimitedBuffer(r.limits.MaxOutputBytes)
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	start := time.Now()
	err = cmd.Run()
	durationMs := time.Since(start).Milliseconds()

	res := &RunResult{
		Language:   req.Language,
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		DurationMs: durationMs,
	}

	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		res.TimedOut = true
		res.ExitCode = -1
		r.forceRemoveContainer(containerName)
		return res, nil
	}
	if ctx.Err() != nil {
		r.forceRemoveContainer(containerName)
		return nil, ctx.Err()
	}

	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
			return res, nil
		}
		return nil, fmt.Errorf("run docker container: %w", err)
	}

	return res, nil
}

func (r *DockerRunner) effectiveTimeout(requested time.Duration) time.Duration {
	if requested <= 0 {
		return r.limits.DefaultTimeout
	}
	if requested > r.limits.MaxTimeout {
		return r.limits.MaxTimeout
	}
	return requested
}

func (r *DockerRunner) buildDockerArgs(containerName, workDir string, spec LanguageSpec, withStdin bool) []string {
	memFlag := strconv.Itoa(r.limits.MemoryMB) + "m"
	args := []string{
		"run",
		"--rm",
		"--name", containerName,
		"--network=none",
		"--read-only",
		"--cap-drop=ALL",
		"--security-opt=no-new-privileges",
		"--user", nobodyUser,
		"--memory", memFlag,
		"--memory-swap", memFlag,
		"--cpus", r.limits.CPUs,
		"--pids-limit", strconv.Itoa(r.limits.PIDsLimit),
		"--tmpfs", spec.TmpfsOpts,
		"-v", workDir + ":" + containerWorkspace + ":ro",
		"-w", containerWorkspace,
	}
	if withStdin {
		args = append(args, "-i")
	}
	for _, env := range spec.Env {
		args = append(args, "-e", env)
	}
	args = append(args, spec.Image)
	args = append(args, spec.Command...)
	return args
}

func (r *DockerRunner) forceRemoveContainer(containerName string) {
	cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = exec.CommandContext(cleanupCtx, r.dockerBin, "rm", "-f", containerName).Run()
}

// limitedBuffer caps captured output to protect the host from output floods.
type limitedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func newLimitedBuffer(limit int) *limitedBuffer {
	if limit <= 0 {
		limit = 64 * 1024
	}
	return &limitedBuffer{limit: limit}
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.truncated {
		return len(p), nil
	}
	remaining := b.limit - b.buf.Len()
	if len(p) <= remaining {
		_, _ = b.buf.Write(p)
		return len(p), nil
	}
	if remaining > 0 {
		_, _ = b.buf.Write(p[:remaining])
	}
	b.truncated = true
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	if b.truncated {
		return b.buf.String() + "\n...[output truncated]"
	}
	return b.buf.String()
}
