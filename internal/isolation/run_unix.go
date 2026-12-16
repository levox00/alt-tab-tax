//go:build darwin || linux

package isolation

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

// Removing WAYLAND_DISPLAY alone still permits a client to discover
// wayland-0 in the caller's XDG_RUNTIME_DIR. Use a fresh directory per
// command. Give D-Bus an explicit non-listening address to avoid autolaunch.
func headlessEnv(runtimeDir string) []string {
	env := make([]string, 0, len(os.Environ())+3)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "DISPLAY", "XAUTHORITY", "WAYLAND_DISPLAY", "WAYLAND_SOCKET", "MIR_SOCKET",
			"XDG_RUNTIME_DIR", "XDG_ACTIVATION_TOKEN", "DESKTOP_STARTUP_ID",
			"DBUS_SESSION_BUS_ADDRESS", "DBUS_STARTER_ADDRESS", "DBUS_STARTER_BUS_TYPE",
			"SESSION_MANAGER", "BROWSER":
			continue
		}
		env = append(env, entry)
	}
	return append(env, "XDG_RUNTIME_DIR="+runtimeDir, "DBUS_SESSION_BUS_ADDRESS=unix:path=/dev/null", "BROWSER=/usr/bin/false")
}

// Run starts a new session and owns the root's process group. Programs
// deliberately starting a different process group can outlive the launcher.
func Run(argv []string, timeout time.Duration) (uint32, error) {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return 125, err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return 125, err
	}
	cmd := platformCommand(path, argv)
	if cmd.Err != nil {
		return 125, cmd.Err
	}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(stop)
	tmp, err := filepath.Abs(os.TempDir())
	if err != nil {
		return 125, err
	}
	dir, err := os.MkdirTemp(tmp, "taxfree-")
	if err != nil {
		return 125, fmt.Errorf("private runtime directory: %w", err)
	}
	defer os.RemoveAll(dir)
	cmd.Env = headlessEnv(dir)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		return 125, fmt.Errorf("headless launch: %w", err)
	}
	// Pass file descriptors directly. Waiting on copy goroutines here would
	// deadlock if an orphan kept the output pipes open after the root exited.
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	pgid := cmd.Process.Pid
	killGroup := func() { _ = syscall.Kill(-pgid, syscall.SIGKILL) }
	select {
	case err := <-done:
		killGroup()
		var exit *exec.ExitError
		if err != nil && !errors.As(err, &exit) {
			return 125, fmt.Errorf("wait: %w", err)
		}
		status := cmd.ProcessState.Sys().(syscall.WaitStatus)
		if status.Signaled() {
			return 128 + uint32(status.Signal()), nil
		}
		return uint32(status.ExitStatus()), nil
	case <-timer.C:
		killGroup()
		<-done
		return 124, fmt.Errorf("time limit reached (%s), ended process group", timeout)
	case sig := <-stop:
		killGroup()
		<-done
		return 128 + uint32(sig.(syscall.Signal)), fmt.Errorf("interrupted by %v", sig)
	}
}
