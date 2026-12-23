//go:build windows

package win

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	ole32            = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx   = ole32.NewProc("CoInitializeEx")
	coUninitialize   = ole32.NewProc("CoUninitialize")
	coCreateInstance = ole32.NewProc("CoCreateInstance")
)

var (
	// CLSID_ShellLink
	clsidShellLink = syscall.GUID{
		Data1: 0x00021401,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46},
	}

	// IID_IShellLinkW
	iidShellLinkW = syscall.GUID{
		Data1: 0x000214F9,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46},
	}

	// IID_IPersistFile
	iidPersistFile = syscall.GUID{
		Data1: 0x0000010B,
		Data2: 0x0000,
		Data3: 0x0000,
		Data4: [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46},
	}
)

const (
	coinitApartmentThreaded = 0x2
	clsctxInprocServer      = 0x1
)

// shellLinkW 对应 IShellLinkW 接口。
type shellLinkW struct {
	vtbl *shellLinkWVtbl
}

type shellLinkWVtbl struct {
	QueryInterface      uintptr
	AddRef              uintptr
	Release             uintptr
	GetPath             uintptr
	GetIDList           uintptr
	SetIDList           uintptr
	GetDescription      uintptr
	SetDescription      uintptr
	GetWorkingDirectory uintptr
	SetWorkingDirectory uintptr
	GetArguments        uintptr
	SetArguments        uintptr
	GetHotkey           uintptr
	SetHotkey           uintptr
	GetShowCmd          uintptr
	SetShowCmd          uintptr
	GetIconLocation     uintptr
	SetIconLocation     uintptr
	SetRelativePath     uintptr
	Resolve             uintptr
	SetPath             uintptr
}

// persistFile 对应 IPersistFile 接口。
type persistFile struct {
	vtbl *persistFileVtbl
}

type persistFileVtbl struct {
	QueryInterface uintptr
	AddRef         uintptr
	Release        uintptr
	GetClassID     uintptr
	IsDirty        uintptr
	Load           uintptr
	Save           uintptr
	SaveCompleted  uintptr
	GetCurFile     uintptr
}

// checkHRESULT 检查 Windows COM 调用结果。
func checkHRESULT(op string, hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("%s: HRESULT 0x%08X", op, uint32(hr))
	}
	return nil
}

func callStringMethod(method uintptr, obj unsafe.Pointer, value string) error {
	p, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return err
	}

	hr, _, _ := syscall.SyscallN(method, uintptr(obj), uintptr(unsafe.Pointer(p)))

	return checkHRESULT("IShellLinkW", hr)
}

// CreateShortcut 创建 Windows 快捷方式。
func CreateShortcut(path string, exe string, workDir string, args []string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := coInitializeEx.Call(0, coinitApartmentThreaded)
	if err := checkHRESULT("CoInitializeEx", hr); err != nil {
		return err
	}
	defer coUninitialize.Call()

	var link *shellLinkW

	hr, _, _ = coCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidShellLink)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidShellLinkW)),
		uintptr(unsafe.Pointer(&link)),
	)
	if err := checkHRESULT("CoCreateInstance", hr); err != nil {
		return err
	}

	defer syscall.SyscallN(link.vtbl.Release, uintptr(unsafe.Pointer(link)))

	// 设置目标程序。
	if err := callStringMethod(
		link.vtbl.SetPath,
		unsafe.Pointer(link),
		exe,
	); err != nil {
		return err
	}

	// 设置工作目录。
	if workDir != "" {
		if err := callStringMethod(link.vtbl.SetWorkingDirectory, unsafe.Pointer(link), workDir); err != nil {
			return err
		}
	}

	// 设置启动参数。
	if len(args) > 0 {
		var quoted []string
		for _, arg := range args {
			quoted = append(quoted, syscall.EscapeArg(arg))
		}

		if err := callStringMethod(link.vtbl.SetArguments, unsafe.Pointer(link), strings.Join(quoted, " ")); err != nil {
			return err
		}
	}

	// 获取 IPersistFile 接口。
	var file *persistFile

	hr, _, _ = syscall.SyscallN(
		link.vtbl.QueryInterface,
		uintptr(unsafe.Pointer(link)),
		uintptr(unsafe.Pointer(&iidPersistFile)),
		uintptr(unsafe.Pointer(&file)),
	)
	if err := checkHRESULT("QueryInterface", hr); err != nil {
		return err
	}

	defer syscall.SyscallN(file.vtbl.Release, uintptr(unsafe.Pointer(file)))

	// 保存快捷方式。
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	hr, _, _ = syscall.SyscallN(
		file.vtbl.Save,
		uintptr(unsafe.Pointer(file)),
		uintptr(unsafe.Pointer(p)),
		1,
	)

	return checkHRESULT("IPersistFile.Save", hr)
}
