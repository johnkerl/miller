package input

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestRepeatedHeaderAcrossBatches(t *testing.T) {
	for _, tc := range []struct {
		format, input string
	}{
		{"csvlite", "a,a_2,a\none,two,three\n"},
		{"pprint", "a a_2 a\none two three\n"},
		{"markdown", "| a | a_2 | a |\n|---|---|---|\n| one | two | three |\n"},
	} {
		t.Run(tc.format, func(t *testing.T) {
			opts := cli.DefaultReaderOptions()
			opts.InputFileFormat = tc.format
			opts.DedupeFieldNames = false
			require.NoError(t, cli.FinalizeReaderOptions(&opts))
			reader, err := Create(&opts, 1)
			require.NoError(t, err)
			path := filepath.Join(t.TempDir(), "input")
			require.NoError(t, os.WriteFile(path, []byte(tc.input), 0600))
			batches := make(chan []*types.RecordAndContext, 5)
			errs := make(chan error, 5)
			reader.Read([]string{path}, *types.NewContext(), batches, errs, nil)
			close(batches)
			require.Empty(t, errs)
			var rows []*types.RecordAndContext
			for batch := range batches {
				for _, row := range batch {
					if !row.EndOfStream {
						rows = append(rows, row)
					}
				}
			}
			require.Len(t, rows, 1)
			require.Equal(t, []string{"a", "a_2"}, rows[0].Record.GetKeys())
			require.Equal(t, "three", rows[0].Record.Get("a").String())
		})
	}
}

func BenchmarkCSVLiteBatch(b *testing.B) {
	for _, width := range []int{8, 256} {
		b.Run(fmt.Sprintf("%d_columns", width), func(b *testing.B) {
			opts := cli.DefaultReaderOptions()
			opts.InputFileFormat = "csvlite"
			require.NoError(b, cli.FinalizeReaderOptions(&opts))
			reader, err := NewRecordReaderCSVLite(&opts, 64)
			require.NoError(b, err)
			header := make([]string, width)
			for i := range header {
				header[i] = fmt.Sprintf("field%d", i)
			}
			batches := make(chan []string, 1)
			ctx := types.NewContext()
			batches <- []string{strings.Join(header, ",")}
			reader.recordBatchGetter(reader, batches, "bench", ctx, nil)
			lines := make([]string, 64)
			for i := range lines {
				lines[i] = strings.Repeat("1,", width-1) + "1"
			}
			b.ReportAllocs()
			for b.Loop() {
				batches <- lines
				reader.recordBatchGetter(reader, batches, "bench", ctx, nil)
			}
		})
	}
}
