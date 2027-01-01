//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

const createNoWindow = 0x08000000

// ping.exe/tracert.exe are console programs: started from a GUI process they
// would open a visible console window for the whole diagnostic.
func hideConsoleWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: createNoWindow}
}
