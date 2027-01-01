package input

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestCSVReadersStopBeforeLaterFiles(t *testing.T) {
	const recordsPerFile = 2048
	for _, format := range []string{"csv", "csvlite", "tsv"} {
		for _, tc := range []struct {
			name      string
			cancel    bool
			batchSize int64
		}{
			{"complete", false, 1},
			{"cancel", true, 1},
			{"cancel-batched", true, 32},
		} {
			t.Run(format+"/"+tc.name, func(t *testing.T) {
				dir := t.TempDir()
				extension := ".csv"
				separator := ","
				if format == "tsv" {
					extension = ".tsv"
					separator = "\t"
				}
				first := filepath.Join(dir, "first"+extension)
				second := filepath.Join(dir, "second"+extension)
				data := "a" + separator + "b\n" + strings.Repeat("1"+separator+"2\n", recordsPerFile)
				if err := os.WriteFile(first, []byte(data), 0600); err != nil {
					t.Fatal(err)
				}
				if !tc.cancel {
					if err := os.WriteFile(second, []byte(data), 0600); err != nil {
						t.Fatal(err)
					}
				}
				options := cli.DefaultReaderOptions()
				options.InputFileFormat = format
				if err := cli.FinalizeReaderOptions(&options); err != nil {
					t.Fatal(err)
				}
				reader, err := Create(&options, tc.batchSize)
				if err != nil {
					t.Fatal(err)
				}
				records := make(chan []*types.RecordAndContext)
				errorChannel := make(chan error, 10)
				done := make(chan bool, 1)
				context := types.NewContext()
				timer := time.NewTimer(5 * time.Second)
				defer timer.Stop()
				go reader.Read([]string{first, second}, *context, records, errorChannel, done)
				count := 0
				sentDone := false
				for {
					var batch []*types.RecordAndContext
					select {
					case batch = <-records:
					case <-timer.C:
						t.Fatal("reader did not send an end-of-stream marker")
					}
					for _, record := range batch {
						if record.EndOfStream {
							// Allow batches already in flight between the scanner and the decoder.
							if tc.cancel && int64(count) > 6*tc.batchSize {
								t.Errorf("cancelled reader emitted %d records with batch size %d", count, tc.batchSize)
							}
							if !tc.cancel && count != 2*recordsPerFile {
								t.Errorf("read %d records, want %d", count, 2*recordsPerFile)
							}
							select {
							case err := <-errorChannel:
								t.Fatalf("unexpected later input error: %v", err)
							default:
							}
							return
						}
						count++
					}
					if tc.cancel && !sentDone {
						done <- true
						sentDone = true
					}
				}
			})
		}
	}
}

func TestLineReadersSkipLaterFilesAfterCancellation(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first")
	if err := os.WriteFile(first, []byte("a\n1\n2\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, format := range []string{"dkvp", "nidx", "markdown", "pprint"} {
		t.Run(format, func(t *testing.T) {
			options := cli.DefaultReaderOptions()
			options.InputFileFormat = format
			if format == "pprint" {
				options.FixedWidthSpec = "widths:1"
			}
			if err := cli.FinalizeReaderOptions(&options); err != nil {
				t.Fatal(err)
			}
			reader, err := Create(&options, 1)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan bool, 1)
			done <- true
			errs := make(chan error, 2)
			records := make(chan []*types.RecordAndContext, 8)
			reader.Read([]string{first, filepath.Join(dir, "missing")}, *types.NewContext(), records, errs, done)
			select {
			case err := <-errs:
				t.Fatalf("unexpected error after cancellation: %v", err)
			default:
			}
		})
	}
}
