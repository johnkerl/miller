package input

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestTSVRepeatedKeysAcrossBatches(t *testing.T) {
	for _, dedupe := range []bool{false, true} {
		t.Run(fmt.Sprintf("dedupe=%t", dedupe), func(t *testing.T) {
			opts := cli.DefaultReaderOptions()
			opts.InputFileFormat = "tsv"
			opts.DedupeFieldNames = dedupe
			require.NoError(t, cli.FinalizeReaderOptions(&opts))
			reader, err := NewRecordReaderTSV(&opts, 1)
			require.NoError(t, err)
			batches := make(chan []string, 2)
			batches <- []string{"a\ta_2\ta"}
			batches <- []string{"one\ttwo\tthree"}
			ctx := types.NewContext()
			errs := make(chan error, 1)
			reader.recordBatchGetter(reader, batches, "test", ctx, errs)
			rows, _ := reader.recordBatchGetter(reader, batches, "test", ctx, errs)
			require.Len(t, rows, 1)
			record := rows[0].Record
			if dedupe {
				require.Equal(t, []string{"a", "a_2", "a_3"}, record.GetKeys())
				require.Equal(t, "one", record.Get("a").String())
				require.Equal(t, "three", record.Get("a_3").String())
			} else {
				require.Equal(t, []string{"a", "a_2"}, record.GetKeys())
				require.Equal(t, "three", record.Get("a").String())
			}
		})
	}
}

func BenchmarkTSVBatch(b *testing.B) {
	for _, width := range []int{8, 256} {
		b.Run(fmt.Sprintf("%d_columns", width), func(b *testing.B) {
			opts := cli.DefaultReaderOptions()
			opts.InputFileFormat = "tsv"
			require.NoError(b, cli.FinalizeReaderOptions(&opts))
			reader, err := NewRecordReaderTSV(&opts, 64)
			require.NoError(b, err)
			header := make([]string, width)
			for i := range header {
				header[i] = fmt.Sprintf("field%d", i)
			}
			batches := make(chan []string, 1)
			ctx := types.NewContext()
			batches <- []string{strings.Join(header, "\t")}
			reader.recordBatchGetter(reader, batches, "bench", ctx, nil)
			lines := make([]string, 64)
			for i := range lines {
				lines[i] = strings.Repeat("1\t", width-1) + "1"
			}
			b.ReportAllocs()
			for b.Loop() {
				batches <- lines
				reader.recordBatchGetter(reader, batches, "bench", ctx, nil)
			}
		})
	}
}
