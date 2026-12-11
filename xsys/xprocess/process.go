package xprocess

import (
	"errors"
	"os/exec"
)

var ErrUnsupported = errors.New("process: feature not supported")

type Option struct {
	// HideWindow 在 Windows 下隐藏子进程窗口。
	HideWindow bool

	// KillWithParent 父进程退出时终止子进程。
	KillWithParent bool

	// NewProcessGroup 创建独立进程组。
	NewProcessGroup bool
}

// Configure 配置尚未启动的 exec.Cmd。
// 注意：启用 KillWithParent 时，必须使用本包的 Start 启动，
// 不能直接调用 cmd.Start()，因为部分平台需要启动后关联系统资源。
func Configure(cmd *exec.Cmd, opts Option) error {
	if cmd == nil {
		return errors.New("process: nil exec.Cmd")
	}
	return configure(cmd, opts)
}

// Start 配置并启动进程。
//
// KillWithParent 在不同平台通过各自的操作系统机制实现。
// 如果启动后无法完成平台关联，会尝试终止并回收刚启动的子进程。
func Start(cmd *exec.Cmd, opts Option) error {
	if cmd == nil {
		return errors.New("process: nil exec.Cmd")
	}

	if err := configure(cmd, opts); err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	if opts.KillWithParent {
		if err := attachKillWithParent(cmd); err != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			return err
		}
	}

	return nil
}
