// Package output reduces human-readable build logs for the MCP transport.
// The launcher and the command's actual stdout/stderr are never modified.
package output

import (
	"path/filepath"
	"strings"
)

type Profile uint8

const (
	Plain Profile = iota
	Build
	Go
	Cargo
	JS
	Python
	Git
)

// Only opt in commands whose output is normally a human-readable log.
// Do not guess what a shell, script, or arbitrary alias will run.
func Detect(program string, args []string) Profile {
	name := strings.ToLower(filepath.Base(program))
	for _, ext := range []string{".exe", ".cmd", ".bat"} {
		name = strings.TrimSuffix(name, ext)
	}
	for _, a := range args {
		if strings.Contains(a, "json") || a == "--porcelain" || strings.HasPrefix(a, "--porcelain=") || a == "--diff" || a == "-z" || strings.HasPrefix(a, "--format") || strings.HasPrefix(a, "--message-format") || strings.HasPrefix(a, "--reporter") || a == "--tap" {
			return Plain
		}
	}
	if name == "node" && len(args) > 0 {
		if strings.ToLower(filepath.Base(args[0])) != "npm-cli.js" {
			return Plain
		}
		name, args = "npm", args[1:]
	}
	if name == "python" || name == "python3" || name == "py" {
		if len(args) < 2 || args[0] != "-m" {
			return Plain
		}
		name, args = args[1], args[2:]
	}
	arg := ""
	if len(args) > 0 {
		arg = args[0]
	}
	switch name {
	case "go":
		switch arg {
		case "build", "test", "vet":
			return Go
		}
	case "cargo":
		switch arg {
		case "build", "check", "test", "clippy", "bench":
			return Cargo
		}
	case "npm", "pnpm", "yarn", "bun":
		switch arg {
		case "test", "build", "install", "ci", "lint":
			return JS
		case "run", "run-script":
			if len(args) > 1 {
				switch args[1] {
				case "test", "build", "lint":
					return JS
				}
			}
		}
	case "jest", "vitest":
		return JS
	case "pytest", "pytest3", "unittest":
		return Python
	case "git":
		switch arg {
		case "fetch", "clone", "pull", "push":
			return Git
		}
	}
	return Plain
}

// A progress label alone is insufficient if a line carries a diagnostic.
func (p Profile) routine(line string) bool {
	switch p {
	case Go:
		return strings.HasPrefix(line, "ok  \t") || strings.HasPrefix(line, "ok \t") ||
			strings.HasPrefix(line, "?   \t") && strings.HasSuffix(line, "[no test files]") ||
			strings.HasPrefix(line, "--- PASS: ") || strings.HasPrefix(line, "go: downloading ")
	case Cargo:
		return strings.HasPrefix(line, "Compiling ") || strings.HasPrefix(line, "Checking ") ||
			strings.HasPrefix(line, "Downloading ") || strings.HasPrefix(line, "Downloaded ") ||
			strings.HasPrefix(line, "test ") && strings.HasSuffix(line, " ... ok")
	case JS, Build:
		return strings.HasPrefix(line, "PASS ") || strings.HasPrefix(line, "✓ ") || strings.HasPrefix(line, "✔ ")
	case Python:
		return strings.HasSuffix(line, " ... ok") || strings.Contains(line, "::") &&
			(strings.HasSuffix(line, " PASSED") || strings.Contains(line, " PASSED ["))
	case Git:
		line = strings.TrimPrefix(line, "remote: ")
		for _, prefix := range []string{"Receiving objects: ", "Counting objects: ", "Compressing objects: ", "Resolving deltas: ", "Updating files: "} {
			if strings.HasPrefix(line, prefix) && strings.Contains(line, "%") {
				return true
			}
		}
	}
	return false
}
