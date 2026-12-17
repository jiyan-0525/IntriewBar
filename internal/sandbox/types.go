package sandbox

import (
	"context"
	"time"
)

// Language identifies a supported programming language runtime in the sandbox.
type Language string

const (
	LanguageGo     Language = "go"
	LanguagePython Language = "python"
)

// Limits defines resource and safety boundaries for each sandbox execution.
type Limits struct {
	MemoryMB       int
	CPUs           string
	PIDsLimit      int
	DefaultTimeout time.Duration
	MaxTimeout     time.Duration
	MaxOutputBytes int
}

// DefaultLimits returns conservative production-style sandbox limits.
func DefaultLimits() Limits {
	return Limits{
		MemoryMB:       256,
		CPUs:           "0.5",
		PIDsLimit:      64,
		DefaultTimeout: 25 * time.Second,
		MaxTimeout:     30 * time.Second,
		MaxOutputBytes: 64 * 1024, // 64 KiB per stream
	}
}

// LanguageSpec defines how a language is executed inside a Docker container.
type LanguageSpec struct {
	Language  Language
	Image     string
	Filename  string
	Command   []string
	Env       []string
	TmpfsOpts string
}

// LanguageInfo is a public summary of a supported sandbox runtime.
type LanguageInfo struct {
	Language       Language `json:"language"`
	Image          string   `json:"image"`
	DefaultTimeout string   `json:"default_timeout"`
	MemoryMB       int      `json:"memory_mb"`
}

// RunRequest describes a single code execution request.
type RunRequest struct {
	Language Language      `json:"language"`
	Code     string        `json:"code"`
	Stdin    string        `json:"stdin,omitempty"`
	Timeout  time.Duration `json:"timeout,omitempty"`
}

// RunResult holds the captured output and execution metadata from the sandbox.
type RunResult struct {
	Language   Language `json:"language"`
	Stdout     string   `json:"stdout"`
	Stderr     string   `json:"stderr"`
	ExitCode   int      `json:"exit_code"`
	DurationMs int64    `json:"duration_ms"`
	TimedOut   bool     `json:"timed_out"`
}

// Runner executes untrusted code inside an isolated environment.
type Runner interface {
	Run(ctx context.Context, req RunRequest) (*RunResult, error)
	SupportedLanguages() []LanguageInfo
}
