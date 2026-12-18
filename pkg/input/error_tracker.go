package input

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
)

// inputErrorTracker coordinates reporting up to maxErrors input parse errors
// before stopping the reader.
//
//   - maxErrors == 0: default Miller behavior (stop on first error; send it on
//     errorChannel for the entrypoint to print and exit 1).
//   - maxErrors > 0: print each error to out (stderr) as it happens and stop
//     once errorCount reaches maxErrors.
//   - maxErrors < 0: print all recoverable errors to out (stderr) without limit.
//
// In multi-error mode (maxErrors != 0), finish() must be called before sending
// the end-of-stream marker so stream.Stream receives cli.ErrErrorsPrinted when
// at least one error occurred.
type inputErrorTracker struct {
	maxErrors   int64
	errorCount  int64
	sentSummary bool
	stopped     bool
	out         io.Writer
}

func newInputErrorTracker(maxErrors int64) *inputErrorTracker {
	return &inputErrorTracker{
		maxErrors: maxErrors,
		out:       os.Stderr,
	}
}

func (t *inputErrorTracker) multiErrorMode() bool {
	return t.maxErrors != 0
}

func (t *inputErrorTracker) shouldStop() bool {
	return t.stopped
}

// report handles a single input error and returns true if the reader should stop.
func (t *inputErrorTracker) report(err error, errorChannel chan<- error) bool {
	if err == nil {
		return false
	}
	if t.maxErrors == 0 {
		t.stopped = true
		errorChannel <- err
		return true
	}

	msg := err.Error()
	if strings.HasPrefix(msg, "mlr") {
		fmt.Fprintf(t.out, "%v\n", msg)
	} else {
		fmt.Fprintf(t.out, "mlr: %v\n", msg)
	}
	t.errorCount++
	if t.maxErrors > 0 && t.errorCount >= t.maxErrors {
		t.stopped = true
		t.sendSummaryError(errorChannel)
		return true
	}
	return false
}

// finish ensures stream.Stream sees cli.ErrErrorsPrinted if any errors were
// printed in multi-error mode before the end-of-stream marker is sent.
func (t *inputErrorTracker) finish(errorChannel chan<- error) {
	if t.maxErrors != 0 && t.errorCount > 0 {
		t.sendSummaryError(errorChannel)
	}
}

func (t *inputErrorTracker) sendSummaryError(errorChannel chan<- error) {
	if t.sentSummary {
		return
	}
	t.sentSummary = true
	select {
	case errorChannel <- cli.ErrErrorsPrinted:
	default:
	}
}
