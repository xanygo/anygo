package xdesktop

import "errors"

var ErrNotSupported = errors.New("desktop: operation not supported")

var ErrEmptyTarget = errors.New("desktop: empty target")

// Open 使用系统默认关联程序打开文件、目录或 URL。
func Open(target string) error {
	if target == "" {
		return ErrEmptyTarget
	}
	return open(target)
}

// OpenFile 使用系统默认关联程序打开文件。
func OpenFile(path string) error {
	if path == "" {
		return ErrEmptyTarget
	}
	return openFile(path)
}

// OpenDir 使用系统文件管理器打开目录。
func OpenDir(path string) error {
	if path == "" {
		return ErrEmptyTarget
	}
	return openDir(path)
}

// OpenURL 使用系统默认浏览器打开 URL。
func OpenURL(url string) error {
	if url == "" {
		return ErrEmptyTarget
	}
	return openURL(url)
}
