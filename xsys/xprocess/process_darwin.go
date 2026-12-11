//go:build darwin

package xprocess

import (
	"os/exec"
	"syscall"
)

func configure(cmd *exec.Cmd, opts Option) error {
	attr := cmd.SysProcAttr
	if attr == nil {
		attr = &syscall.SysProcAttr{}
	}

	if opts.NewProcessGroup || opts.KillWithParent {
		attr.Setpgid = true
	}

	cmd.SysProcAttr = attr
	return nil
}

func attachKillWithParent(cmd *exec.Cmd) error {
	return nil
}
