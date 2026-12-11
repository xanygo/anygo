//go:build !windows && !linux && !darwin

package xprocess

import "os/exec"

func configure(cmd *exec.Cmd, opts Option) error {
	return ErrUnsupported
}

func attachKillWithParent(cmd *exec.Cmd) error {
	return ErrUnsupported
}
