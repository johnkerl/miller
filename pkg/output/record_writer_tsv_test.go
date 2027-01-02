package output

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func TestTSVRowWidthsAndSchemaError(t *testing.T) {
	writer, err := NewRecordWriterTSV(&cli.TWriterOptions{OFS: "\t", ORS: "\r\n"})
	if err != nil {
		t.Fatal(err)
	}
	short := mlrval.NewMlrmap()
	short.PutReference("a", mlrval.FromString("x\ty"))
	wide := makeTestRecord()
	wide.PutReference("c", mlrval.FromString("3"))
	var buf bytes.Buffer
	out := bufio.NewWriter(&buf)
	for _, record := range []*mlrval.Mlrmap{makeTestRecord(), short, wide, mlrval.NewMlrmap()} {
		if err := writer.Write(record, nil, out, false); err != nil {
			t.Fatal(err)
		}
	}
	// A mismatch after the first field must leave no partial row.
	bad := mlrval.NewMlrmap()
	bad.PutReference("a", mlrval.FromString("partial"))
	bad.PutReference("c", mlrval.FromString("3"))
	if err := writer.Write(bad, nil, out, false); err == nil {
		t.Fatal("expected a schema error")
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}
	if got, want := buf.String(), "a\tb\r\n1\t2\r\nx\\ty\t\r\n1\t2\t3\r\n\t\r\n"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func BenchmarkTSVWrite(b *testing.B) {
	for _, width := range []int{8, 256} {
		b.Run(fmt.Sprintf("%d", width), func(b *testing.B) {
			writer, err := NewRecordWriterTSV(&cli.TWriterOptions{OFS: "\t", ORS: "\n"})
			if err != nil {
				b.Fatal(err)
			}
			record := mlrval.NewMlrmap()
			for i := range width {
				record.PutReference(fmt.Sprint(i), mlrval.FromString("value"))
			}
			out := bufio.NewWriter(io.Discard)
			b.ReportAllocs()
			for b.Loop() {
				if err := writer.Write(record, nil, out, false); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
