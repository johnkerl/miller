package cli

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFilesFlagLineEndings(t *testing.T) {
	testCases := []struct {
		name     string
		contents string
		want     []string
	}{
		{"final newline", "a.csv\nb.csv\n", []string{"a.csv", "b.csv"}},
		{"no final newline", "a.csv\nb.csv", []string{"a.csv", "b.csv"}},
		{"single line without final newline", "a.csv", []string{"a.csv"}},
		{"CRLF", "a.csv\r\nb.csv\r\n", []string{"a.csv", "b.csv"}},
		{"CRLF without final newline", "a.csv\r\nb.csv", []string{"a.csv", "b.csv"}},
		{"other whitespace is kept", " a.csv \nb c.csv\t\n", []string{" a.csv ", "b c.csv\t"}},
		{"blank line is kept", "a.csv\n\nb.csv\n", []string{"a.csv", "", "b.csv"}},
		{"empty file", "", []string{}},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "filenames.txt")
			if err := os.WriteFile(path, []byte(testCase.contents), 0o644); err != nil {
				t.Fatal(err)
			}

			args := []string{"mlr", "--files", path, "cat"}
			argi := 1
			options := DefaultOptions()
			handled, err := FLAG_TABLE.Parse(args, len(args), &argi, options)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !handled {
				t.Fatal("--files was not handled")
			}
			if argi != 3 {
				t.Errorf("argument index: got %d, want 3", argi)
			}
			if !slices.Equal(options.FileNames, testCase.want) {
				t.Errorf("file names: got %q, want %q", options.FileNames, testCase.want)
			}
		})
	}
}
