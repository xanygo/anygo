//go:build darwin

package xpower

import (
	"fmt"
	"os/exec"
)

func executePlatform(opts Option) error {
	var script string

	switch opts.Action {
	case ActionShutdown:
		script = `tell application "System Events" to shut down`

	case ActionRestart:
		script = `tell application "System Events" to restart`

	case ActionSleep:
		script = `tell application "System Events" to sleep`

	case ActionLock:
		return exec.Command(
			"/System/Library/CoreServices/Menu Extras/User.menu/Contents/Resources/CGSession",
			"-suspend",
		).Run()

	case ActionLogout:
		script = `tell application "System Events" to log out`

	case ActionHibernate:
		return exec.Command("pmset", "sleepnow").Run()

	default:
		return fmt.Errorf("opts=%v, %w", opts, ErrUnsupported)
	}

	return exec.Command("osascript", "-e", script).Run()
}
