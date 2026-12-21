//go:build windows

package xpower

import (
	"fmt"
	"os/exec"
	"syscall"
)

func executePlatform(opts Option) error {
	var args []string

	switch opts.Action {
	case ActionShutdown:
		args = []string{"/s", "/t", "0"}

	case ActionRestart:
		args = []string{"/r", "/t", "0"}

	case ActionHibernate:
		args = []string{"/h"}

	case ActionLogout:
		args = []string{"/l"}

	case ActionSleep:
		return sleepWindows()

	case ActionLock:
		return newCmd(
			"rundll32.exe",
			"user32.dll,LockWorkStation",
		).Run()

	default:
		return fmt.Errorf("opts=%v, %w", opts, ErrUnsupported)
	}

	if opts.Force && (opts.Action == ActionShutdown ||
		opts.Action == ActionRestart) {
		args = append(args, "/f")
	}

	return newCmd("shutdown.exe", args...).Run()
}

func newCmd(name string, args ...string) *exec.Cmd {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{
		HideWindow: true,
	}
	return c
}

func sleepWindows() error {
	return newCmd(
		"rundll32.exe",
		"powrprof.dll,SetSuspendState",
		"0,1,0",
	).Run()
}
