package output

import (
	"bufio"
	"bytes"
	"io"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func TestEscapeMarkdownValue(t *testing.T) {
	for input, want := range map[string]string{
		"":             "",
		"café":         "café",
		"a|b":          "a\\|b",
		"a\rb\nc\r\nd": "a<br>b<br>c<br>d",
	} {
		if got := escapeMarkdownValue(input); got != want {
			t.Errorf("escapeMarkdownValue(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestMarkdownStreamingHeaders(t *testing.T) {
	writer, err := NewRecordWriterMarkdown(&cli.TWriterOptions{ORS: "\n"})
	if err != nil {
		t.Fatal(err)
	}
	reversed := mlrval.NewMlrmap()
	reversed.PutReference("b", mlrval.FromString("2"))
	reversed.PutReference("a", mlrval.FromString("1"))
	empty := mlrval.NewMlrmap()
	unnamed := mlrval.NewMlrmap()
	unnamed.PutReference("", mlrval.FromString("3"))

	var buf bytes.Buffer
	out := bufio.NewWriter(&buf)
	records := []*mlrval.Mlrmap{makeTestRecord(), makeTestRecord(), reversed, empty, empty, unnamed, unnamed, nil}
	for _, record := range records {
		if err := writer.Write(record, nil, out, false); err != nil {
			t.Fatal(err)
		}
	}
	if err := out.Flush(); err != nil {
		t.Fatal(err)
	}

	want := "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 1 | 2 |\n\n" +
		"| b | a |\n| --- | --- |\n| 2 | 1 |\n\n" +
		"|\n|\n|\n|\n|\n|\n" +
		"|  |\n| --- |\n| 3 |\n| 3 |\n"
	if got := buf.String(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func BenchmarkMarkdownStreamingRepeatedHeader(b *testing.B) {
	writer, err := NewRecordWriterMarkdown(&cli.TWriterOptions{ORS: "\n"})
	if err != nil {
		b.Fatal(err)
	}
	out := bufio.NewWriter(io.Discard)
	record := mlrval.NewMlrmap()
	for _, name := range []string{"first_name", "last_name", "address", "city", "country", "postal_code"} {
		record.PutReference(name, mlrval.FromString("value"))
	}
	b.ReportAllocs()
	for b.Loop() {
		if err := writer.Write(record, nil, out, false); err != nil {
			b.Fatal(err)
		}
	}
}
