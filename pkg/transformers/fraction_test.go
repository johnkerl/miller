package transformers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func runTransformerOnRecords(t *testing.T, tr RecordTransformer, records []*mlrval.Mlrmap) []*mlrval.Mlrmap {
	t.Helper()
	ctx := types.NewContext()
	inDone := make(chan bool, 1)
	outDone := make(chan bool, 1)
	var outputs []*types.RecordAndContext

	for _, rec := range records {
		ctx.UpdateForInputRecord()
		err := tr.Transform(types.NewRecordAndContext(rec, ctx), &outputs, inDone, outDone)
		require.NoError(t, err)
	}
	err := tr.Transform(types.NewEndOfStreamMarker(ctx), &outputs, inDone, outDone)
	require.NoError(t, err)

	var outRecs []*mlrval.Mlrmap
	for _, out := range outputs {
		if !out.EndOfStream {
			outRecs = append(outRecs, out.Record)
		}
	}
	return outRecs
}

func TestFractionFirstRecordEmptyTargetField(t *testing.T) {
	tr, err := NewTransformerFraction([]string{"x"}, nil, false, false)
	require.NoError(t, err)

	rec1 := mlrval.NewMlrmapAsRecord()
	rec1.PutCopy("x", mlrval.VOID)
	rec2 := mlrval.NewMlrmapAsRecord()
	rec2.PutCopy("x", mlrval.FromInt(2))
	rec3 := mlrval.NewMlrmapAsRecord()
	rec3.PutCopy("x", mlrval.FromInt(8))

	out := runTransformerOnRecords(t, tr, []*mlrval.Mlrmap{rec1, rec2, rec3})
	require.Len(t, out, 3)

	assert.True(t, out[0].Get("x_fraction").IsVoid())
	v1, ok := out[1].Get("x_fraction").GetNumericToFloatValue()
	require.True(t, ok)
	assert.InDelta(t, 0.2, v1, 1e-12)
	v2, ok := out[2].Get("x_fraction").GetNumericToFloatValue()
	require.True(t, ok)
	assert.InDelta(t, 0.8, v2, 1e-12)
}

func TestFractionCumulativeHeterogeneousGroupedRecords(t *testing.T) {
	tr, err := NewTransformerFraction([]string{"x", "y"}, []string{"g"}, true, true)
	require.NoError(t, err)

	// Group "a": first record omits y; second and third records provide y.
	rec1 := mlrval.NewMlrmapAsRecord()
	rec1.PutCopy("g", mlrval.FromString("a"))
	rec1.PutCopy("x", mlrval.FromInt(1))

	rec2 := mlrval.NewMlrmapAsRecord()
	rec2.PutCopy("g", mlrval.FromString("a"))
	rec2.PutCopy("x", mlrval.FromInt(3))
	rec2.PutCopy("y", mlrval.FromInt(2))

	rec3 := mlrval.NewMlrmapAsRecord()
	rec3.PutCopy("g", mlrval.FromString("a"))
	rec3.PutCopy("x", mlrval.VOID)
	rec3.PutCopy("y", mlrval.FromInt(6))

	out := runTransformerOnRecords(t, tr, []*mlrval.Mlrmap{rec1, rec2, rec3})
	require.Len(t, out, 3)

	// Record 1: x cumulative percent = 25, y omitted.
	x1, ok := out[0].Get("x_cumulative_percent").GetNumericToFloatValue()
	require.True(t, ok)
	assert.InDelta(t, 25.0, x1, 1e-12)
	assert.Nil(t, out[0].Get("y_cumulative_percent"))

	// Record 2: x cumulative percent = 100, y cumulative percent = 25.
	x2, ok := out[1].Get("x_cumulative_percent").GetNumericToFloatValue()
	require.True(t, ok)
	assert.InDelta(t, 100.0, x2, 1e-12)
	y2, ok := out[1].Get("y_cumulative_percent").GetNumericToFloatValue()
	require.True(t, ok)
	assert.InDelta(t, 25.0, y2, 1e-12)

	// Record 3: x empty -> void, y cumulative percent = 100.
	assert.True(t, out[2].Get("x_cumulative_percent").IsVoid())
	y3, ok := out[2].Get("y_cumulative_percent").GetNumericToFloatValue()
	require.True(t, ok)
	assert.InDelta(t, 100.0, y3, 1e-12)
}
