package output

import (
	"bufio"
	"bytes"
	"io"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func TestCSVLiteHeaderChanges(t *testing.T) {
	reversed := mlrval.NewMlrmap()
	reversed.PutReference("b", mlrval.FromString("2"))
	reversed.PutReference("a", mlrval.FromString("1"))
	short := mlrval.NewMlrmap()
	short.PutReference("b", mlrval.FromString("2"))
	empty := mlrval.NewMlrmap()

	for _, tc := range []struct {
		headerless bool
		want       string
	}{
		{false, "a,b\n1,2\n1,2\n\nb,a\n2,1\n\nb\n2\n\nb\n2\n"},
		{true, "1,2\n1,2\n\n2,1\n\n2\n\n2\n"},
	} {
		writer, err := NewRecordWriterCSVLite(&cli.TWriterOptions{OFS: ",", ORS: "\n", HeaderlessOutput: tc.headerless})
		if err != nil {
			t.Fatal(err)
		}
		var buffer bytes.Buffer
		out := bufio.NewWriter(&buffer)
		for _, record := range []*mlrval.Mlrmap{makeTestRecord(), makeTestRecord(), reversed, short, empty, empty, short} {
			if err := writer.Write(record, nil, out, false); err != nil {
				t.Fatal(err)
			}
		}
		if err := out.Flush(); err != nil {
			t.Fatal(err)
		}
		if got := buffer.String(); got != tc.want {
			t.Errorf("headerless=%t: got %q, want %q", tc.headerless, got, tc.want)
		}
	}
}

func BenchmarkCSVLiteRepeatedHeader(b *testing.B) {
	writer, err := NewRecordWriterCSVLite(&cli.TWriterOptions{OFS: ",", ORS: "\n"})
	if err != nil {
		b.Fatal(err)
	}
	out := bufio.NewWriter(io.Discard)
	record := makeTestRecord()
	b.ReportAllocs()
	for b.Loop() {
		if err := writer.Write(record, nil, out, false); err != nil {
			b.Fatal(err)
		}
	}
}
