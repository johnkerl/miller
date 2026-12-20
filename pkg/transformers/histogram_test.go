package transformers

import (
	"math"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func runHistogram(t *testing.T, tr *TransformerHistogram, values []float64) []*types.RecordAndContext {
	t.Helper()
	ctx := types.NewContext()
	out := []*types.RecordAndContext{}
	downIn := make(chan bool)
	downOut := make(chan bool, 1)

	for _, v := range values {
		rec := mlrval.NewMlrmapAsRecord()
		rec.PutReference("x", mlrval.FromFloat(v))
		require.NoError(t, tr.Transform(types.NewRecordAndContext(rec, ctx), &out, downIn, downOut))
	}
	require.NoError(t, tr.Transform(types.NewEndOfStreamMarker(ctx), &out, downIn, downOut))
	return out
}

func sumHistogramCounts(t *testing.T, recs []*types.RecordAndContext) int64 {
	t.Helper()
	var total int64
	for _, rac := range recs {
		if rac.EndOfStream {
			continue
		}
		mv := rac.Record.Get("x_count")
		require.NotNil(t, mv)
		c, ok := mv.GetIntValue()
		require.True(t, ok)
		total += c
	}
	return total
}

func TestHistogramBinIndexRoundingNoPanic(t *testing.T) {
	// With lo=-1, hi=1e-17, value=0 satisfies lo <= value < hi,
	// yet in IEEE-754 float64 (value - lo) == (hi - lo) == 1.0,
	// so (value - lo) * (nbins / (hi - lo)) == nbins.
	t.Run("non-auto rounding to nbins", func(t *testing.T) {
		tr, err := NewTransformerHistogram([]string{"x"}, -1.0, 20, 1e-17, false, "", false)
		require.NoError(t, err)

		out := runHistogram(t, tr, []float64{-1.0, 0.0, 1e-17})
		assert.Equal(t, int64(3), sumHistogramCounts(t, out))
	})

	t.Run("auto rounding to nbins", func(t *testing.T) {
		tr, err := NewTransformerHistogram([]string{"x"}, 0.0, 20, 0.0, true, "", false)
		require.NoError(t, err)

		out := runHistogram(t, tr, []float64{-1.0, 0.0, 1e-17})
		assert.Equal(t, int64(3), sumHistogramCounts(t, out))
	})

	// Subnormal range where float64(nbins)/(hi-lo) overflows to +Inf.
	t.Run("non-auto subnormal range mul overflow", func(t *testing.T) {
		tr, err := NewTransformerHistogram([]string{"x"}, 0.0, 20, 1e-320, false, "", false)
		require.NoError(t, err)

		out := runHistogram(t, tr, []float64{0.0, 5e-321, 1e-320})
		assert.Equal(t, int64(3), sumHistogramCounts(t, out))
	})

	// Direct boundary checks for NaN and 0 * +Inf so results do not depend on
	// architecture-specific float-to-int NaN conversion (arm64 vs amd64).
	t.Run("direct NaN and inf bin index guards", func(t *testing.T) {
		assert.Equal(t, int64(0), histogramBinIndex(0.0, 0.0, math.Inf(1), 20))
		assert.Equal(t, int64(0), histogramBinIndex(1.0, 0.0, math.NaN(), 20))
		assert.Equal(t, int64(19), histogramBinIndex(5e-321, 0.0, math.Inf(1), 20))
	})
}
