// TODO

package regtest

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/lib"
)

const defaultPath = "./test/cases"

func regTestUsage(verbName string, o *os.File) {
	fmt.Fprintf(o, "Usage: mlr %s [options] [one or more directories/files]\n", verbName)
	fmt.Fprintf(o, "If no directories/files are specified, the directory %s is used by default.\n", defaultPath)
	fmt.Fprintf(o, "Recursively walks the directory/ies looking for foo.cmd files having Miller command-lines,\n")
	fmt.Fprintf(o, "with foo.expout and foo.experr files having expected stdout and stderr, respectively.\n")
	fmt.Fprintf(o, "If foo.should-fail exists and is a file, the command is expected to exit non-zero back to\n")
	fmt.Fprintf(o, "the shell.\n")
	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "Options:\n")
	fmt.Fprintf(o, "[none] Print directory-level pass/fails, and overall pass/fail.\n")
	fmt.Fprintf(o, "-m {...} Specify name of Miller executable to use.\n")
	fmt.Fprintf(o, "-c       Shorthand for -m ../c/mlr.\n")
	fmt.Fprintf(o, "-p       Create the .expout and .experr files, rather than checking them.\n")
	fmt.Fprintf(o, "-v       Also include pass/fail at command-file level.\n")
	fmt.Fprintf(o, "-vv      Also include pass/fail reasons for each command-file.\n")
	fmt.Fprintf(o, "-vvv     Also include full stdout/stderr/exit-code for each command-file.\n")
	fmt.Fprintf(o, "-j       Just show the Miller command-line, put/filter script if any, and output.\n")
	fmt.Fprintf(o, "-s {n}   After running tests, re-run first n failed .cmd files with verbosity level 3.\n")
	fmt.Fprintf(o, "-S       After running tests, re-run all failed .cmd files with verbosity level 3.\n")
}

// Here the args are the full Miller command line: "mlr regtest --foo bar".
func RegTestMain(args []string) int {

	exeName := os.Args[0]
	verbName := args[0]
	argc := len(args)
	argi := 1
	verbosityLevel := 0
	doPopulate := false
	plainMode := false
	firstNFailsToShow := 0

	for argi < argc /* variable increment: 1 or 2 depending on flag */ {
		arg := args[argi]

		if !strings.HasPrefix(arg, "-") {
			break // No more flag options to process
		}
		argi++

		switch arg {
		case "-h", "--help":
			regTestUsage(verbName, os.Stdout)
			return 0

		case "-m":
			if argi >= argc {
				regTestUsage(verbName, os.Stderr)
				return 1
			}
			exeName = args[argi]
			argi++

		case "-s":
			if argi >= argc {
				regTestUsage(verbName, os.Stderr)
				return 1
			}
			temp, err := strconv.Atoi(args[argi])
			if err != nil {
				regTestUsage(verbName, os.Stderr)
				return 1
			}
			firstNFailsToShow = temp
			argi++

		case "-S":
			firstNFailsToShow = 1000000000

		case "-p":
			doPopulate = true

		case "-v":
			verbosityLevel++

		case "-j":
			plainMode = true

		default:
			regTestUsage(verbName, os.Stderr)
			return 1
		}
	}

	// Each case's cmd file is run through the shell (bash -c or cmd /c), and
	// outputs are compared using an external diff, so regtest is a shell-out
	// like system/exec, piped redirects and --prepipe. Under --no-shell /
	// MLR_NO_SHELL it would otherwise let a command line run arbitrary
	// commands, e.g. by writing a file named cmd with a DSL print redirect and
	// then pointing regtest at it.
	if !lib.ShellOutEnabled() {
		fmt.Fprintf(os.Stderr, "mlr %s: disabled by --no-shell / MLR_NO_SHELL\n", verbName)
		return 1
	}

	casePaths := args[argi:]
	if len(casePaths) == 0 {
		casePaths = []string{defaultPath}
	}

	regtester := NewRegTester(
		exeName,
		doPopulate,
		verbosityLevel,
		plainMode,
		firstNFailsToShow,
	)

	ok, err := regtester.Execute(casePaths)
	if err != nil {
		fmt.Fprintf(os.Stderr, "mlr %s: %v\n", verbName, err)
		return 1
	}

	if !ok {
		return 1
	}

	return 0
}
