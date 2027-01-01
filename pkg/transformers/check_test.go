package transformers

import (
	"testing"

	"github.com/johnkerl/miller/v6/pkg/cli"
)

func TestCheckParseCLI(t *testing.T) {
	testCases := []struct {
		name               string
		args               []string
		wantMaxInputErrors int64
		wantErr            bool
	}{
		{"default", []string{"check"}, 0, false},
		{"explicit 1", []string{"check", "-n", "1"}, 0, false},
		{"explicit 5", []string{"check", "-n", "5"}, 5, false},
		{"explicit 0 unlimited", []string{"check", "-n", "0"}, -1, false},
		{"negative", []string{"check", "-n", "-1"}, 0, true},
		{"non-integer", []string{"check", "-n", "notanint"}, 0, true},
		{"missing argument", []string{"check", "-n"}, 0, true},
		{"unknown flag", []string{"check", "--unknown"}, 0, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			options := cli.DefaultOptions()
			argi := 0
			tr, err := transformerCheckParseCLI(&argi, len(tc.args), tc.args, options, true)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for args %v, got nil", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for args %v: %v", tc.args, err)
			}
			if tr == nil {
				t.Fatal("expected non-nil transformer")
			}
			if options.ReaderOptions.MaxInputErrors != tc.wantMaxInputErrors {
				t.Fatalf("MaxInputErrors = %d, want %d",
					options.ReaderOptions.MaxInputErrors, tc.wantMaxInputErrors)
			}
		})
	}
}

func TestCheckCatalogIncludesMinusN(t *testing.T) {
	info := GetVerbInfoForJSON(verbNameCheck)
	if info == nil {
		t.Fatal("check not found in verb catalog")
	}
	found := false
	for _, opt := range info.Options {
		if opt.Flag == "-n" && opt.Type == "int" && opt.Arg == "{n}" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected -n option in check catalog, got %+v", info.Options)
	}
}
