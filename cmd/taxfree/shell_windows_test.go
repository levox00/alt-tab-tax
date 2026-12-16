package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestWindowsShells(t *testing.T) {
	dir := t.TempDir()
	runner := filepath.Join(dir, "taxfree.exe")
	hidden := &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-H=windowsgui", "-o", runner, ".")
	build.SysProcAttr = hidden
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}

	run := func(t *testing.T, wantCode int, wantText string, args ...string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, runner, append([]string{"--"}, args...)...)
		cmd.Dir = dir
		cmd.SysProcAttr = hidden
		cmd.WaitDelay = 2 * time.Second
		out, err := cmd.CombinedOutput()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != wantCode || strings.TrimSpace(string(out)) != wantText {
			t.Fatalf("got %v and %q, want exit %d and %q", err, out, wantCode, wantText)
		}
	}

	t.Run("cmd quoted path and argument", func(t *testing.T) {
		const batch = "@echo off\r\necho %~1\r\nexit /b 29\r\n"
		if err := os.WriteFile(filepath.Join(dir, "report status.cmd"), []byte(batch), 0600); err != nil {
			t.Fatal(err)
		}
		// /s strips one outer pair of quotes. The quotes inside the
		// single script argument must reach cmd.exe without backslashes.
		run(t, 29, "focus intact", "cmd.exe", "/d", "/s", "/c", `".\report status.cmd" "focus intact"`)
	})
	t.Run("Windows PowerShell UTF-8", func(t *testing.T) {
		const script = `[Console]::OutputEncoding = [Text.UTF8Encoding]::new($false); Write-Output 'Grüße 東京 🎮'; exit 31`
		run(t, 31, "Grüße 東京 🎮", "powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	})
}
