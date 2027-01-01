package transformers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBarRejectsNonPositiveWidth(t *testing.T) {
	for _, w := range []int{0, -1, -5} {
		tr, err := NewTransformerBar([]string{"x"}, 0, 100, w, false, "*", "#", ".")
		assert.Nil(t, tr)
		assert.Error(t, err, "width=%d should return an error instead of panicking", w)
	}

	for _, arg := range []string{"0", "-1", "-5"} {
		args := []string{"bar", "-f", "x", "-w", arg}
		argi := 0
		tr, err := transformerBarParseCLI(&argi, len(args), args, nil, true)
		assert.Nil(t, tr)
		assert.Error(t, err, "CLI -w %s should return an error", arg)
	}

	// Minimum positive width 1 constructs cleanly.
	tr, err := NewTransformerBar([]string{"x"}, 0, 100, 1, false, "*", "#", ".")
	require.NoError(t, err)
	require.NotNil(t, tr)
}

func TestBarRejectsEqualLoHiWithoutAuto(t *testing.T) {
	args := []string{"bar", "-f", "x", "--lo", "5", "--hi", "5"}
	argi := 0
	tr, err := transformerBarParseCLI(&argi, len(args), args, nil, true)
	assert.Nil(t, tr)
	assert.Error(t, err)

	// Equal --lo and --hi are allowed when --auto is set (limits are ignored).
	autoArgs := []string{"bar", "-f", "x", "--lo", "5", "--hi", "5", "--auto"}
	argi = 0
	tr, err = transformerBarParseCLI(&argi, len(autoArgs), autoArgs, nil, true)
	require.NoError(t, err)
	require.NotNil(t, tr)
}
