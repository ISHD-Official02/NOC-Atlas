//go:build windows

package core

import (
	"syscall"
	"unsafe"
)

type processMemoryCountersEx struct {
	Cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
	PrivateUsage               uintptr
}

var (
	kernel32ProcessMemory = syscall.NewLazyDLL("kernel32.dll")
	psapiProcessMemory    = syscall.NewLazyDLL("psapi.dll")
	getCurrentProcess     = kernel32ProcessMemory.NewProc("GetCurrentProcess")
	getProcessMemoryInfo  = psapiProcessMemory.NewProc("GetProcessMemoryInfo")
)

func processMemoryBytes() (privateBytes uint64, workingSetBytes uint64) {
	handle, _, _ := getCurrentProcess.Call()
	var counters processMemoryCountersEx
	counters.Cb = uint32(unsafe.Sizeof(counters))
	ok, _, _ := getProcessMemoryInfo.Call(handle, uintptr(unsafe.Pointer(&counters)), uintptr(counters.Cb))
	if ok == 0 {
		return 0, 0
	}
	return uint64(counters.PrivateUsage), uint64(counters.WorkingSetSize)
}
