package lib

import (
	"testing"

	"github.com/rivo/uniseg"
	"github.com/stretchr/testify/assert"
)

func TestDisplayWidth(t *testing.T) {
	assert.Equal(t, 0, DisplayWidth(""))
	assert.Equal(t, 5, DisplayWidth("ABCDE"))
	assert.Equal(t, 10, DisplayWidth("ＡＢＣＤＥ"))
	assert.Equal(t, 2, DisplayWidth("ก่า"))
	// The ASCII fast path must agree with uniseg, including at its byte-range edges.
	for _, s := range []string{" ~", "a\tb", "a\x7fb", "\x1b[1;31mred\x1b[0m", "café", "x ＡＢ"} {
		assert.Equal(t, uniseg.StringWidth(s), DisplayWidth(s), s)
	}
}
