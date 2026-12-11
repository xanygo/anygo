//go:build linux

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

	if opts.KillWithParent {
		attr.Pdeathsig = syscall.SIGKILL
	}

	if opts.NewProcessGroup {
		attr.Setpgid = true
	}

	cmd.SysProcAttr = attr
	return nil
}

func attachKillWithParent(cmd *exec.Cmd) error {
	// Linux 已经在创建子进程时通过 Pdeathsig 配置。
	return nil
}
