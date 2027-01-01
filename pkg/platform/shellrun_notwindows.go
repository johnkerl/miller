// Wraps 'sh -c foo bar' or 'cmd /c foo bar', nominally for regression-testing.

//go:build !windows

package platform

import (
	"syscall"
)

func GetShellRunArray(command string) []string {
	return []string{"/bin/sh", "-c", command}
}

// GetShellSysProcAttr returns the system-specific process attributes needed to
// run the output of GetShellRunArray, or nil if there are none.
func GetShellSysProcAttr(shellRunArray []string) *syscall.SysProcAttr {
	return nil
}

// ShellIsCmd reports whether GetShellRunArray runs commands through cmd.exe
// rather than a POSIX sh.
func ShellIsCmd() bool {
	return false
}
