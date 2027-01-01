//go:build windows

package main

import (
	"os/exec"

	"nocmaterialpro.local/suite/internal/core"
)

func openBrowser(url string) error {
	return exec.Command(core.SystemTool("rundll32"), "url.dll,FileProtocolHandler", url).Start()
}
