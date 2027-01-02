package output

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// The record-writer runs in its own goroutine. Whenever it stops on an error,
// the error must get back to the caller, and the caller must not get stuck.
func TestFileOutputHandlerReportsWriteErrors(t *testing.T) {
	options := cli.DefaultWriterOptions()
	options.OutputFileFormat = "csv"

	for _, numRecordsAfterError := range []int{0, 1, 2, 3, 10} {
		// Whether the error or the done-writing signal is seen first can vary.
		for i := 0; i < 50; i++ {
			filename := filepath.Join(t.TempDir(), "out.csv")
			handler, err := NewFileOutputHandler(filename, &options, false)
			require.NoError(t, err)

			write := func(key string) error {
				record := mlrval.NewMlrmapAsRecord()
				record.PutCopy(key, mlrval.FromInt(1))
				return handler.WriteRecordAndContext(types.NewRecordAndContext(record, types.NewContext()))
			}
			require.NoError(t, write("a"))
			require.NoError(t, write("b")) // doesn't match the CSV header
			var writeErr error
			for j := 0; j < numRecordsAfterError && writeErr == nil; j++ {
				writeErr = write("a")
			}
			if numRecordsAfterError > 2 {
				require.ErrorContains(t, writeErr, "data error")
			}
			require.ErrorContains(t, handler.Close(), "data error")

			data, err := os.ReadFile(filename)
			require.NoError(t, err)
			require.Equal(t, "a\n1\n", string(data))
		}
	}
}
