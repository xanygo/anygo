//go:build windows

package xdesktop

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/xanygo/anygo/xsys/internal/win"
	"github.com/xanygo/anygo/xsys/internal/win/registry"
)

func open(target string) error {
	return win.ShellExecuteOpen(target)
}

func openFile(path string) error {
	return win.ShellExecuteOpen(path)
}

func openDir(path string) error {
	return win.ShellExecuteOpen(path)
}

func openURL(url string) error {
	return win.ShellExecuteOpen(url)
}

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`

// windows 的自启动支持两种方案，若是 WorkDir !=""  则采用在 Startup 目录创建链接的方式，否则默认采用注册表的方式
func (a Autostart) isEnabled() (bool, error) {
	if a.WorkDir == "" {
		return a.isRegEnabled()
	}
	return a.isLinkEnabled()
}

// shortcutPath 返回当前用户启动快捷方式的路径。
func (a Autostart) shortcutPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(dir, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", a.Name+".lnk"), nil
}

func (a Autostart) isLinkEnabled() (bool, error) {
	path, err := a.shortcutPath()
	if err != nil {
		return false, err
	}

	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}

	return err == nil, err
}

func (a Autostart) isRegEnabled() (bool, error) {
	return registry.ValueExists(registry.CurrentUser, runKey, a.Name)
}

func (a Autostart) enable() error {
	if a.WorkDir == "" {
		a.linkDisable()
		return a.regEnable()
	}
	return a.linkEnable()
}

// enable 创建启动快捷方式。
func (a Autostart) linkEnable() error {
	path, err := a.shortcutPath()
	if err != nil {
		return err
	}

	exe, err := a.getExe()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	return win.CreateShortcut(path, exe, a.WorkDir, a.Args)
}

func (a Autostart) regEnable() error {
	exe, err := a.getExe()
	if err != nil {
		return err
	}
	parts := make([]string, 0, len(a.Args)+1)
	parts = append(parts, syscall.EscapeArg(exe))

	for _, arg := range a.Args {
		parts = append(parts, syscall.EscapeArg(arg))
	}

	return registry.SetString(registry.CurrentUser, runKey, a.Name, strings.Join(parts, " "))
}

func (a Autostart) disable() error {
	return a.regDisable()
}

func (a Autostart) regDisable() error {
	err := registry.DeleteValue(registry.CurrentUser, runKey, a.Name)

	if registry.IsNotExist(err) {
		return nil
	}
	return err
}

// disable 删除启动快捷方式。
func (a Autostart) linkDisable() error {
	path, err := a.shortcutPath()
	if err != nil {
		return err
	}

	err = os.Remove(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
