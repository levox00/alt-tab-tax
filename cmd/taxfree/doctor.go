package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Inspect the server's own view of the filesystem, even if it can't
// relaunch itself. This is separate from the opt-in isolation test.
type launchInfo struct {
	path    string
	initial os.FileInfo
}

func observeLauncher() launchInfo {
	p, _ := os.Executable()
	info, _ := os.Stat(p)
	return launchInfo{p, info}
}

type statusRequest struct {
	Cwd string `json:"cwd,omitempty" jsonschema:"Absolute working directory to check from this MCP server."`
}

type report struct {
	Version    string `json:"version"`
	Platform   string `json:"platform"`
	Executable string `json:"executable"`
	Launcher   string `json:"launcher"`
	ServerCwd  string `json:"server_cwd"`
	WorkingDir string `json:"working_directory"`
}

func (l launchInfo) inspect(cwd string) report {
	root, _ := os.Getwd()
	if cwd == "" {
		cwd = root
	}
	r := report{version, runtime.GOOS + "/" + runtime.GOARCH, l.path, "available", root, "available"}
	now, err := os.Stat(l.path)
	switch {
	case err != nil || !now.Mode().IsRegular():
		r.Launcher = "unavailable"
	case l.initial == nil || !os.SameFile(l.initial, now) || l.initial.Size() != now.Size() || !l.initial.ModTime().Equal(now.ModTime()):
		r.Launcher = "changed; restart the MCP server"
	}
	if !filepath.IsAbs(cwd) {
		r.WorkingDir = "absolute path required"
	} else if info, err := os.Stat(cwd); err != nil {
		r.WorkingDir = "unavailable"
	} else if !info.IsDir() {
		r.WorkingDir = "not a directory"
	}
	return r
}

func (l launchInfo) status(_ context.Context, _ *mcp.CallToolRequest, r statusRequest) (*mcp.CallToolResult, report, error) {
	return nil, l.inspect(r.Cwd), nil
}

func doctor() error {
	r := observeLauncher().inspect("")
	if err := json.NewEncoder(os.Stdout).Encode(r); err != nil {
		return err
	}
	if r.Launcher != "available" || r.WorkingDir != "available" {
		return fmt.Errorf("launcher or working directory unavailable")
	}
	return nil
}
