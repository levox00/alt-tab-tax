//go:build darwin || linux

// Package focus checks the launch conditions without opening any windows.
package focus

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/levox00/alt-tab-tax/internal/isolation"
	"golang.org/x/sys/unix"
)

const CheckHelp = "verify the headless launch environment without opening a window"

func QuietCheck() error              { return Check() }
func QuietChild(parent string) error { return Child(parent) }

func Check() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	code, err := isolation.Run([]string{self, "--focus-child", "headless"}, 15*time.Second)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("headless probe exited with status %d", code)
	}
	return nil
}

func Child(_ string) error {
	sid, err := unix.Getsid(0)
	if err != nil || sid != os.Getpid() {
		return errors.New("expected a separate session")
	}
	for _, key := range []string{"DISPLAY", "WAYLAND_DISPLAY", "WAYLAND_SOCKET", "XAUTHORITY", "XDG_ACTIVATION_TOKEN", "DESKTOP_STARTUP_ID"} {
		if _, exists := os.LookupEnv(key); exists {
			return fmt.Errorf("unexpected %s in child", key)
		}
	}
	info, err := os.Stat(os.Getenv("XDG_RUNTIME_DIR"))
	if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 || os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "unix:path=/dev/null" {
		return errors.New("expected private runtime directory and disabled session bus")
	}
	if runtime.GOOS == "darwin" {
		// With no file argument, open would print usage. Its execution
		// must be denied before it starts.
		err := exec.Command("/usr/bin/open").Run()
		if !errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("expected macOS to deny /usr/bin/open, got %v", err)
		}
		fmt.Println("macOS open helper blocked")
	}
	fmt.Println("Private session and runtime directory verified. No inherited display or session bus.")
	return nil
}
