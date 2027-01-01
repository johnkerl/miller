package cli

import (
	"slices"
	"testing"
)

func TestFlagValueCandidates(t *testing.T) {
	// Format flags offer file-format names.
	for _, flag := range []string{"-i", "-o", "--io"} {
		got := FlagValueCandidates(flag)
		if !slices.Contains(got, "csv") || !slices.Contains(got, "json") {
			t.Errorf("%s: expected file-format names, got %v", flag, got)
		}
	}

	// Separator flags offer separator aliases.
	got := FlagValueCandidates("--ifs")
	if !slices.Contains(got, "comma") || !slices.Contains(got, "pipe") {
		t.Errorf("--ifs: expected separator aliases, got %v", got)
	}

	// Regex-separator flags offer regex aliases.
	got = FlagValueCandidates("--ifs-regex")
	if !slices.Contains(got, "whitespace") {
		t.Errorf("--ifs-regex: expected regex aliases, got %v", got)
	}

	// Flags without an enumerable value set return nil.
	for _, flag := range []string{"--ofmt", "--from", "-n", "--not-a-flag"} {
		if got := FlagValueCandidates(flag); got != nil {
			t.Errorf("%s: expected nil, got %v", flag, got)
		}
	}
}

func parseFlagsForTest(t *testing.T, args ...string) *TOptions {
	t.Helper()
	options := DefaultOptions()
	argi := 0
	argc := len(args)
	for argi < argc {
		ok, err := FLAG_TABLE.Parse(args, argc, &argi, options)
		if err != nil {
			t.Fatalf("FLAG_TABLE.Parse(%v) at %d failed: %v", args, argi, err)
		}
		if !ok {
			t.Fatalf("FLAG_TABLE.Parse(%v) did not recognize %q", args, args[argi])
		}
	}
	if err := FinalizeReaderOptions(&options.ReaderOptions); err != nil {
		t.Fatalf("FinalizeReaderOptions(%v) failed: %v", args, err)
	}
	if err := FinalizeWriterOptions(&options.WriterOptions); err != nil {
		t.Fatalf("FinalizeWriterOptions(%v) failed: %v", args, err)
	}
	return options
}

