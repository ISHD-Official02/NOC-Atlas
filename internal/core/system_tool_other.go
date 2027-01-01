//go:build !windows

package core

// SystemTool returns the command name: outside Windows the PATH is used.
func SystemTool(name string) string { return name }
