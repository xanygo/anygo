package xsys

import "runtime"

const (
	OSAIX       = "aix"
	OSAndroid   = "android"
	OSDarwin    = "darwin"
	OSDragonfly = "dragonfly"
	OSFreeBSD   = "freebsd"
	OSHurd      = "hurd"
	OSIllumos   = "illumos"
	OSIOS       = "ios"
	OSJS        = "js"
	OSLinux     = "linux"
	OSNacl      = "nacl"
	OSNetBSD    = "netbsd"
	OSOpenBSD   = "openbsd"
	OSPlan9     = "plan9"
	OSSolaris   = "solaris"
	OSWasip1    = "wasip1"
	OSWindows   = "windows"
	OSZOS       = "zos"
)

func IsAIX() bool {
	return runtime.GOOS == OSAIX
}

func IsAndroid() bool {
	return runtime.GOOS == OSAndroid
}

func IsDarwin() bool {
	return runtime.GOOS == OSDarwin
}

func IsDragonfly() bool {
	return runtime.GOOS == OSDragonfly
}

func IsFreeBSD() bool {
	return runtime.GOOS == OSFreeBSD
}

func IsHurd() bool {
	return runtime.GOOS == OSHurd
}

func IsIllumos() bool {
	return runtime.GOOS == OSIllumos
}

func IsIOS() bool {
	return runtime.GOOS == OSIOS
}

func IsJS() bool {
	return runtime.GOOS == OSJS
}

func IsLinux() bool {
	return runtime.GOOS == OSLinux
}

func IsNacl() bool {
	return runtime.GOOS == OSNacl
}

func IsNetBSD() bool {
	return runtime.GOOS == OSNetBSD
}

func IsOpenBSD() bool {
	return runtime.GOOS == OSOpenBSD
}

func IsPlan9() bool {
	return runtime.GOOS == OSPlan9
}

func IsSolaris() bool {
	return runtime.GOOS == OSSolaris
}

func IsWasip1() bool {
	return runtime.GOOS == OSWasip1
}

func IsWindows() bool {
	return runtime.GOOS == OSWindows
}

func IsZOS() bool {
	return runtime.GOOS == OSZOS
}

// IsUnix 判断是否为 Unix 系操作系统
func IsUnix() bool {
	switch runtime.GOOS {
	case OSAIX, OSDarwin, OSDragonfly, OSFreeBSD,
		OSHurd, OSIllumos, OSLinux, OSNetBSD,
		OSOpenBSD, OSSolaris:
		return true
	default:
		return false
	}
}

// IsBSD 判断是否为 BSD 系操作系统
func IsBSD() bool {
	switch runtime.GOOS {
	case OSDragonfly, OSFreeBSD, OSNetBSD, OSOpenBSD:
		return true
	default:
		return false
	}
}

// IsMobile 判断是否为移动操作系统
func IsMobile() bool {
	switch runtime.GOOS {
	case OSAndroid, OSIOS:
		return true
	default:
		return false
	}
}
