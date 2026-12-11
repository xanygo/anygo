//go:build darwin

package xprocess

import (
	"fmt"
	"os/exec"
	"syscall"
)

func configure(cmd *exec.Cmd, opts Option) error {
	if opts.KillWithParent {
		return fmt.Errorf("process: KillWithParent on macOS: %w", ErrUnsupported)
	}

	attr := cmd.SysProcAttr
	if attr == nil {
		attr = &syscall.SysProcAttr{}
	}

	if opts.NewProcessGroup {
		attr.Setpgid = true
	}

	cmd.SysProcAttr = attr
	return nil
}

func attachKillWithParent(cmd *exec.Cmd) error {
	return nil
}
