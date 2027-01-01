//go:build !windows

package core

import "runtime"

func processMemoryBytes() (privateBytes uint64, workingSetBytes uint64) {
	var mem runtime.MemStats
	runtime.ReadMemStats(&mem)
	return mem.Sys, mem.HeapInuse
}
