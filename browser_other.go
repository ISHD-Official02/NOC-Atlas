//go:build !windows

package main

import "os/exec"

func openBrowser(url string) error {
	if err := exec.Command("xdg-open", url).Start(); err == nil {
		return nil
	}
	if err := exec.Command("open", url).Start(); err == nil {
		return nil
	}
	return nil
}
