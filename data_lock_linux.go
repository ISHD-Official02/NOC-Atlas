//go:build linux

package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

func acquireDataDirLock(dataDir string) (release func(), free bool) {
	noop := func() {}
	f, err := os.OpenFile(filepath.Join(dataDir, ".noc_atlas.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return noop, true
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return noop, !errors.Is(err, syscall.EWOULDBLOCK)
	}
	return func() { _ = f.Close() }, true
}
