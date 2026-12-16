package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/sys/windows"
)

type request struct {
	Program   string   `json:"program" jsonschema:"Windows executable path or name. Prefer absolute paths."`
	Args      []string `json:"args,omitempty" jsonschema:"Arguments as separate strings. No implicit shell."`
	Cwd       string   `json:"cwd,omitempty" jsonschema:"Absolute working directory. Defaults to the server working directory."`
	TimeoutMS int      `json:"timeout_ms,omitempty" jsonschema:"Time limit in milliseconds. Defaults to 600000. Maximum 86400000."`
}

type response struct {
	Code      int    `json:"exit_code"`
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	Truncated bool   `json:"truncated"`
}

// Continue draining noisy pipes after the limit so the child never blocks.
type capture struct {
	buf bytes.Buffer
	cut bool
}

func (c *capture) Write(p []byte) (int, error) {
	const limit = 64 << 10
	n := min(len(p), limit-c.buf.Len())
	c.buf.Write(p[:n])
	c.cut = c.cut || n < len(p)
	return len(p), nil
}

func serve() error {
	server := mcp.NewServer(&mcp.Implementation{Name: "taxfree", Version: version}, nil)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "run_quiet",
		Description: "Execute a trusted non-interactive Windows program on a private desktop as the current user. May modify files and access the network. Returns exit code and up to 64 KiB of UTF-8 per stream.",
	}, runQuiet)
	return server.Run(context.Background(), &mcp.StdioTransport{})
}

func runQuiet(ctx context.Context, _ *mcp.CallToolRequest, r request) (*mcp.CallToolResult, response, error) {
	if r.Program == "" || (r.Cwd != "" && !filepath.IsAbs(r.Cwd)) {
		return nil, response{}, errors.New("program is required and cwd must be absolute when specified")
	}
	if r.TimeoutMS == 0 {
		r.TimeoutMS = 600000
	}
	if r.TimeoutMS < 1 || r.TimeoutMS > 86400000 {
		return nil, response{}, errors.New("timeout_ms must be between 1 and 86400000")
	}

	// One fresh launcher per call. CWD, stdio and job lifetime stay local to
	// this invocation even when the MCP client sends simultaneous requests.
	exe, err := os.Executable()
	if err != nil {
		return nil, response{}, err
	}
	args := []string{"--timeout", strconv.Itoa(r.TimeoutMS) + "ms", "--", r.Program}
	cmd := exec.CommandContext(ctx, exe, append(args, r.Args...)...)
	cmd.Dir = r.Cwd
	cmd.SysProcAttr = &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	cmd.WaitDelay = 2 * time.Second
	var stdout, stderr capture
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err = cmd.Run()
	if ctx.Err() != nil {
		return nil, response{}, ctx.Err()
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return nil, response{}, fmt.Errorf("launcher: %w", err)
	}
	result := response{
		Code:      cmd.ProcessState.ExitCode(),
		Stdout:    strings.ToValidUTF8(stdout.buf.String(), "�"),
		Stderr:    strings.ToValidUTF8(stderr.buf.String(), "�"),
		Truncated: stdout.cut || stderr.cut,
	}
	if result.Code != 0 {
		// The SDK skips its normal output encoding for tool errors. Provide
		// both representations so clients still receive the diagnostics.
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
