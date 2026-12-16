package isolation

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	Description = "Run a Windows executable on a private Win32 desktop."
	// ProcThreadAttributeValue(ProcThreadAttributeJobList, FALSE, TRUE, FALSE)
	jobList     = 0x0002000d
	launchError = 125
	timedOut    = 124
)

// Run keeps the job and desktop alive exactly as long as the root command.
// This launcher runs one command per process. Its caller supplies pipes or
// files for standard I/O. There is deliberately no interactive console.
func Run(argv []string, timeout time.Duration) (uint32, error) {
	path, err := exec.LookPath(argv[0])
	if err != nil {
		return launchError, err
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return launchError, err
	}
	if !strings.EqualFold(filepath.Ext(path), ".exe") {
		return launchError, fmt.Errorf("expected a Windows .exe, got %q; pass the interpreter explicitly", path)
	}
	app, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return launchError, err
	}
	line, err := windows.UTF16PtrFromString(commandLine(path, argv[1:]))
	if err != nil {
		return launchError, err
	}
	desktop, err := New()
	if err != nil {
		return launchError, err
	}
	defer desktop.Close()
	job, err := NewJob()
	if err != nil {
		return launchError, err
	}
	defer job.Close()

	child, err := start(app, line, desktop, job)
	if err != nil {
		return launchError, err
	}
	defer windows.CloseHandle(child)
	ms := uint32((timeout + time.Millisecond - 1) / time.Millisecond)
	status, err := windows.WaitForSingleObject(child, ms)
	if err != nil {
		return launchError, fmt.Errorf("wait: %w", err)
	}
	if status == uint32(windows.WAIT_TIMEOUT) {
		return timedOut, fmt.Errorf("time limit reached (%s), ending job", timeout)
	}
	if status != windows.WAIT_OBJECT_0 {
		return launchError, fmt.Errorf("unexpected wait result %#x", status)
	}
	var code uint32
	if err := windows.GetExitCodeProcess(child, &code); err != nil {
		return launchError, fmt.Errorf("exit code: %w", err)
	}
	return code, nil
}

// cmd.exe has a private grammar. In the explicit /d /s /c form, /s
// removes one pair of outer quotes, leaving the trusted script verbatim.
func commandLine(path string, args []string) string {
	if strings.EqualFold(filepath.Base(path), "cmd.exe") && len(args) == 4 &&
		strings.EqualFold(args[0], "/d") && strings.EqualFold(args[1], "/s") && strings.EqualFold(args[2], "/c") {
		return windows.ComposeCommandLine([]string{path, "/d", "/s", "/c"}) + " \"" + args[3] + "\""
	}
	return windows.ComposeCommandLine(append([]string{path}, args...))
}

func start(app, line *uint16, desktop *Desktop, job *Job) (windows.Handle, error) {
	attrs, err := windows.NewProcThreadAttributeList(2)
	if err != nil {
		return 0, err
	}
	defer attrs.Delete()

	// Bind atomically at creation. Even if the launcher dies during startup,
	// a child cannot start outside the kill-on-close job.
	h := windows.Handle(job.Handle())
	if err := attrs.Update(jobList, unsafe.Pointer(&h), unsafe.Sizeof(h)); err != nil {
		return 0, fmt.Errorf("set job list: %w", err)
	}

	// An inherited desktop handle could override lpDesktop. Whitelist only
	// fresh, inheritable duplicates of the three standard streams.
	var std [3]windows.Handle
	for i, f := range []*os.File{os.Stdin, os.Stdout, os.Stderr} {
		std[i], err = duplicateStream(f)
		if err != nil {
			return 0, fmt.Errorf("standard stream %d: %w", i, err)
		}
		defer windows.CloseHandle(std[i])
	}
	if err := attrs.Update(windows.PROC_THREAD_ATTRIBUTE_HANDLE_LIST, unsafe.Pointer(&std[0]), unsafe.Sizeof(std)); err != nil {
		return 0, fmt.Errorf("set handle list: %w", err)
	}
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Desktop = desktop.Name()
	si.Flags = windows.STARTF_USESTDHANDLES | windows.STARTF_USESHOWWINDOW
	si.ShowWindow = windows.SW_HIDE
	si.StdInput, si.StdOutput, si.StdErr = std[0], std[1], std[2]
	si.ProcThreadAttributeList = attrs.List()
	const flags = windows.EXTENDED_STARTUPINFO_PRESENT | windows.CREATE_NO_WINDOW
	var pi windows.ProcessInformation
	if err := windows.CreateProcess(app, line, nil, nil, true, flags, nil, nil, &si.StartupInfo, &pi); err != nil {
		return 0, fmt.Errorf("isolated launch of %q: %w", windows.UTF16PtrToString(app), err)
	}
	windows.CloseHandle(pi.Thread)
	return pi.Process, nil
}

func duplicateStream(f *os.File) (windows.Handle, error) {
	src := windows.Handle(f.Fd())
	var mode uint32
	if src == 0 || src == windows.InvalidHandle || windows.GetConsoleMode(src, &mode) == nil {
		file, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
		if err != nil {
			return 0, err
		}
		defer file.Close()
		src = windows.Handle(file.Fd())
	}
	var dst windows.Handle
	self := windows.CurrentProcess()
	err := windows.DuplicateHandle(self, src, self, &dst, 0, true, windows.DUPLICATE_SAME_ACCESS)
	return dst, err
}
