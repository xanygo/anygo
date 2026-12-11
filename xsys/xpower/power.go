package xpower

import (
	"context"
	"errors"
	"fmt"
)

type Action string

const (
	ActionShutdown  Action = "shutdown"  // 关机
	ActionRestart   Action = "restart"   // 重启
	ActionSleep     Action = "sleep"     // 睡眠
	ActionHibernate Action = "hibernate" // 休眠
	ActionLock      Action = "lock"      // 锁屏
	ActionLogout    Action = "logout"    // 注销
)

var (
	ErrUnsupported   = errors.New("power action is not supported")
	ErrInvalidAction = errors.New("invalid power action")
)

type Option struct {
	Action Action

	// 尽可能强制执行，具体行为取决于平台。
	Force bool

	// 操作原因，仅用于调用方记录。
	Reason string
}

// Execute 执行电源操作
func Execute(ctx context.Context, opts Option) error {
	if !validAction(opts.Action) {
		return fmt.Errorf("%w: %q", ErrInvalidAction, opts.Action)
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return executePlatform(opts)
}

func validAction(action Action) bool {
	switch action {
	case ActionShutdown, ActionRestart,
		ActionSleep, ActionHibernate,
		ActionLock, ActionLogout:
		return true
	default:
		return false
	}
}

func Shutdown() error {
	return Execute(context.Background(), Option{
		Action: ActionShutdown,
		Force:  true,
	})
}

func Restart() error {
	return Execute(context.Background(), Option{
		Action: ActionRestart,
		Force:  true,
	})
}

func Sleep() error {
	return Execute(context.Background(), Option{
		Action: ActionSleep,
		Force:  true,
	})
}

func Hibernate() error {
	return Execute(context.Background(), Option{
		Action: ActionHibernate,
		Force:  true,
	})
}

func Lock() error {
	return Execute(context.Background(), Option{
		Action: ActionLock,
		Force:  true,
	})
}

func Logout() error {
	return Execute(context.Background(), Option{
		Action: ActionLogout,
		Force:  true,
	})
}
