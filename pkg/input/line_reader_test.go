package input

import (
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func readAllLines(t *testing.T, irs string, data string) []string {
	t.Helper()
	lr := NewLineReader(strings.NewReader(data), irs)
	var lines []string
	for {
		line, err := lr.Read()
		if err == io.EOF {
			assert.Equal(t, "", line)
			break
		}
		require.NoError(t, err)
		lines = append(lines, line)
	}
	return lines
}

func TestMultiIRSLineReader(t *testing.T) {
	cases := []struct {
		name  string
		irs   string
		input string
		want  []string
	}{
		{
			name:  "repeated delimiter char",
			irs:   "--",
			input: "a=1--b=2",
			want:  []string{"a=1", "b=2"},
		},
		{
			name:  "repeated delimiter with trailing separator",
			irs:   "--",
			input: "a=1--b=2--",
			want:  []string{"a=1", "b=2"},
		},
		{
			name:  "double newline paragraph separator",
			irs:   "\n\n",
			input: "a=1\nb=2\n\nc=3\nd=4\n",
			want:  []string{"a=1\nb=2", "c=3\nd=4\n"},
		},
		{
			name:  "partial end-byte match inside record",
			irs:   "ab",
			input: "hello b world abnext",
			want:  []string{"hello b world ", "next"},
		},
		{
			name:  "record ends with delimiter end-byte before EOF",
			irs:   "ab",
			input: "hello b",
			want:  []string{"hello b"},
		},
		{
			name:  "utf8 USV separator with matching last byte in payload",
			irs:   "\xe2\x90\x9e",
			input: "name=Þor\xe2\x90\x9ename=Odin\xe2\x90\x9e",
			want:  []string{"name=Þor", "name=Odin"},
		},
		{
			name:  "empty record before separator",
			irs:   "ab",
			input: "ab",
			want:  []string{""},
		},
		{
			name:  "empty input",
			irs:   "--",
			input: "",
			want:  nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := readAllLines(t, tc.irs, tc.input)
			assert.Equal(t, tc.want, got)
		})
	}
}