func TestFormatFlagsTrackAndResetSeparators(t *testing.T) {
	tests := []struct {
		name               string
		args               []string
		wantInFmt          string
		wantOutFmt         string
		wantIFS            string
		wantIRS            string
		wantIFSRegexNil    bool
		wantAllowRepeatIFS bool
		wantOFS            string
		wantORS            string
	}{
		{
			name:               "pprint overridden by csv",
			args:               []string{"--pprint", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ",",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "itsvlite overridden by csv",
			args:               []string{"--itsvlite", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ",",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "asv overridden by csv",
			args:               []string{"--asv", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ",",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "-p overridden by csv",
			args:               []string{"-p", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ",",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "ifs-regex before format overridden by later format",
			args:               []string{"--ifs-regex", "spaces", "--dkvp", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ",",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "separator before first format flag is preserved",
			args:               []string{"--ifs", ";", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ";",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "separator before first pprint flag is preserved",
			args:               []string{"--ifs", ";", "--pprint"},
			wantInFmt:          "pprint",
			wantOutFmt:         "pprint",
			wantIFS:            ";",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: true,
			wantOFS:            " ",
			wantORS:            "\n",
		},
		{
			name:               "compound format flag overrides prior ifs-regex",
			args:               []string{"--ifs-regex", "spaces", "--itsvlite"},
			wantInFmt:          "csvlite",
			wantOutFmt:         "dkvp",
			wantIFS:            "\t",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "later format flag resets earlier separator",
			args:               []string{"--csv", "--ifs", ";", "--pprint"},
			wantInFmt:          "pprint",
			wantOutFmt:         "pprint",
			wantIFS:            " ",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: true,
			wantOFS:            " ",
			wantORS:            "\n",
		},
		{
			name:               "output-only format flag preserves reader separator",
			args:               []string{"--csv", "--ifs", ";", "--ojson"},
			wantInFmt:          "csv",
			wantOutFmt:         "json",
			wantIFS:            ";",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            "N/A",
			wantORS:            "N/A",
		},
		{
			name:               "input-only format flag preserves writer separator",
			args:               []string{"--csv", "--ofs", ";", "--ipprint"},
			wantInFmt:          "pprint",
			wantOutFmt:         "csv",
			wantIFS:            " ",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: true,
			wantOFS:            ";",
			wantORS:            "\n",
		},
		{
			name:               "later compound format flag keeps its own separator",
			args:               []string{"--csv", "--itsvlite"},
			wantInFmt:          "csvlite",
			wantOutFmt:         "csv",
			wantIFS:            "\t",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
		{
			name:               "keystroke savers overridden by later format flags",
			args:               []string{"--p2c", "--d2t", "--csv"},
			wantInFmt:          "csv",
			wantOutFmt:         "csv",
			wantIFS:            ",",
			wantIRS:            "\n",
			wantIFSRegexNil:    true,
			wantAllowRepeatIFS: false,
			wantOFS:            ",",
			wantORS:            "\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			opts := parseFlagsForTest(t, tc.args...)
			if opts.ReaderOptions.InputFileFormat != tc.wantInFmt {
				t.Errorf("InputFileFormat = %q, want %q", opts.ReaderOptions.InputFileFormat, tc.wantInFmt)
			}
			if opts.WriterOptions.OutputFileFormat != tc.wantOutFmt {
				t.Errorf("OutputFileFormat = %q, want %q", opts.WriterOptions.OutputFileFormat, tc.wantOutFmt)
			}
			if opts.ReaderOptions.IFS != tc.wantIFS {
				t.Errorf("IFS = %q, want %q", opts.ReaderOptions.IFS, tc.wantIFS)
			}
			if opts.ReaderOptions.IRS != tc.wantIRS {
				t.Errorf("IRS = %q, want %q", opts.ReaderOptions.IRS, tc.wantIRS)
			}
			if (opts.ReaderOptions.IFSRegex == nil) != tc.wantIFSRegexNil {
				t.Errorf("IFSRegex == nil is %v, want %v", opts.ReaderOptions.IFSRegex == nil, tc.wantIFSRegexNil)
			}
			if opts.ReaderOptions.AllowRepeatIFS != tc.wantAllowRepeatIFS {
				t.Errorf("AllowRepeatIFS = %v, want %v", opts.ReaderOptions.AllowRepeatIFS, tc.wantAllowRepeatIFS)
			}
			if opts.WriterOptions.OFS != tc.wantOFS {
				t.Errorf("OFS = %q, want %q", opts.WriterOptions.OFS, tc.wantOFS)
			}
			if opts.WriterOptions.ORS != tc.wantORS {
				t.Errorf("ORS = %q, want %q", opts.WriterOptions.ORS, tc.wantORS)
			}
		})
	}
}

func TestFormatFlagParseErrorRestoresState(t *testing.T) {
	options := DefaultOptions()
	args := []string{"--d2m", "--ifs", ";", "--md-aligned"}
	argi := 0
	for i := 0; i < 2; i++ {
		if _, err := FLAG_TABLE.Parse(args, len(args), &argi, options); err != nil {
			t.Fatalf("unexpected error before --md-aligned: %v", err)
		}
	}
	_, err := FLAG_TABLE.Parse(args, len(args), &argi, options)
	if err == nil {
		t.Fatal("expected error from --md-aligned after --d2m, got nil")
	}
	if options.ReaderOptions.InputFileFormat != "dkvp" {
		t.Errorf("InputFileFormat after error = %q, want dkvp", options.ReaderOptions.InputFileFormat)
	}
	if options.WriterOptions.OutputFileFormat != "markdown" {
		t.Errorf("OutputFileFormat after error = %q, want markdown", options.WriterOptions.OutputFileFormat)
	}
	if !options.ReaderOptions.ifsWasSpecified {
		t.Errorf("ifsWasSpecified after error = false, want true")
	}
}
