package isolation

import (
	"regexp"
	"syscall"
	"testing"
	"unsafe"
)

func TestDesktopLifecycle(t *testing.T) {
	openDesktop := user32.NewProc("OpenDesktopW")
	validName := regexp.MustCompile("^isolated-[0-9a-f]{32}$")
	var previous string
	for i := 0; i < 2; i++ {
		d, err := New()
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := d.Close(); err != nil {
				t.Error(err)
			}
		})

		name := syscall.UTF16ToString(d.name)
		if !validName.MatchString(name) || name == previous {
			t.Fatalf("unexpected desktop name %q (previous %q)", name, previous)
		}
		previous = name
		// A child must be able to open the desktop by name alone.
		const desktopReadObjects = 0x0001
		h, _, err := openDesktop.Call(uintptr(unsafe.Pointer(d.Name())), 0, 0, desktopReadObjects)
		if h == 0 {
			t.Fatalf("OpenDesktopW: %v", err)
		}
		if ok, _, err := closeDesktop.Call(h); ok == 0 {
			t.Fatalf("CloseDesktop: %v", err)
		}
		if i == 1 {
			// Exercise explicit release followed by the cleanup above.
			if err := d.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
}
