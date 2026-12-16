package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

type childReport struct {
	Args  []string
	Cwd   string
	Stdin []byte
	Env   string
}

// Reuse this test executable as a child so no shell parses the arguments.
func TestTaxfreeHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	if os.Args[3] == "sleep" {
		time.Sleep(30 * time.Second)
		os.Exit(0)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		t.Fatal(err)
	}
	report := childReport{os.Args[4:], cwd, input, os.Getenv("TAXFREE_TEST_VALUE")}
	if err := json.NewEncoder(os.Stdout).Encode(report); err != nil {
		t.Fatal(err)
	}
	fmt.Fprint(os.Stderr, "diagnostic")
	os.Exit(37)
}

func TestTaxfree(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "taxfree test.exe")
	hidden := &windows.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	build := exec.CommandContext(t.Context(), "go", "build", "-ldflags", "-H=windowsgui", "-o", exe, ".")
	build.SysProcAttr = hidden
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const input = "binary\x00data\r\n\xff"
	const env = "Grüße 🎮"
	run := func(t *testing.T, wantCode int, args ...string) (string, string) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, exe, args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "TAXFREE_TEST_VALUE="+env)
		cmd.SysProcAttr = hidden
		cmd.WaitDelay = 2 * time.Second
		var stdout, stderr bytes.Buffer
		cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(input), &stdout, &stderr
		err := cmd.Run()
		if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != wantCode || ctx.Err() != nil {
			t.Fatalf("expected exit %d, got %v; stdout %q, stderr %q", wantCode, err, stdout.String(), stderr.String())
		}
		return stdout.String(), stderr.String()
	}
	const helper = "-test.run=^TestTaxfreeHelper$"
	t.Run("round trip", func(t *testing.T) {
		args := []string{"", "a b", "東京 🦊", "a\"b", "trailing slash \\", "a\\\"b", "&|<>%!", "--timeout", ""}
		out, diagnostic := run(t, 37, append([]string{"--", self, helper, "--", "echo"}, args...)...)
		var got childReport
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("invalid stdout %q: %v", out, err)
		}
		if !slices.Equal(got.Args, args) || !strings.EqualFold(got.Cwd, dir) || string(got.Stdin) != input || got.Env != env || diagnostic != "diagnostic" {
			t.Errorf("unexpected child report %+v, stderr %q", got, diagnostic)
		}
	})
	batch := filepath.Join(dir, "not-a-program.cmd")
	if err := os.WriteFile(batch, []byte("@exit /b 99\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name string
		code int
		args []string
	}{
		{"timeout", 124, []string{"--timeout", "100ms", "--", self, helper, "--", "sleep"}},
		{"empty command", 2, []string{"--"}},
		{"zero timeout", 2, []string{"--timeout", "0", "--", self, helper, "--", "echo"}},
		{"excess timeout", 2, []string{"--timeout", "25h", "--", self, helper, "--", "echo"}},
		{"missing program", 125, []string{"--", filepath.Join(dir, "missing.exe")}},
		{"implicit shell", 125, []string{"--", batch}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, diagnostic := run(t, tc.code, tc.args...)
			if out != "" || diagnostic == "" {
				t.Errorf("expected diagnostic on stderr only, got stdout %q, stderr %q", out, diagnostic)
			}
		})
	}
}
