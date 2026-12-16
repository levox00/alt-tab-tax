// Package isolation creates a separate Win32 desktop for a command.
// The command keeps its normal file access and user permissions.
package isolation

import (
	"crypto/rand"
	"fmt"
	"syscall"
	"unsafe"
)

var (
	user32        = syscall.NewLazyDLL("user32.dll")
	createDesktop = user32.NewProc("CreateDesktopW")
	closeDesktop  = user32.NewProc("CloseDesktop")
)

// Desktop owns one HDESK. Keep it open until the command has exited.
type Desktop struct {
	handle uintptr
	name   []uint16
}

// New creates a desktop in the caller's window station without switching to it.
func New() (*Desktop, error) {
	// CreateDesktopW can reopen an existing desktop. A random name avoids
	// collisions between concurrent invocations or with the input desktop.
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return nil, fmt.Errorf("generate desktop name: %w", err)
	}
	name, err := syscall.UTF16FromString(fmt.Sprintf("isolated-%x", id))
	if err != nil {
		return nil, fmt.Errorf("encode desktop name: %w", err)
	}

	// Request only the mandatory DESKTOP_CREATEWINDOW. Null security
	// attributes leave the handle non-inheritable. The child opens by name.
	const desktopCreateWindow = 0x0002
	h, _, err := createDesktop.Call(uintptr(unsafe.Pointer(&name[0])), 0, 0, 0, desktopCreateWindow, 0)
	if h == 0 {
		return nil, fmt.Errorf("CreateDesktopW: %w", err)
	}
	return &Desktop{handle: h, name: name}, nil
}

// Name returns the station-relative, NUL-terminated STARTUPINFO.lpDesktop.
func (d *Desktop) Name() *uint16 { return &d.name[0] }

// Close releases the desktop handle. It is safe to call again after success.
func (d *Desktop) Close() error {
	if d.handle == 0 {
		return nil
	}
	if ok, _, err := closeDesktop.Call(d.handle); ok == 0 {
		return fmt.Errorf("CloseDesktop: %w", err)
	}
	d.handle = 0
	return nil
}
