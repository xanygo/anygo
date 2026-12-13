//go:build darwin

package xdesktop

import (
	"os/exec"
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
