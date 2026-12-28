package userpath

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var installerAdvapi = syscall.NewLazyDLL("advapi32.dll")
var installerRegSetValue = installerAdvapi.NewProc("RegSetValueExW")
var installerBroadcast = syscall.NewLazyDLL("user32.dll").NewProc("SendMessageTimeoutW")

// Add updates the current user's PATH after explicit user consent.
func Add(dir string) (bool, string, error) {
	if !filepath.IsAbs(dir) || strings.ContainsAny(dir, ";%\"<>|?*\x00\r\n") {
		return false, "", errors.New("PATH directory must be an absolute Windows path without reserved characters")
	}
	for _, c := range dir {
		if c < 32 {
			return false, "", errors.New("PATH directory contains control characters")
		}
	}
	volume := filepath.VolumeName(dir)
	if strings.Contains(strings.TrimPrefix(dir, volume), ":") {
		return false, "", errors.New("invalid Windows PATH directory")
	}
	changed, err := installerUpdateRegistryPath(syscall.HKEY_CURRENT_USER, `Environment`, dir)
	if err != nil || !changed {
		return changed, "", err
	}
	setting, _ := syscall.UTF16PtrFromString("Environment")
	var result uintptr
	r, _, _ := installerBroadcast.Call(0xffff, 0x001a, 0, uintptr(unsafe.Pointer(setting)), 2, 2000, uintptr(unsafe.Pointer(&result)))
	if r == 0 {
		return true, "PATH was saved, but Windows did not confirm the environment change notification. Restart applications to pick it up.", nil
	}
	return true, "", nil
}

// keyPath is injectable for native tests; production always uses HKCU\\Environment.
func installerUpdateRegistryPath(root syscall.Handle, keyPath, dir string) (bool, error) {
	sub, err := syscall.UTF16PtrFromString(keyPath)
	if err != nil {
		return false, err
	}
	var key syscall.Handle
	if err = syscall.RegOpenKeyEx(root, sub, 0, syscall.KEY_QUERY_VALUE|syscall.KEY_SET_VALUE, &key); err != nil {
		if err != syscall.ERROR_FILE_NOT_FOUND {
			return false, fmt.Errorf("open user environment: %w", err)
		}
		create := installerAdvapi.NewProc("RegCreateKeyExW")
		status, _, _ := create.Call(uintptr(root), uintptr(unsafe.Pointer(sub)), 0, 0, 0, syscall.KEY_QUERY_VALUE|syscall.KEY_SET_VALUE, 0, uintptr(unsafe.Pointer(&key)), 0)
		if status != 0 {
			return false, fmt.Errorf("create user environment: %w", syscall.Errno(status))
		}
	}
	defer syscall.RegCloseKey(key)
	name, _ := syscall.UTF16PtrFromString("Path")
	var typ, size uint32
	err = syscall.RegQueryValueEx(key, name, nil, &typ, nil, &size)
	if err == syscall.ERROR_FILE_NOT_FOUND {
		typ, size, err = 2, 0, nil
	}
	if err != nil {
		return false, fmt.Errorf("read user PATH: %w", err)
	}
	if typ != 1 && typ != 2 {
		return false, fmt.Errorf("unsupported user PATH registry type %d", typ)
	}
	if size > 65536 || size%2 != 0 {
		return false, errors.New("invalid user PATH registry size")
	}
	data := make([]uint16, size/2+1)
	if size > 0 {
		err = syscall.RegQueryValueEx(key, name, nil, &typ, (*byte)(unsafe.Pointer(&data[0])), &size)
		if err != nil {
			return false, fmt.Errorf("read user PATH: %w", err)
		}
		if (typ != 1 && typ != 2) || size%2 != 0 || int(size/2) >= len(data) {
			return false, errors.New("user PATH changed while reading")
		}
	}
	units := data[:size/2]
	if len(units) > 0 && units[len(units)-1] == 0 {
		units = units[:len(units)-1]
	}
	for i := 0; i < len(units); i++ {
		c := units[i]
		if c == 0 {
			return false, errors.New("user PATH contains embedded NUL")
		}
		if c >= 0xd800 && c <= 0xdbff {
			if i+1 >= len(units) || units[i+1] < 0xdc00 || units[i+1] > 0xdfff {
				return false, errors.New("user PATH contains invalid UTF-16")
			}
			i++
		} else if c >= 0xdc00 && c <= 0xdfff {
			return false, errors.New("user PATH contains invalid UTF-16")
		}
	}
	existing := string(utf16.Decode(units))
	value, changed := installerWindowsPathValue(existing, dir)
	if !changed {
		return false, nil
	}
	wide, err := syscall.UTF16FromString(value)
	if err != nil {
		return false, err
	}
	if len(wide) > 32767 {
		return false, errors.New("user PATH exceeds Windows limit")
	}
	status, _, _ := installerRegSetValue.Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, uintptr(typ), uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)*2))
	if status != 0 {
		return false, fmt.Errorf("write user PATH: %w", syscall.Errno(status))
	}
	return true, nil
}
