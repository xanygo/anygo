//go:build linux

package xpower

import (
	"fmt"
	"os"
	"os/exec"
)

func executePlatform(opts Option) error {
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
			return fmt.Errorf("%w, env.USER is empty", ErrUnsupported)
		}
		return exec.Command("loginctl", "terminate-user", user).Run()

	default:
		return fmt.Errorf("opts=%v, %w", opts, ErrUnsupported)
	}

	return exec.Command("systemctl", args...).Run()
}
