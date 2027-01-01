package climain

import "testing"

// An empty argument, e.g. from `mlr cat "$unset"`, must not panic the parser.
func TestParseCommandLineEmptyArgument(t *testing.T) {
	_, _, _, dataFileNames, err := parseCommandLinePassOne([]string{"mlr", "cat", ""})
	if err != nil {
		t.Fatalf("empty file name: got error %v", err)
	}
	if len(dataFileNames) != 1 || dataFileNames[0] != "" {
		t.Errorf("empty file name: got data file names %q", dataFileNames)
	}

	// In verb position it is an unknown verb.
	if _, _, _, _, err := parseCommandLinePassOne([]string{"mlr", ""}); err == nil {
		t.Errorf("empty verb: got no error")
	}
}
