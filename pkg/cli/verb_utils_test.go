package cli

import (
	"strings"
	"testing"
)

// A numeric flag given as the last argument has no value: this must be an
// error, not a panic. A value which doesn't parse must name the flag.
func TestVerbGetNumericArgErrors(t *testing.T) {
	getters := map[string]func(args []string, pargi *int) error{
		"int": func(args []string, pargi *int) error {
			_, err := VerbGetIntArg("head", "-n", args, pargi, len(args))
			return err
		},
		"float": func(args []string, pargi *int) error {
			_, err := VerbGetFloatArg("head", "-n", args, pargi, len(args))
			return err
		},
	}
	for name, getter := range getters {
		// args[argi] is the slot after the flag, where the value should be.
		argi := 2
		err := getter([]string{"head", "-n"}, &argi)
		if err == nil || !strings.Contains(err.Error(), `option "-n" missing argument`) {
			t.Errorf("%s, missing value: got error %v", name, err)
		}

		argi = 2
		err = getter([]string{"head", "-n", "abc"}, &argi)
		if err == nil || !strings.Contains(err.Error(), `flag "-n" argument "abc"`) {
			t.Errorf("%s, bad value: got error %v", name, err)
		}
	}
}
