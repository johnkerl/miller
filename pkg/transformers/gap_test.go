package transformers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestGapParseCLIRejectsNonPositiveCount(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"zero", []string{"gap", "-n", "0"}},
		{"minus one", []string{"gap", "-n", "-1"}},
		{"negative", []string{"gap", "-n", "-3"}},
		{"zero with group", []string{"gap", "-g", "a", "-n", "0"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, doConstruct := range []bool{false, true} {
				argi := 0
				tr, err := transformerGapParseCLI(&argi, len(tc.args), tc.args, nil, doConstruct)
				require.Error(t, err)
				assert.Nil(t, tr)
				assert.Contains(t, err.Error(), "-n must be positive")
			}
		})
	}
}

func TestNewTransformerGapRejectsNonPositiveUnkeyedCount(t *testing.T) {
	for _, n := range []int64{0, -1, -5} {
		tr, err := NewTransformerGap(n, nil)
		assert.Error(t, err)
		assert.Nil(t, tr)
	}

	// Keyed mode ignores gapCount.
	tr, err := NewTransformerGap(-1, []string{"a"})
	require.NoError(t, err)
	require.NotNil(t, tr)
}

func TestGapPositiveCountInsertsEmptyRecords(t *testing.T) {
	argi := 0
	args := []string{"gap", "-n", "2"}
	tr, err := transformerGapParseCLI(&argi, len(args), args, nil, true)
	require.NoError(t, err)

	ctx := types.NewContext()
	inDone := make(chan bool, 1)
	outDone := make(chan bool, 1)
	var outputs []*types.RecordAndContext

	for i := int64(1); i <= 4; i++ {
		rec := mlrval.NewMlrmapAsRecord()
		rec.PutCopy("i", mlrval.FromInt(i))
		ctx.UpdateForInputRecord()
		require.NoError(t, tr.Transform(types.NewRecordAndContext(rec, ctx), &outputs, inDone, outDone))
	}
	require.NoError(t, tr.Transform(types.NewEndOfStreamMarker(ctx), &outputs, inDone, outDone))

	// Records 1, 2, empty gap, 3, 4, plus end-of-stream marker.
	require.Len(t, outputs, 6)
	assert.Equal(t, int64(1), outputs[0].Record.FieldCount)
	assert.Equal(t, int64(1), outputs[1].Record.FieldCount)
	assert.Equal(t, int64(0), outputs[2].Record.FieldCount)
	assert.Equal(t, int64(1), outputs[3].Record.FieldCount)
	assert.Equal(t, int64(1), outputs[4].Record.FieldCount)
	assert.True(t, outputs[5].EndOfStream)
}
