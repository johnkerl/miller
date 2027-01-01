package output

import (
	"bufio"
	"io"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func BenchmarkTableBatch(b *testing.B) {
	rows := make([]*mlrval.Mlrmap, 128)
	for i := range rows {
		row := mlrval.NewMlrmap()
		for _, key := range []string{"first_name", "last_name", "address", "city", "country", "postal_code"} {
			row.PutReference(key, mlrval.FromString("value"))
		}
		rows[i] = row
	}
	for _, format := range []string{"pprint", "markdown"} {
		b.Run(format, func(b *testing.B) {
			opts := &cli.TWriterOptions{OutputFileFormat: format, OFS: " ", ORS: "\n", MarkdownAlignedOutput: true}
			out := bufio.NewWriter(io.Discard)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var writer IRecordWriter
				var err error
				if format == "pprint" {
					writer, err = NewRecordWriterPPRINT(opts)
				} else {
					writer, err = NewRecordWriterMarkdown(opts)
				}
				if err != nil {
					b.Fatal(err)
				}
				for _, row := range rows {
					if err := writer.Write(row, nil, out, false); err != nil {
						b.Fatal(err)
					}
				}
				if err := writer.Write(nil, nil, out, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func TestSameTableHeader(t *testing.T) {
	record := func(keys ...string) *mlrval.Mlrmap {
		row := mlrval.NewMlrmap()
		for _, key := range keys {
			row.PutReference(key, mlrval.FromString("different value"))
		}
		return row
	}
	for _, tc := range []struct {
		first, next *mlrval.Mlrmap
		same        bool
	}{
		{makeTestRecord(), record("a", "b"), true},
		{makeTestRecord(), record("b", "a"), false},
		{makeTestRecord(), record("a"), false},
		{record("a,b", "c"), record("a", "b,c"), false},
		{record(), record(), true},
		{record(), record(""), false},
	} {
		if got := sameTableHeader(tc.first, tc.next); got != tc.same {
			t.Errorf("%q vs %q: got %t, want %t", tc.first.GetKeys(), tc.next.GetKeys(), got, tc.same)
		}
	}
}
