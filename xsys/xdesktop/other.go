//go:build !windows && !linux && !darwin

package xdesktop

import (
	"errors"

	"github.com/xanygo/anygo/xerror"
)

// 其他情况，如 android，需要通过桥接接口，由应用来注入

var ErrNotRegistered = errors.New("openerFunc not registered")

type OpenKind uint8

const (
	KindAny OpenKind = iota
	KindFile
	KindDir
	KindURL
)

var otherOpener func(kind OpenKind, target string) error

// RegisterOpener 注册原生桌面打开实现。
func RegisterOpener(fn func(kind OpenKind, target string) error) {
	otherOpener = fn
}

func open(target string) error {
	if otherOpener == nil {
		return ErrNotRegistered
	}
	return otherOpener(KindAny, target)
}

func openFile(path string) error {
	if otherOpener == nil {
		return ErrNotRegistered
	}
	return otherOpener(KindFile, path)
}

func openDir(path string) error {
	if otherOpener == nil {
		return ErrNotRegistered
	}
	return otherOpener(KindDir, path)
}

func openURL(url string) error {
	if otherOpener == nil {
		return ErrNotRegistered
	}
	return otherOpener(KindURL, url)
}

func (a Autostart) isEnabled() (bool, error) {
	return false, xerror.ErrUnSupport
}

func (a Autostart) enable() error {
	return xerror.ErrUnSupport
}

func (a Autostart) disable() error {
	return xerror.ErrUnSupport
}
