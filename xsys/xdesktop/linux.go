//go:build linux && !android

package xdesktop

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runOpen(args ...string) error {
	cmd := exec.Command("xdg-open", args...)
	return cmd.Run()
}

func open(target string) error {
	return runOpen(target)
}

func openFile(path string) error {
	return runOpen(path)
}

func openDir(path string) error {
	return runOpen(path)
}

func openURL(url string) error {
	return runOpen(url)
}

// desktopPath 获取自启动配置文件路径。
func (a Autostart) desktopPath() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}

	return filepath.Join(dir, "autostart", a.Name+".desktop"), nil
}

// isEnabled 判断是否已配置自动启动。
func (a Autostart) isEnabled() (bool, error) {
	path, err := a.desktopPath()
	if err != nil {
		return false, err
	}

	_, err = os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return err == nil, err
}

// enable 启用自动启动。
func (a Autostart) enable() error {
	path, err := a.desktopPath()
	if err != nil {
		return err
	}

	exe, err := a.getExe()
	if err != nil {
		return err
	}

	workDir := a.WorkDir
	if workDir == "" {
		workDir = filepath.Dir(exe)
	}

	workDir, err = filepath.Abs(workDir)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}

	args := make([]string, 0, len(a.Args)+1)
	args = append(args, desktopArg(exe))

	for _, arg := range a.Args {
		args = append(args, desktopArg(arg))
	}

	content := fmt.Sprintf(
		"[Desktop Entry]\n"+
			"Type=Application\n"+
			"Name=%s\n"+
			"Exec=%s\n"+
			"Path=%s\n"+
			"Terminal=false\n"+
			"Hidden=false\n"+
			"X-GNOME-Autostart-enabled=true\n",
		desktopString(a.Name),
		strings.Join(args, " "),
		desktopString(workDir),
	)

	return os.WriteFile(path, []byte(content), 0644)
}

// disable 禁用自动启动。
func (a Autostart) disable() error {
	path, err := a.desktopPath()
	if err != nil {
		return err
	}

	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}

// desktopString 转义 Desktop Entry 字符串。
func desktopString(s string) string {
	return strings.NewReplacer(
		`\`, `\\`,
		"\n", `\n`,
		"\r", `\r`,
		"\t", `\t`,
	).Replace(s)
}

// desktopArg 转义 Exec 命令行参数。
func desktopArg(s string) string {
	s = strings.NewReplacer(
		`\`, `\\`,
		`"`, `\"`,
		"`", "\\`",
		`$`, `\$`,
		`%`, `%%`,
	).Replace(s)

	return `"` + desktopString(s) + `"`
}
