package isolation

import (
	"os"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func TestJobCloseTerminatesSuspendedChild(t *testing.T) {
	job, err := NewJob()
	if err != nil {
		t.Fatal(err)
	}
	defer job.Close()

	// Use a suspended copy of the test binary. It never needs to run code.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	app, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		t.Fatal(err)
	}
	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attrs.Delete()
	const procThreadAttributeJobList = 0x0002000d
	h := job.Handle()
	if err := attrs.Update(procThreadAttributeJobList, unsafe.Pointer(&h), unsafe.Sizeof(h)); err != nil {
		t.Fatal(err)
	}
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.ProcThreadAttributeList = attrs.List()
	var pi windows.ProcessInformation
	const flags = windows.CREATE_SUSPENDED | windows.CREATE_NO_WINDOW | windows.EXTENDED_STARTUPINFO_PRESENT
	if err := windows.CreateProcess(app, nil, nil, nil, false, flags, nil, nil, &si.StartupInfo, &pi); err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(pi.Thread)
	defer windows.CloseHandle(pi.Process)
	defer windows.TerminateProcess(pi.Process, 1) // fallback if job cleanup fails

	if status, err := windows.WaitForSingleObject(pi.Process, 0); err != nil || status != uint32(windows.WAIT_TIMEOUT) {
		t.Fatalf("expected live child before close, got %d (%v)", status, err)
	}
	if err := job.Close(); err != nil {
		t.Fatal(err)
	}
	if status, err := windows.WaitForSingleObject(pi.Process, 5000); err != nil || status != windows.WAIT_OBJECT_0 {
		t.Fatalf("expected terminated child after close, got %d (%v)", status, err)
	}
}

func TestJobLimitsAndLifetime(t *testing.T) {
	job, err := NewJob()
	if err != nil {
		t.Fatal(err)
	}
	defer job.Close()
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	err = windows.QueryInformationJobObject(windows.Handle(job.Handle()), windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits)), nil)
	if err != nil {
		t.Fatal(err)
	}
	if flags := limits.BasicLimitInformation.LimitFlags; flags != windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE {
		t.Fatalf("expected only kill-on-close, got flags %#x", flags)
	}
	if err := job.Close(); err != nil {
		t.Fatal(err)
	}
	if job.Handle() != 0 {
		t.Fatal("closed job returned a nonzero handle")
	}
	if err := job.Close(); err != nil {
		t.Fatalf("second close: %v", err)
	}
}
