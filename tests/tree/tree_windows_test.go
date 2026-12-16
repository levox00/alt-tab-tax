// Package tree tests real Win32 desktop inheritance and process lifetime.
package tree

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

func currentDesktop(t *testing.T) string {
	t.Helper()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	user := windows.NewLazySystemDLL("user32.dll")
	desk, _, err := user.NewProc("GetThreadDesktop").Call(uintptr(windows.GetCurrentThreadId()))
	if desk == 0 {
		t.Fatal(err)
	}
	const uoiName = 2
	var buf [512]uint16
	var n uint32
	ok, _, err := user.NewProc("GetUserObjectInformationW").Call(desk, uoiName,
		uintptr(unsafe.Pointer(&buf[0])), unsafe.Sizeof(buf), uintptr(unsafe.Pointer(&n)))
	if ok == 0 {
		t.Fatal(err)
	}
	return windows.UTF16ToString(buf[:])
}

func TestTreeHelper(t *testing.T) {
	if len(os.Args) != 5 || os.Args[2] != "--" {
		t.Skip("only run as an isolated subprocess")
	}
	dir, role := os.Args[3], os.Args[4]
	path := filepath.Join(dir, role)
	data := fmt.Sprintf("%d %s", os.Getpid(), currentDesktop(t))
	if err := os.WriteFile(path+".tmp", []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		t.Fatal(err)
	}
	if next := map[string]string{"root": "child", "child": "grandchild"}[role]; next != "" {
		// No explicit desktop or inherited desktop handle at either hop.
		cmd := exec.Command(os.Args[0], "-test.run=^TestTreeHelper$", "--", dir, next)
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer cmd.Process.Release()
	}
	// Bound lifetime even if a broken runner leaves these helpers behind.
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if role == "root" {
			if _, err := os.Stat(filepath.Join(dir, "release")); err == nil {
				return
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("helper outlived its job")
}

func observe(t *testing.T, ctx context.Context, dir, role string) string {
	t.Helper()
	path := filepath.Join(dir, role)
	var pid uint32
	var desktop string
	for {
		data, err := os.ReadFile(path)
		if os.IsNotExist(err) && ctx.Err() == nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := fmt.Sscan(string(data), &pid, &desktop); err != nil {
			t.Fatal(err)
		}
		break
	}
	// Hold a real process handle before releasing the root so PID
	// reuse and processes that never started cannot fake cleanup.
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer windows.CloseHandle(h)
		if state, err := windows.WaitForSingleObject(h, 2000); err != nil || state != windows.WAIT_OBJECT_0 {
			t.Errorf("%s still running: status %d, %v", role, state, err)
		}
	})
	if state, err := windows.WaitForSingleObject(h, 0); err != nil || state != uint32(windows.WAIT_TIMEOUT) {
		t.Fatalf("%s not alive: status %d, %v", role, state, err)
	}
	return desktop
}

func TestTree(t *testing.T) {
	runner := filepath.Join(t.TempDir(), "taxfree.exe")
	build := exec.Command("go", "build", "-ldflags", "-H=windowsgui", "-o", runner, "../../cmd/taxfree")
	build.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	for _, tc := range []struct {
		name, timeout string
		code          int
	}{{"root_exit", "15s", 0}, {"timeout", "3s", 124}} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, runner, "--timeout", tc.timeout, "--", os.Args[0], "-test.run=^TestTreeHelper$", "--", dir, "root")
			cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					cancel()
					cmd.Wait()
				}
			}()
			root := observe(t, ctx, dir, "root")
			if !strings.HasPrefix(root, "isolated-") || root == currentDesktop(t) {
				t.Errorf("expected a fresh private desktop, got %q", root)
			}
			for _, role := range []string{"child", "grandchild"} {
				if desktop := observe(t, ctx, dir, role); desktop != root {
					t.Errorf("%s desktop %q, expected root desktop %q", role, desktop, root)
				}
			}
			if tc.code == 0 {
				if err := os.WriteFile(filepath.Join(dir, "release"), nil, 0600); err != nil {
					t.Fatal(err)
				}
			}
			err := cmd.Wait()
			if cmd.ProcessState.ExitCode() != tc.code {
				t.Fatalf("runner: %v, want exit %d", err, tc.code)
			}
		})
	}
}
