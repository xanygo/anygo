package xprocess

import (
	"errors"
	"os/exec"
)

var ErrUnsupported = errors.New("process: feature not supported")

type Option struct {
	// HideWindow 控制是否隐藏子进程的控制台窗口。
	//
	// Windows：使用 HideWindow 隐藏控制台窗口。
	// Linux、macOS：忽略此选项
	HideWindow bool

	// KillWithParent 表示父进程退出时，自动终止子进程。
	//
	// Windows：通过 Job Object 和 JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE 实现。
	// Linux：通过 Pdeathsig 设置 SIGKILL，仅作用于直接子进程。
	// macOS：不支持，等同于设置 NewProcessGroup=true
	//
	// 注意：
	//   - 不同操作系统的实现机制和保证程度有所不同。
	//   - 此选项不保证自动终止子进程创建的所有后代进程。
	KillWithParent bool

	// NewProcessGroup 表示是否将子进程创建到独立的进程组中。
	//
	// Windows：使用 CREATE_NEW_PROCESS_GROUP。
	// Linux、macOS：使用 Setpgid。
	//
	// 创建独立进程组本身不会在父进程退出时自动终止该进程组。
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
	if err := Configure(cmd, opts); err != nil {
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
