package xdesktop

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Autostart struct {
	// Name 应用名称，必填
	Name string

	// WorkDir 工作目录，可选
	// 在 windows 上，为空时，会采用注册表方案，否则会采用在 Setup 目录创建链接的方案
	WorkDir string

	// Exe 二进制的路径，可选，若为空，则会尝试自动获取当前程序的地址
	Exe string

	// Args 启动参数，可选
	Args []string
}

func (a Autostart) checkName() error {
	if a.Name == "" || strings.ContainsAny(a.Name, `/\`) || a.Name == "." || a.Name == ".." {
		return fmt.Errorf("invalid name %q", a.Name)
	}
	return nil
}

// IsEnabled 判断当前是否已设置自启动
func (a Autostart) IsEnabled() (bool, error) {
	if err := a.checkName(); err != nil {
		return false, err
	}
	return a.isEnabled()
}

// Enable 设置自启动
func (a Autostart) Enable() error {
	if err := a.checkName(); err != nil {
		return err
	}
	return a.enable()
}

// Disable 删除自启动
func (a Autostart) Disable() error {
	if err := a.checkName(); err != nil {
		return err
	}
	return a.disable()
}

func (a Autostart) getExe() (string, error) {
	if a.Exe != "" {
		return filepath.Abs(a.Exe)
	}
	return os.Executable()
}
