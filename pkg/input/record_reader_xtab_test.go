package input

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestXTABIPSSplitterRepeatedMultiCharIPS(t *testing.T) {
	cases := []struct {
		name      string
		ips       string
		input     string
		wantKey   string
		wantValue string
	}{
		{
			name:      "single char repeated space",
			ips:       " ",
			input:     "abc     123 456",
			wantKey:   "abc",
			wantValue: "123 456",
		},
		{
			name:      "single char trailing spaces",
			ips:       " ",
			input:     "abc   ",
			wantKey:   "abc",
			wantValue: "",
		},
		{
			name:      "multi char repeated separator",
			ips:       "==",
			input:     "a====1",
			wantKey:   "a",
			wantValue: "1",
		},
		{
			name:      "multi char trailing repeated separator",
			ips:       "==",
			input:     "a====",
			wantKey:   "a",
			wantValue: "",
		},
		{
			name:      "multi char repeated distinct chars",
			ips:       "ab",
			input:     "kabababx",
			wantKey:   "k",
			wantValue: "x",
		},
		{
			name:      "multi char partial remainder preserved in value",
			ips:       "==",
			input:     "a===1",
			wantKey:   "a",
			wantValue: "=1",
		},
		{
			name:      "multi char leading repeated separator",
			ips:       "==",
			input:     "====val",
			wantKey:   "",
			wantValue: "val",
		},
		{
			name:      "no separator present",
			ips:       "==",
			input:     "keyonly",
			wantKey:   "keyonly",
			wantValue: "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			splitter := &tXTABIPSSplitter{ips: tc.ips, ipslen: len(tc.ips)}
			key, value, err := splitter.Split(tc.input)
			require.NoError(t, err)
			assert.Equal(t, tc.wantKey, key)
			assert.Equal(t, tc.wantValue, value)
		})
	}
}
