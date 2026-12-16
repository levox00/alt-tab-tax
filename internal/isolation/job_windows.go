package isolation

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Job owns the handle that keeps a command and its descendants alive.
type Job struct {
	handle windows.Handle
}

// NewJob creates an unnamed, non-inheritable job. Neither breakaway flag is set.
func NewJob() (*Job, error) {
	h, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("CreateJobObjectW: %w", err)
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	_, err = windows.SetInformationJobObject(h, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)))
	if err != nil {
		windows.CloseHandle(h)
		return nil, fmt.Errorf("SetInformationJobObject: %w", err)
	}
	return &Job{handle: h}, nil
}

// Handle returns a borrowed handle for PROC_THREAD_ATTRIBUTE_JOB_LIST.
func (j *Job) Handle() syscall.Handle {
	return syscall.Handle(j.handle)
}

// Close terminates any remaining members, including background children.
func (j *Job) Close() error {
	if j.handle == 0 {
		return nil
	}
	if err := windows.CloseHandle(j.handle); err != nil {
		return fmt.Errorf("CloseHandle(job): %w", err)
	}
	j.handle = 0
	return nil
}
