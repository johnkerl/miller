package transformers

import (
	"strings"
	"testing"
)

// A flag with no field names must be an error, not a panic.
func TestSortParseCLIMissingArgument(t *testing.T) {
	for _, flag := range []string{"-c", "-f", "-r", "-nf", "-nr", "-t"} {
		args := []string{"sort", flag}
		argi := 0
		_, err := transformerSortParseCLI(&argi, len(args), args, nil, false)
		if err == nil || !strings.Contains(err.Error(), "missing argument") {
			t.Errorf("sort %s: got error %v", flag, err)
		}
	}
}
