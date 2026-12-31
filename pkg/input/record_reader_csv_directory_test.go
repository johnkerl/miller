package input

import (
	"strings"
	"testing"
	"time"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// A directory opens successfully but fails on the first read, and the CSV
// reader hands back an empty record along with that error. Reading again
// returns the same error, so the reader must stop on it instead of looping.
func TestCSVReaderStopsOnDirectoryInput(t *testing.T) {
	dir := t.TempDir()

	options := cli.DefaultReaderOptions()
	options.InputFileFormat = "csv"
	if err := cli.FinalizeReaderOptions(&options); err != nil {
		t.Fatal(err)
	}
	reader, err := Create(&options, 1)
	if err != nil {
		t.Fatal(err)
	}

	records := make(chan []*types.RecordAndContext)
	errorChannel := make(chan error, 4)
	done := make(chan bool, 1)
	go reader.Read([]string{dir}, *types.NewContext(), records, errorChannel, done)

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	count := 0
	for {
		select {
		case batch := <-records:
			for _, record := range batch {
				if record.EndOfStream {
					if count != 0 {
						t.Errorf("read %d records from a directory, want 0", count)
					}
					select {
					case err := <-errorChannel:
						// The rest of the error text is OS-specific: "is a directory"
						// on Unix, "Incorrect function." on Windows.
						if !strings.Contains(err.Error(), dir) {
							t.Errorf("got error %v, want one mentioning %s", err, dir)
						}
					default:
						t.Error("no error reported for a directory input")
					}
					return
				}
				count++
			}
		case <-timer.C:
			t.Fatal("reader did not stop on a directory input")
		}
	}
}
