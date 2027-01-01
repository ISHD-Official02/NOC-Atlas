//go:build windows

package core

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var procGetSystemDirectory = syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW")

// SystemTool returns the full System32 path of a Windows command, so that a file
// with the same name placed earlier in PATH is never executed in its place.
func SystemTool(name string) string {
	buf := make([]uint16, 32768)
	n, _, _ := procGetSystemDirectory.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || int(n) >= len(buf) {
		return name
	}
	path := filepath.Join(syscall.UTF16ToString(buf[:n]), name+".exe")
	if _, err := os.Stat(path); err != nil {
		return name
	}
	return path
}
