//go:build windows

package win

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW = shell32.NewProc("ShellExecuteW")
)

const swShowNormal = 1

func ShellExecuteOpen(target string) error {
	if err := shell32.Load(); err != nil {
		return fmt.Errorf("load shell32: %w", err)
	}

	verb, _ := syscall.UTF16PtrFromString("open")
	file, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}

	ret, _, _ := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		0,
		swShowNormal,
	)

	if ret <= 32 {
		return fmt.Errorf("shellExecuteW failed: code %d", ret)
	}

	return nil
}
