package userpath

import (
	"fmt"
	"path/filepath"
	"syscall"
	"testing"
	"unsafe"
)

func TestInstallerUserRegistryIsolated(t *testing.T) {
	root := syscall.Handle(syscall.HKEY_CURRENT_USER)
	subkey := `Software\MagnoliaInstallerTests\` + filepath.Base(t.TempDir())
	sub, _ := syscall.UTF16PtrFromString(subkey)
	var key syscall.Handle
	create := installerAdvapi.NewProc("RegCreateKeyExW")
	status, _, _ := create.Call(uintptr(root), uintptr(unsafe.Pointer(sub)), 0, 0, 0, syscall.KEY_QUERY_VALUE|syscall.KEY_SET_VALUE, 0, uintptr(unsafe.Pointer(&key)), 0)
	if status != 0 {
		t.Fatalf("create test key: %v", syscall.Errno(status))
	}
	defer func() {
		syscall.RegCloseKey(key)
		installerAdvapi.NewProc("RegDeleteTreeW").Call(uintptr(root), uintptr(unsafe.Pointer(sub)))
	}()
	name, _ := syscall.UTF16PtrFromString("Path")
	set := func(typ uint32, value string) {
		wide, err := syscall.UTF16FromString(value)
		if err != nil {
			t.Fatal(err)
		}
		r, _, _ := installerRegSetValue.Call(uintptr(key), uintptr(unsafe.Pointer(name)), 0, uintptr(typ), uintptr(unsafe.Pointer(&wide[0])), uintptr(len(wide)*2))
		if r != 0 {
			t.Fatalf("set: %v", syscall.Errno(r))
		}
	}
	get := func() (uint32, string) {
		var typ, size uint32
		if err := syscall.RegQueryValueEx(key, name, nil, &typ, nil, &size); err != nil {
			t.Fatal(err)
		}
		data := make([]uint16, size/2+1)
		if err := syscall.RegQueryValueEx(key, name, nil, &typ, (*byte)(unsafe.Pointer(&data[0])), &size); err != nil {
			t.Fatal(err)
		}
		return typ, syscall.UTF16ToString(data)
	}
	for _, typ := range []uint32{1, 2} {
		t.Run(fmt.Sprint(typ), func(t *testing.T) {
			set(typ, `%USERPROFILE%\bin;C:\Existing`)
			changed, err := installerUpdateRegistryPath(root, subkey, `D:\Apps\東京`)
			if err != nil || !changed {
				t.Fatalf("update: %v", err)
			}
			gotType, got := get()
			if gotType != typ || got != `%USERPROFILE%\bin;C:\Existing;D:\Apps\東京` {
				t.Fatalf("type %v value %q", gotType, got)
			}
			changed, err = installerUpdateRegistryPath(root, subkey, `d:/apps/東京/`)
			if err != nil || changed {
				t.Fatalf("duplicate: %v %v", changed, err)
			}
		})
	}
	if r, _, _ := installerAdvapi.NewProc("RegDeleteValueW").Call(uintptr(key), uintptr(unsafe.Pointer(name))); r != 0 {
		t.Fatalf("delete: %v", syscall.Errno(r))
	}
	if changed, err := installerUpdateRegistryPath(root, subkey, `C:\New`); err != nil || !changed {
		t.Fatalf("missing PATH: %v %v", changed, err)
	}
	if typ, value := get(); typ != 2 || value != `C:\New` {
		t.Fatalf("new PATH type %d, value %q", typ, value)
	}
	set(4, "invalid")
	if _, err := installerUpdateRegistryPath(root, subkey, `C:\X`); err == nil {
		t.Fatal("unsupported type accepted")
	}
}
