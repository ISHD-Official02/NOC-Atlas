//go:build !windows && !linux

package main

func acquireDataDirLock(string) (release func(), free bool) { return func() {}, true }
