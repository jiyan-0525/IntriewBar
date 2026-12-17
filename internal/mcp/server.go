package mcp

import (
	"context"
	"net/http"
	"time"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"

	"interviewbar/internal/sandbox"
)

const (
	ServerName    = "interviewbar-mcp"
	ServerVersion = "0.1.0"
)

// RunCodeInput is the typed schema for the run_code MCP tool.
type RunCodeInput struct {
	Language       string `json:"language" jsonschema:"Programming language to execute (e.g. go, python)"`
	Code           string `json:"code" jsonschema:"Full source code to execute inside the isolated Docker sandbox"`
	Stdin          string `json:"stdin,omitempty" jsonschema:"Optional standard input passed to the program"`
	TimeoutSeconds int    `json:"timeout_seconds,omitempty" jsonschema:"Optional execution timeout in seconds (capped by sandbox max timeout)"`
}

// RunCodeOutput is the structured result returned by run_code.
type RunCodeOutput struct {
	Language   string `json:"language"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	ExitCode   int    `json:"exit_code"`
	DurationMs int64  `json:"duration_ms"`
	TimedOut   bool   `json:"timed_out"`
}

// ListLanguagesInput is empty for list_languages.
type ListLanguagesInput struct{}

// ListLanguagesOutput lists supported sandbox runtimes and limits.
type ListLanguagesOutput struct {
	Languages []sandbox.LanguageInfo `json:"languages"`
}

// ListProblemsInput filters available coding interview problems.
type ListProblemsInput struct {
	Difficulty string `json:"difficulty,omitempty" jsonschema:"Optional difficulty filter: easy, medium, or hard"`
	Role       string `json:"role,omitempty" jsonschema:"Optional target role filter (e.g. backend, go-backend)"`
}

// ListProblemsOutput contains matching coding interview problem summaries.
type ListProblemsOutput struct {
	Problems []ProblemSummary `json:"problems"`
}

// GetProblemInput fetches a coding problem and grading rubric by ID.
type GetProblemInput struct {
	ID string `json:"id" jsonschema:"Unique problem identifier (e.g. two-sum, token-bucket, lru-cache)"`
}

// NewServer constructs an InterviewBar MCP server exposing sandbox execution
// and coding-interview problem tools.
func NewServer(runner sandbox.Runner, bank ProblemBank) *sdkmcp.Server {
	if bank == nil {
		bank = DefaultProblemBank()
	}

	server := sdkmcp.NewServer(&sdkmcp.Implementation{
		Name:    ServerName,
		Version: ServerVersion,
	}, nil)

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "run_code",
		Description: "Execute Go or Python code inside an isolated, network-disabled Docker sandbox and return stdout, stderr, exit code, and timing.",
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, in RunCodeInput) (*sdkmcp.CallToolResult, RunCodeOutput, error) {
		var timeout time.Duration
		if in.TimeoutSeconds > 0 {
			timeout = time.Duration(in.TimeoutSeconds) * time.Second
		}
		res, err := runner.Run(ctx, sandbox.RunRequest{
			Language: sandbox.Language(in.Language),
			Code:     in.Code,
			Stdin:    in.Stdin,
			Timeout:  timeout,
		})
		if err != nil {
			return nil, RunCodeOutput{}, err
		}
		return nil, RunCodeOutput{
			Language:   string(res.Language),
			Stdout:     res.Stdout,
			Stderr:     res.Stderr,
			ExitCode:   res.ExitCode,
			DurationMs: res.DurationMs,
			TimedOut:   res.TimedOut,
		}, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "list_languages",
		Description: "List programming languages supported by the Docker sandbox along with container images and resource limits.",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, _ ListLanguagesInput) (*sdkmcp.CallToolResult, ListLanguagesOutput, error) {
		return nil, ListLanguagesOutput{
			Languages: runner.SupportedLanguages(),
		}, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "list_coding_problems",
		Description: "List available technical interview coding problems, optionally filtered by difficulty or role.",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in ListProblemsInput) (*sdkmcp.CallToolResult, ListProblemsOutput, error) {
		return nil, ListProblemsOutput{
			Problems: bank.List(in.Difficulty, in.Role),
		}, nil
	})

	sdkmcp.AddTool(server, &sdkmcp.Tool{
		Name:        "get_coding_problem",
		Description: "Get full problem details, examples, evaluation rubric, and starter code for a coding interview problem.",
	}, func(_ context.Context, _ *sdkmcp.CallToolRequest, in GetProblemInput) (*sdkmcp.CallToolResult, *Problem, error) {
		p, err := bank.Get(in.ID)
		if err != nil {
			return nil, nil, err
		}
		return nil, p, nil
	})

	return server
}

// NewHTTPHandler returns a Streamable HTTP MCP handler ready to be mounted on
// net/http or Gin.
func NewHTTPHandler(runner sandbox.Runner, bank ProblemBank) http.Handler {
	server := NewServer(runner, bank)
	return sdkmcp.NewStreamableHTTPHandler(func(_ *http.Request) *sdkmcp.Server {
		return server
	}, nil)
}
