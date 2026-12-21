//go:build darwin

package xdesktop

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func runOpen(args ...string) error {
	cmd := exec.Command("/usr/bin/open", args...)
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

// agentPath 获取 LaunchAgent 配置文件路径。
func (a Autostart) agentPath() (string, error) {
	if a.Name == "" ||
		strings.ContainsAny(a.Name, `/\`) ||
		a.Name == "." || a.Name == ".." {
		return "", fmt.Errorf("autostart: invalid name %q", a.Name)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, "Library", "LaunchAgents", "local."+a.Name+".plist"), nil
}

// isEnabled 判断是否已配置自动启动。
func (a Autostart) isEnabled() (bool, error) {
	path, err := a.agentPath()
	if err != nil {
		return false, err
	}

	info, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return info.Mode().IsRegular(), nil
}

// enable 启用自动启动。
func (a Autostart) enable() error {
	path, err := a.agentPath()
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

	var buf bytes.Buffer

	buf.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN"
"http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
`)

	// 唯一标识。
	buf.WriteString("<key>Label</key>\n")
	fmt.Fprintf(&buf,
		"<string>%s</string>\n",
		xmlEscape("local."+a.Name),
	)

	// 可执行文件及启动参数。
	buf.WriteString("<key>ProgramArguments</key>\n<array>\n")

	fmt.Fprintf(&buf, "<string>%s</string>\n", xmlEscape(exe))

	for _, arg := range a.Args {
		fmt.Fprintf(&buf, "<string>%s</string>\n", xmlEscape(arg))
	}

	buf.WriteString("</array>\n")

	// 工作目录。
	buf.WriteString("<key>WorkingDirectory</key>\n")
	fmt.Fprintf(&buf, "<string>%s</string>\n", xmlEscape(workDir))

	// 用户登录后启动一次。
	buf.WriteString(`<key>RunAtLoad</key>
<true/>
<key>KeepAlive</key>
<false/>
</dict>
</plist>
`)

	return os.WriteFile(path, buf.Bytes(), 0644)
}

// disable 禁用自动启动。
func (a Autostart) disable() error {
	path, err := a.agentPath()
	if err != nil {
		return err
	}

	err = os.Remove(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	return err
}

// xmlEscape 转义 XML 字符串。
func xmlEscape(s string) string {
	var buf bytes.Buffer
	_ = xml.EscapeText(&buf, []byte(s))
	return buf.String()
}
