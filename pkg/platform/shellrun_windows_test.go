package platform

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Under Git Bash or MSYS2 the shell must be runnable by a native Windows
// program, for system() and exec.Command as well as for os.StartProcess
// (used for --prepipe and piped redirects), which needs an absolute path.
func TestGetShellRunArrayUnderMSYS(t *testing.T) {
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is not on the PATH")
	}
	t.Setenv("MSYSTEM", "MINGW64")

	shellRunArray := GetShellRunArray("echo hello")
	output, err := exec.Command(shellRunArray[0], shellRunArray[1:]...).Output()
	if err != nil {
		t.Fatalf("running %q: %v", shellRunArray, err)
	}
	if strings.TrimSpace(string(output)) != "hello" {
		t.Fatalf("expected \"hello\", got %q", output)
	}
	if !filepath.IsAbs(shellRunArray[0]) {
		t.Fatalf("expected an absolute path to the shell, got %q", shellRunArray[0])
	}
}

// Double quotes in a command must reach cmd.exe as they are.
func TestGetShellSysProcAttrQuotes(t *testing.T) {
	t.Setenv("MSYSTEM", "")

	dir := filepath.Join(t.TempDir(), "with space")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	text := filepath.Join(dir, "a b.txt")
	if err := os.WriteFile(text, []byte("hello\r\n"), 0644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(dir, "show args.bat")
	if err := os.WriteFile(script, []byte("@echo [%1] [%2]\r\n"), 0644); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		command  string
		expected string
	}{
		{`echo hello`, `hello`},
		{`echo "a b"`, `"a b"`},
		{`type "` + text + `"`, `hello`},
		{`type "` + text + `" | findstr "hello"`, `hello`},
		{`"` + script + `" "c d" e`, `["c d"] [e]`},
		// cmd.exe accepts this without quotes, as long as there are no arguments.
		{script, `[] []`},
	}
	for _, c := range cases {
		shellRunArray := GetShellRunArray(c.command)
		cmd := exec.Command(shellRunArray[0], shellRunArray[1:]...)
		cmd.SysProcAttr = GetShellSysProcAttr(shellRunArray)
		output, err := cmd.Output()
		if err != nil {
			t.Errorf("running %q: %v", c.command, err)
		}
		if actual := strings.TrimSpace(string(output)); actual != c.expected {
			t.Errorf("running %q: expected %q, got %q", c.command, c.expected, actual)
		}
	}
}

// Shells other than cmd.exe parse the command line that Go builds by default.
func TestGetShellSysProcAttrOtherShell(t *testing.T) {
	t.Setenv("MSYSTEM", "")
	t.Setenv("COMSPEC", `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`)
	if attr := GetShellSysProcAttr(GetShellRunArray(`echo "a b"`)); attr != nil {
		t.Errorf("expected nil, got command line %q", attr.CmdLine)
	}
}
