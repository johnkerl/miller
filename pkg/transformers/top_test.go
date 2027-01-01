package transformers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestTopParseCLIRejectsNegativeCount(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"minus one", []string{"top", "-f", "x", "-n", "-1"}},
		{"negative", []string{"top", "-f", "x", "-n", "-10"}},
		{"negative with -a", []string{"top", "-f", "x", "-a", "-n", "-2"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, doConstruct := range []bool{false, true} {
				argi := 0
				tr, err := transformerTopParseCLI(&argi, len(tc.args), tc.args, nil, doConstruct)
				require.Error(t, err)
				assert.Nil(t, tr)
				assert.Contains(t, err.Error(), "-n must be non-negative")
			}
		})
	}
}

func TestNewTransformerTopRejectsNegativeCount(t *testing.T) {
	for _, n := range []int64{-1, -5} {
		tr, err := NewTransformerTop(n, []string{"x"}, nil, false, true, verbTopDefaultOutputFieldName)
		require.Error(t, err)
		assert.Nil(t, tr)
	}
}

func TestTopZeroAndPositiveCount(t *testing.T) {
	feed := func(t *testing.T, tr RecordTransformer) []*mlrval.Mlrmap {
		t.Helper()
		ctx := types.NewContext()
		inDone := make(chan bool, 1)
		outDone := make(chan bool, 1)
		var outputs []*types.RecordAndContext
		for _, v := range []int64{3, 1, 5, 2} {
			rec := mlrval.NewMlrmapAsRecord()
			rec.PutCopy("x", mlrval.FromInt(v))
			ctx.UpdateForInputRecord()
			require.NoError(t, tr.Transform(types.NewRecordAndContext(rec, ctx), &outputs, inDone, outDone))
		}
		require.NoError(t, tr.Transform(types.NewEndOfStreamMarker(ctx), &outputs, inDone, outDone))
		var outRecs []*mlrval.Mlrmap
		for _, out := range outputs {
			if !out.EndOfStream {
				outRecs = append(outRecs, out.Record)
			}
		}
		return outRecs
	}

	for _, showFull := range []bool{false, true} {
		tr, err := NewTransformerTop(0, []string{"x"}, nil, showFull, true, verbTopDefaultOutputFieldName)
		require.NoError(t, err)
		out := feed(t, tr)
		assert.Empty(t, out)
	}

	tr, err := NewTransformerTop(2, []string{"x"}, nil, false, true, verbTopDefaultOutputFieldName)
	require.NoError(t, err)
	out := feed(t, tr)
	require.Len(t, out, 2)
	v0, ok := out[0].Get("x_top").GetIntValue()
	require.True(t, ok)
	assert.Equal(t, int64(5), v0)
	v1, ok := out[1].Get("x_top").GetIntValue()
	require.True(t, ok)
	assert.Equal(t, int64(3), v1)
}
