// Package focus checks a release binary from an interactive Windows desktop.
package focus

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const CheckHelp = "measure foreground changes during an isolated window test"

var (
	user32       = syscall.NewLazyDLL("user32.dll")
	currentTID   = syscall.NewLazyDLL("kernel32.dll").NewProc("GetCurrentThreadId")
	threadDesk   = user32.NewProc("GetThreadDesktop")
	inputDesk    = user32.NewProc("OpenInputDesktop")
	closeDesk    = user32.NewProc("CloseDesktop")
	objectInfo   = user32.NewProc("GetUserObjectInformationW")
	createWindow = user32.NewProc("CreateWindowExW")
	showWindow   = user32.NewProc("ShowWindow")
	isVisible    = user32.NewProc("IsWindowVisible")
	foreground   = user32.NewProc("GetForegroundWindow")
	setFront     = user32.NewProc("SetForegroundWindow")
	destroy      = user32.NewProc("DestroyWindow")
	privateName  = regexp.MustCompile(`^isolated-[0-9a-f]{32}$`)
)

func desktopName(handle uintptr) (string, error) {
	const uoiName = 2
	var name [512]uint16
	var size uint32
	ok, _, err := objectInfo.Call(handle, uoiName, uintptr(unsafe.Pointer(&name[0])),
		unsafe.Sizeof(name), uintptr(unsafe.Pointer(&size)))
	if ok == 0 {
		return "", fmt.Errorf("GetUserObjectInformationW: %w", err)
	}
	return syscall.UTF16ToString(name[:]), nil
}

func desktops() (thread, input string, err error) {
	tid, _, _ := currentTID.Call()
	own, _, e := threadDesk.Call(tid)
	if own == 0 {
		return "", "", fmt.Errorf("GetThreadDesktop: %w", e)
	}
	thread, err = desktopName(own)
	if err != nil {
		return
	}
	const desktopReadObjects = 1
	active, _, e := inputDesk.Call(0, 0, desktopReadObjects)
	if active == 0 {
		return "", "", fmt.Errorf("OpenInputDesktop: %w", e)
	}
	defer closeDesk.Call(active)
	input, err = desktopName(active)
	return
}

type result struct {
	Desktop  string
	Window   uintptr
	Attempts int
}

func Child(parent string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	own, input, err := desktops()
	if err != nil {
		return err
	}
	// Fail closed even if the runner forwards arguments without isolating us.
	if !privateName.MatchString(own) || strings.EqualFold(own, parent) || strings.EqualFold(own, input) {
		return fmt.Errorf("refusing to create a window: child=%q parent=%q input=%q", own, parent, input)
	}
	const wsOverlappedWindow = 0x00CF0000
	class, _ := syscall.UTF16PtrFromString("STATIC")
	title, _ := syscall.UTF16PtrFromString("Focus regression test")
	hwnd, _, e := createWindow.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)),
		wsOverlappedWindow, 20, 20, 320, 160, 0, 0, 0, 0)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW: %w", e)
	}
	defer destroy.Call(hwnd)
	// STARTUPINFO may force SW_HIDE on the very first ShowWindow.
	const swShow = 5
	showWindow.Call(hwnd, swShow)
	showWindow.Call(hwnd, swShow)
	if visible, _, _ := isVisible.Call(hwnd); visible == 0 {
		return fmt.Errorf("probe window stayed hidden on %q", own)
	}
	report := result{Desktop: own, Window: hwnd}
	for report.Attempts < 12 {
		setFront.Call(hwnd)
		report.Attempts++
		time.Sleep(25 * time.Millisecond)
	}
	return json.NewEncoder(os.Stdout).Encode(report)
}

func Check() error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	own, input, err := desktops()
	if err != nil {
		return err
	}
	initial, _, _ := foreground.Call()
	if initial == 0 || !strings.EqualFold(own, input) {
		return fmt.Errorf("run from an unlocked interactive Windows desktop")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "--", self, "--focus-child", own)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, os.Stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	tick := time.NewTicker(2 * time.Millisecond)
	defer tick.Stop()
	samples, changes := 0, 0
	last := initial
	for {
		select {
		case <-tick.C:
		case err = <-done:
			if err != nil {
				return fmt.Errorf("runner: %w", err)
			}
			var r result
			if err := json.Unmarshal(out.Bytes(), &r); err != nil {
				return fmt.Errorf("missing probe report: %w", err)
			}
			_, final, err := desktops()
			if err != nil {
				return err
			}
			now, _, _ := foreground.Call()
			fmt.Printf("input=%s child=%s hwnd=%#x attempts=%d samples=%d foreground_changes=%d\n",
				input, r.Desktop, r.Window, r.Attempts, samples, changes)
			if r.Window == 0 || r.Attempts != 12 || !privateName.MatchString(r.Desktop) || samples < 2 {
				return fmt.Errorf("incomplete probe")
			}
			if changes != 0 || now != initial || final != input {
				return fmt.Errorf("foreground or desktop changed during test; retry without switching apps")
			}
			return nil
		}
		now, _, _ := foreground.Call()
		samples++
		if now != last {
			changes++
			last = now
		}
	}
}
