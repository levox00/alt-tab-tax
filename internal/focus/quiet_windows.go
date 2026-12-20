package focus

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/levox00/alt-tab-tax/internal/isolation"
)

// QuietCheck uses the production launch path. Neither side creates a
// window, changes desktops or requests the foreground.
func QuietCheck() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	runtime.LockOSThread()
	own, _, err := desktops()
	runtime.UnlockOSThread()
	if err != nil {
		return err
	}
	code, err := isolation.Run([]string{self, "--quiet-child", own}, 15*time.Second)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("private desktop check failed (%d)", code)
	}
	return nil
}

func QuietChild(parent string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	own, input, err := desktops()
	if err != nil {
		return err
	}
	console, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleWindow").Call()
	if !privateName.MatchString(own) || strings.EqualFold(own, parent) || strings.EqualFold(own, input) || console != 0 {
		return fmt.Errorf("private desktop or console check failed")
	}
	fmt.Printf("private_desktop=true input_desktop_separate=true console_handle=%d\n", console)
	return nil
}
