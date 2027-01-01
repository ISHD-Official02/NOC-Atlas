//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

func acquireSingleInstance() (release func(), acquired bool, err error) {
	name, err := syscall.UTF16PtrFromString("Local\\NOCAtlas_v1.0.0_Stable")
	if err != nil {
		return nil, false, err
	}
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	createMutexW := kernel32.NewProc("CreateMutexW")
	r1, _, callErr := createMutexW.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if r1 == 0 {
		return nil, false, callErr
	}
	h := syscall.Handle(r1)
	if callErr == syscall.Errno(183) { // ERROR_ALREADY_EXISTS
		_ = syscall.CloseHandle(h)
		return nil, false, nil
	}
	return func() { _ = syscall.CloseHandle(h) }, true, nil
}
