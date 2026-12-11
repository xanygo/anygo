//go:build windows

package xprocess

import (
	"os/exec"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	procCreateJobObjectW         = kernel32.NewProc("CreateJobObjectW")
	procSetInformationJobObject  = kernel32.NewProc("SetInformationJobObject")
	procAssignProcessToJobObject = kernel32.NewProc("AssignProcessToJobObject")
	procWaitForSingleObject      = kernel32.NewProc("WaitForSingleObject")
	procCloseHandle              = kernel32.NewProc("CloseHandle")
)

const (
	jobObjectExtendedLimitInformation = 9
	jobObjectLimitKillOnJobClose      = 0x2000

	createNewProcessGroup = 0x00000200

	waitObject0 = 0
	waitFailed  = 0xFFFFFFFF
	infinite    = 0xFFFFFFFF
)

type ioCounters struct {
	ReadOperationCount  uint64
	WriteOperationCount uint64
	OtherOperationCount uint64
	ReadTransferCount   uint64
	WriteTransferCount  uint64
	OtherTransferCount  uint64
}

type jobBasicLimitInformation struct {
	PerProcessUserTimeLimit int64
	PerJobUserTimeLimit     int64
	LimitFlags              uint32
	MinimumWorkingSetSize   uintptr
	MaximumWorkingSetSize   uintptr
	ActiveProcessLimit      uint32
	Affinity                uintptr
	PriorityClass           uint32
	SchedulingClass         uint32
}

type jobExtendedLimitInformation struct {
	BasicLimitInformation jobBasicLimitInformation
	IoInfo                ioCounters
	ProcessMemoryLimit    uintptr
	JobMemoryLimit        uintptr
	PeakProcessMemoryUsed uintptr
	PeakJobMemoryUsed     uintptr
}

func configure(cmd *exec.Cmd, opts Option) error {
	attr := cmd.SysProcAttr
	if attr == nil {
		attr = &syscall.SysProcAttr{}
	}

	if opts.HideWindow {
		attr.HideWindow = true
	}

	if opts.NewProcessGroup {
		attr.CreationFlags |= createNewProcessGroup
	}

	cmd.SysProcAttr = attr
	return nil
}

func attachKillWithParent(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return syscall.EINVAL
	}

	// 创建 Job Object。
	job, _, callErr := procCreateJobObjectW.Call(0, 0)
	if job == 0 {
		return windowsCallError(callErr)
	}

	// 设置关闭 Job Object 时终止其中所有进程。
	info := jobExtendedLimitInformation{
		BasicLimitInformation: jobBasicLimitInformation{
			LimitFlags: jobObjectLimitKillOnJobClose,
		},
	}

	ret, _, callErr := procSetInformationJobObject.Call(
		job,
		jobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
	)
	runtime.KeepAlive(&info)

	if ret == 0 {
		_, _, _ = procCloseHandle.Call(job)
		return windowsCallError(callErr)
	}

	// 将刚启动的子进程加入 Job Object。
	var assignErr error

	err := cmd.Process.WithHandle(func(processHandle uintptr) {
		ret, _, callErr := procAssignProcessToJobObject.Call(
			job,
			processHandle,
		)
		if ret == 0 {
			assignErr = windowsCallError(callErr)
		}
	})

	if err != nil {
		_, _, _ = procCloseHandle.Call(job)
		return err
	}

	if assignErr != nil {
		_, _, _ = procCloseHandle.Call(job)
		return assignErr
	}

	// Job 中的所有进程结束后，Job Object 变为 signaled。
	// 此时关闭句柄，避免句柄泄漏。
	//
	// 如果父进程先退出，Windows 会关闭父进程持有的句柄，
	// KILL_ON_JOB_CLOSE 会终止 Job 中的进程。
	go func() {
		ret, _, _ := procWaitForSingleObject.Call(job, infinite)
		if ret == waitObject0 || ret == waitFailed {
			_, _, _ = procCloseHandle.Call(job)
		}
	}()

	return nil
}

func windowsCallError(err error) error {
	if errno, ok := err.(syscall.Errno); ok && errno != 0 {
		return errno
	}
	return syscall.EINVAL
}
