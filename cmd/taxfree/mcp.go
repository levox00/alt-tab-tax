package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/levox00/alt-tab-tax/internal/isolation"
	"github.com/levox00/alt-tab-tax/internal/output"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type request struct {
	Program   string   `json:"program" jsonschema:"Executable path or name. Prefer absolute paths."`
	Args      []string `json:"args,omitempty" jsonschema:"Arguments as separate strings. No implicit shell."`
	Cwd       string   `json:"cwd,omitempty" jsonschema:"Absolute working directory. Defaults to the server working directory."`
	TimeoutMS int      `json:"timeout_ms,omitempty" jsonschema:"Time limit in milliseconds. Defaults to 600000. Maximum 86400000."`
	Mode      string   `json:"output_mode,omitempty" jsonschema:"auto (default) compacts known build logs. smart for human logs. raw for exact prefixes."`
	Budget    int      `json:"token_budget,omitempty" jsonschema:"Optional conservative text budget across both streams. One UTF-8 byte per token. Range 128..131072. Excludes JSON."`
	Retain    bool     `json:"retain_output,omitempty" jsonschema:"Allow read_output for up to 10 minutes in this server. Max 4 MiB of UTF-8 per stream. Avoid secrets."`
	Delta     string   `json:"delta_from,omitempty" jsonschema:"Previous output_id for identical command and cwd. Show changed spans and save this run."`
}

type response struct {
	Code           int    `json:"exit_code"`
	Stdout         string `json:"stdout"`
	Stderr         string `json:"stderr"`
	Truncated      bool   `json:"truncated"`
	OutCut         bool   `json:"stdout_reduced,omitempty"`
	ErrCut         bool   `json:"stderr_reduced,omitempty"`
	ID             string `json:"output_id,omitempty"`
	RetentionError string `json:"retention_error,omitempty"`
	Delta          bool   `json:"delta,omitempty"`
}

func serve() error {
	server := mcp.NewServer(&mcp.Implementation{Name: "taxfree", Version: version}, nil)
	var logs history
	launcher := observeLauncher()
	mcp.AddTool(server, &mcp.Tool{Name: "taxfree_status", Description: "Check the server version, launcher and cwd without launching a process."}, launcher.status)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "run_quiet",
		Description: isolation.Description + " Trusted non-interactive commands only. Current user with file and network access. Up to 64 KiB per stream. Check truncated. Use raw for data.",
	}, logs.runQuiet)
	mcp.AddTool(server, &mcp.Tool{Name: "read_output", Description: "Page through a retained stream in this server without rerunning the command."}, logs.read)
	return server.Run(context.Background(), &mcp.StdioTransport{})
}

func validate(r request) error {
	if r.Program == "" || (r.Cwd != "" && !filepath.IsAbs(r.Cwd)) {
		return errors.New("program is required and cwd must be absolute when specified")
	}
	if r.TimeoutMS < 0 || r.TimeoutMS > 86400000 {
		return errors.New("timeout_ms must be between 1 and 86400000")
	}
	switch r.Mode {
	case "", "auto", "smart", "raw":
	default:
		return errors.New("output_mode must be auto, smart or raw")
	}
	if r.Budget != 0 && (r.Budget < 128 || r.Budget > 2*output.MaxBytes) {
		return errors.New("token_budget must be 128..131072")
	}
	if r.Delta != "" && r.Mode == "raw" {
		return errors.New("delta_from cannot be combined with raw")
	}
	return nil
}

func (h *history) runQuiet(ctx context.Context, _ *mcp.CallToolRequest, r request) (*mcp.CallToolResult, response, error) {
	if err := validate(r); err != nil {
		return nil, response{}, err
	}
	if r.TimeoutMS == 0 {
		r.TimeoutMS = 600000
	}
	if r.Cwd != "" {
		if info, err := os.Stat(r.Cwd); err != nil {
			return nil, response{}, fmt.Errorf("working directory unavailable to MCP server: %w", err)
		} else if !info.IsDir() {
			return nil, response{}, errors.New("cwd is not a directory")
		}
	}
	var prior snapshot
	if r.Delta != "" {
		base, err := h.get(r.Delta)
		if err != nil {
			return nil, response{}, err
		}
		if base.command != commandKey(r) {
			return nil, response{}, errors.New("delta_from requires the same program, arguments and cwd")
		}
		prior = base
	}
	// One fresh launcher per call. CWD, stdio and job lifetime stay local
	// even when the MCP client sends simultaneous requests.
	exe, err := os.Executable()
	if err != nil {
		return nil, response{}, err
	}
	args := []string{"--timeout", strconv.Itoa(r.TimeoutMS) + "ms", "--", r.Program}
	cmd := exec.CommandContext(ctx, exe, append(args, r.Args...)...)
	cmd.Dir = r.Cwd
	configureLauncher(cmd)
	cmd.WaitDelay = 2 * time.Second
	profile := output.Detect(r.Program, r.Args)
	out := stream{view: output.New(profile, r.Mode)}
	diag := stream{view: output.New(profile, r.Mode)}
	retain := r.Retain || r.Delta != ""
	cmd.Stdout, cmd.Stderr = out.writer(retain), diag.writer(retain)
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, response{}, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return nil, response{}, fmt.Errorf("launcher: %w (check executable path and cwd in the MCP session; restart after moving taxfree)", err)
	}
	result := response{Code: cmd.ProcessState.ExitCode()}
	if retain {
		if out.log.overflow || diag.log.overflow {
			result.RetentionError = "stream exceeded 4 MiB; no snapshot or delta"
		} else if !utf8.Valid(out.log.Bytes()) || !utf8.Valid(diag.log.Bytes()) {
			result.RetentionError = "non-UTF-8 stream; no snapshot or delta"
		} else {
			data := snapshot{commandKey(r), out.log.String(), diag.log.String()}
			result.ID = h.put(data)
			if r.Delta != "" {
				out.compare(prior.out, data.out)
				diag.compare(prior.diagnostic, data.diagnostic)
				result.Delta = true
			}
		}
	}
	result.preview(r.Budget, out.view, diag.view)
	if result.Code != 0 {
		// The SDK skips normal output encoding for tool errors.
		data, err := json.Marshal(result)
		if err != nil {
			return nil, response{}, err
		}
		return &mcp.CallToolResult{
			IsError: true, StructuredContent: result,
			Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
		}, result, nil
	}
	return nil, result, nil
}

func (r *response) preview(budget int, out, diag *output.Capture) {
	show := func(c *output.Capture) (string, bool) {
		n := output.MaxBytes
		if c.Smart() && budget == 0 {
			n = output.SmartBytes
		}
		return c.Preview(n)
	}
	r.Stdout, r.OutCut = show(out)
	r.Stderr, r.ErrCut = show(diag)
	if budget > 0 && len(r.Stdout)+len(r.Stderr) > budget {
		// Share the budget and lend unused space to the busier stream.
		n := max(min(budget/2, len(r.Stdout)), budget-len(r.Stderr))
		r.Stdout, r.OutCut = out.Preview(n)
		r.Stderr, r.ErrCut = diag.Preview(budget - n)
	}
	r.Truncated = r.Delta || r.OutCut || r.ErrCut
}
