//go:build !windows && !linux && !darwin

package xprocess

import (
	"os/exec"

	"github.com/xanygo/anygo/xerror"
)

func configure(cmd *exec.Cmd, opts Option) error {
	return xerror.ErrNotSupported
}

func attachKillWithParent(cmd *exec.Cmd) error {
	return xerror.ErrNotSupported
}
