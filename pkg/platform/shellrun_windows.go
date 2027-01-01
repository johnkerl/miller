// Wraps 'sh -c foo bar' or 'cmd /c foo bar', nominally for regression-testing.

//go:build windows

package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

// PowerShell or CMD?
//
// * Either PowerShell or CMD is fine for everything except the '...' in inline
//   put/filter statements.
//
// * PowerShell allows fractionally more, e.g. in mlr put '$flag = $x > 10' CMD
//   sees the ">" as a file-redirect (before our main() is ever entered) and
//   PowerShell lets it be operator it is intended to be.
//
// * Neither of them allows multi-line '...' inputs.
//
// * Both of the previous mean that a large number of regression tests need to
//   use mlr -f .../cases/.../0047.mlr .../cases/.../0047.input and PowerShell
//   doesn't help us eliminate this.
//
// * PowerShell has about a 2-second startup time per invocation so if we
//   use it for regression testing, we'd have to move away from one shell
//   invocation per Miller invocation and back to batching lots of Miller
//   statements into a file, doing diff/findstr to check status. That was the
//   case for Miller's original bash/file regtest framework and it was hard to
//   debug.
//
// In conclusion, we stick with CMD because it's faster, and PowerShell while
// more powerful isn't *sufficiently* more powerful to justify the
// batching-complexity to overcome its startup-latency overhead.

func GetShellRunArray(command string) []string {
	if sh := msysShell(); sh != "" {
		return []string{sh, "-c", command}
	}
	cmd := os.Getenv("COMSPEC")
	if cmd == "" {
		cmd = "C:\\Windows\\System32\\cmd.exe"
	}
	return []string{cmd, "/c", command}
}

// GetShellSysProcAttr returns the system-specific process attributes needed to
// run the output of GetShellRunArray, or nil if there are none.
//
// By default Go builds the Windows command line from the argument array, and
// writes each double quote in an argument as \". cmd.exe doesn't undo that, so
// it would see the command
//
//	type \"a b.txt\"
//
// instead of
//
//	type "a b.txt"
//
// So for cmd.exe the command line is written here, with the command as-is. The
// outer double quotes are the ones cmd.exe strips after /c. Other shells, such as
// sh or a COMSPEC of powershell.exe, do undo Go's \", so they keep the default.
func GetShellSysProcAttr(shellRunArray []string) *syscall.SysProcAttr {
	if !strings.EqualFold(filepath.Base(shellRunArray[0]), "cmd.exe") {
		return nil
	}
	return &syscall.SysProcAttr{
		CmdLine: syscall.EscapeArg(shellRunArray[0]) + ` /c "` + shellRunArray[2] + `"`,
	}
}

// ShellIsCmd reports whether GetShellRunArray runs commands through cmd.exe
// rather than a POSIX sh.
func ShellIsCmd() bool {
	return msysShell() == ""
}

// msysShell returns the path to sh when running inside MSYS2, else "".
func msysShell() string {
	if os.Getenv("MSYSTEM") != "" {
		// Running inside MSYS2; sufficiently Unix-like already.
		// But mlr.exe is a native Windows program, which can't resolve the
		// MSYS path "/bin/sh", so look sh up on the PATH instead.
		if sh, err := exec.LookPath("sh"); err == nil {
			return sh
		}
	}
	return ""
}
