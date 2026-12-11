//go:build linux

package xpower

import (
	"os"
	"os/exec"
)

func executePlatform(opts Options) error {
	var args []string

	switch opts.Action {
	case ActionShutdown:
		args = []string{"poweroff"}

	case ActionRestart:
		args = []string{"reboot"}

	case ActionSleep:
		args = []string{"suspend"}

	case ActionHibernate:
		args = []string{"hibernate"}

	case ActionLock:
		return exec.Command("loginctl", "lock-session").Run()

	case ActionLogout:
		user := os.Getenv("USER")
		if user == "" {
			return ErrUnsupported
		}
		return exec.Command("loginctl", "terminate-user", user).Run()

	default:
		return ErrUnsupported
	}

	if opts.Force {
		return ErrUnsupported
	}

	return exec.Command("systemctl", args...).Run()
}
