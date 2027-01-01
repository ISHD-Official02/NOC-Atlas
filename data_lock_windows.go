//go:build windows

package main

import (
	"errors"
	"path/filepath"
	"syscall"
	"time"
)

const errorSharingViolation = syscall.Errno(32)

// acquireDataDirLock opens a lock file without sharing. Windows releases it when
// the process ends, even after a crash, so no stale lock can remain. Only a
// persistent sharing violation means "in use": antivirus scans last less, and
// any other error must never prevent the program from starting.
func acquireDataDirLock(dataDir string) (release func(), free bool) {
	noop := func() {}
	name, err := syscall.UTF16PtrFromString(filepath.Join(dataDir, ".noc_atlas.lock"))
	if err != nil {
		return noop, true
	}
	for attempt := 0; attempt < 15; attempt++ {
		h, err := syscall.CreateFile(name, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_HIDDEN, 0)
		if err == nil {
			return func() { _ = syscall.CloseHandle(h) }, true
		}
		if !errors.Is(err, errorSharingViolation) {
			return noop, true
		}
		time.Sleep(200 * time.Millisecond)
	}
	return noop, false
}
