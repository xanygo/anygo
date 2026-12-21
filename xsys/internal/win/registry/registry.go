//go:build windows

package registry

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

type RootKey = syscall.Handle

const (
	ClassesRoot  RootKey = syscall.HKEY_CLASSES_ROOT
	CurrentUser  RootKey = syscall.HKEY_CURRENT_USER
	LocalMachine RootKey = syscall.HKEY_LOCAL_MACHINE
	Users        RootKey = syscall.HKEY_USERS
)

var (
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	regCreateKeyEx = advapi32.NewProc("RegCreateKeyExW")
	regSetValueEx  = advapi32.NewProc("RegSetValueExW")
	regDeleteValue = advapi32.NewProc("RegDeleteValueW")
	regQueryValue  = advapi32.NewProc("RegQueryValueExW")
	regDeleteKey   = advapi32.NewProc("RegDeleteKeyW")
)

// IsNotExist 判断注册表项或值是否不存在。
func IsNotExist(err error) bool {
	return errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) || errors.Is(err, syscall.ERROR_PATH_NOT_FOUND)
}

// openKey 打开注册表项。
func openKey(root RootKey, path string, access uint32) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	var key syscall.Handle
	err = syscall.RegOpenKeyEx(root, p, 0, access, &key)
	return key, err
}

// createKey 创建或打开注册表项。
func createKey(root RootKey, path string, access uint32) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}

	var key syscall.Handle

	r, _, _ := regCreateKeyEx.Call(
		uintptr(root),
		uintptr(unsafe.Pointer(p)),
		0,
		0,
		0,
		uintptr(access),
		0,
		uintptr(unsafe.Pointer(&key)),
		0,
	)

	if r != 0 {
		return 0, syscall.Errno(r)
	}

	return key, nil
}

// setValue 设置注册表值。
func setValue(
	root RootKey,
	path, name string,
	valueType uint32,
	data []byte,
) error {
	key, err := createKey(root, path, syscall.KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)

	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}

	var ptr unsafe.Pointer
	if len(data) > 0 {
		ptr = unsafe.Pointer(&data[0])
	}

	r, _, _ := regSetValueEx.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(p)),
		0,
		uintptr(valueType),
		uintptr(ptr),
		uintptr(len(data)),
	)

	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

// getValue 读取注册表值。
func getValue(root RootKey, path, name string) ([]byte, uint32, error) {
	key, err := openKey(root, path, syscall.KEY_QUERY_VALUE)
	if err != nil {
		return nil, 0, err
	}
	defer syscall.RegCloseKey(key)

	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return nil, 0, err
	}

	var size, valueType uint32

	r, _, _ := regQueryValue.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(p)),
		0,
		uintptr(unsafe.Pointer(&valueType)),
		0,
		uintptr(unsafe.Pointer(&size)),
	)

	if r != 0 {
		return nil, 0, syscall.Errno(r)
	}

	for {
		buf := make([]byte, size)
		var ptr unsafe.Pointer
		if len(buf) > 0 {
			ptr = unsafe.Pointer(&buf[0])
		}

		r, _, _ = regQueryValue.Call(
			uintptr(key),
			uintptr(unsafe.Pointer(p)),
			0,
			uintptr(unsafe.Pointer(&valueType)),
			uintptr(ptr),
			uintptr(unsafe.Pointer(&size)),
		)

		if r == uintptr(syscall.ERROR_MORE_DATA) {
			continue
		}
		if r != 0 {
			return nil, 0, syscall.Errno(r)
		}

		return buf[:size], valueType, nil
	}
}

// SetString 设置字符串值（REG_SZ）。
func SetString(root RootKey, path, name, value string) error {
	u16, err := syscall.UTF16FromString(value)
	if err != nil {
		return err
	}

	data := make([]byte, len(u16)*2)
	for i, v := range u16 {
		data[i*2] = byte(v)
		data[i*2+1] = byte(v >> 8)
	}

	return setValue(root, path, name, syscall.REG_SZ, data)
}

// GetString 获取字符串值。
func GetString(root RootKey, path, name string) (string, error) {
	data, typ, err := getValue(root, path, name)
	if err != nil {
		return "", err
	}

	if typ != syscall.REG_SZ && typ != syscall.REG_EXPAND_SZ {
		return "", fmt.Errorf("registry: unexpected type %d", typ)
	}
	if len(data)%2 != 0 {
		return "", errors.New("registry: invalid UTF-16 data")
	}

	u16 := make([]uint16, len(data)/2)
	for i := range u16 {
		u16[i] = uint16(data[i*2]) | uint16(data[i*2+1])<<8
	}

	return syscall.UTF16ToString(u16), nil
}

// SetDWORD 设置 32 位整数值。
func SetDWORD(root RootKey, path, name string, value uint32) error {
	data := []byte{
		byte(value),
		byte(value >> 8),
		byte(value >> 16),
		byte(value >> 24),
	}
	return setValue(root, path, name, syscall.REG_DWORD, data)
}

// GetDWORD 获取 32 位整数值。
func GetDWORD(root RootKey, path, name string) (uint32, error) {
	data, typ, err := getValue(root, path, name)
	if err != nil {
		return 0, err
	}
	if typ != syscall.REG_DWORD || len(data) != 4 {
		return 0, errors.New("registry: invalid DWORD value")
	}

	return uint32(data[0]) |
		uint32(data[1])<<8 |
		uint32(data[2])<<16 |
		uint32(data[3])<<24, nil
}

// DeleteValue 删除注册表值。
func DeleteValue(root RootKey, path, name string) error {
	key, err := openKey(root, path, syscall.KEY_SET_VALUE)
	if err != nil {
		return err
	}
	defer syscall.RegCloseKey(key)

	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}

	r, _, _ := regDeleteValue.Call(
		uintptr(key),
		uintptr(unsafe.Pointer(p)),
	)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}

// ValueExists 判断注册表值是否存在。
func ValueExists(root RootKey, path, name string) (bool, error) {
	_, _, err := getValue(root, path, name)
	if IsNotExist(err) {
		return false, nil
	}
	return err == nil, err
}

// KeyExists 判断注册表项是否存在。
func KeyExists(root RootKey, path string) (bool, error) {
	key, err := openKey(root, path, syscall.KEY_READ)
	if IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	syscall.RegCloseKey(key)
	return true, nil
}

// DeleteKey 删除注册表项，不递归删除子项。
func DeleteKey(root RootKey, path string) error {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	r, _, _ := regDeleteKey.Call(
		uintptr(root),
		uintptr(unsafe.Pointer(p)),
	)
	if r != 0 {
		return syscall.Errno(r)
	}
	return nil
}
