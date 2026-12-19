package bifs

import (
	"math"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/stretchr/testify/assert"
)

func TestGetPercentileLinearlyInterpolatedBounds(t *testing.T) {
	arr := []*mlrval.Mlrval{
		mlrval.FromInt(10),
		mlrval.FromInt(20),
		mlrval.FromInt(30),
	}

	// Standard in-range cases remain unchanged.
	assert.Equal(t, "10", GetPercentileLinearlyInterpolated(arr, len(arr), 0).String())
	assert.Equal(t, "20", GetPercentileLinearlyInterpolated(arr, len(arr), 50).String())
	assert.Equal(t, "30", GetPercentileLinearlyInterpolated(arr, len(arr), 100).String())

	// p > 100 and +Inf clamp to the upper element rather than panicking out of range.
	assert.Equal(t, "30", GetPercentileLinearlyInterpolated(arr, len(arr), 101).String())
	assert.Equal(t, "30", GetPercentileLinearlyInterpolated(arr, len(arr), 150).String())
	assert.Equal(t, "30", GetPercentileLinearlyInterpolated(arr, len(arr), 1e30).String())
	assert.Equal(t, "30", GetPercentileLinearlyInterpolated(arr, len(arr), math.Inf(1)).String())

	// p < 0 and -Inf clamp to the lower element.
	assert.Equal(t, "10", GetPercentileLinearlyInterpolated(arr, len(arr), -10).String())
	assert.Equal(t, "10", GetPercentileLinearlyInterpolated(arr, len(arr), math.Inf(-1)).String())

	// NaN returns NaN rather than indexing with a negative integer conversion.
	nanRes := GetPercentileLinearlyInterpolated(arr, len(arr), math.NaN())
	f, ok := nanRes.GetFloatValue()
	assert.True(t, ok)
	assert.True(t, math.IsNaN(f))

	// Single-element array works for all percentiles including out-of-range and NaN.
	single := []*mlrval.Mlrval{mlrval.FromInt(42)}
	assert.Equal(t, "42", GetPercentileLinearlyInterpolated(single, 1, 150).String())
	assert.Equal(t, "42", GetPercentileLinearlyInterpolated(single, 1, -10).String())
}

func TestGetPercentileNonInterpolatedOverflowAndNaN(t *testing.T) {
	arr := []*mlrval.Mlrval{
		mlrval.FromInt(10),
		mlrval.FromInt(20),
		mlrval.FromInt(30),
	}

	// Huge positive p / +Inf must clamp to the upper element (not wrap via int overflow).
	assert.Equal(t, "30", GetPercentileNonInterpolated(arr, len(arr), 150).String())
	assert.Equal(t, "30", GetPercentileNonInterpolated(arr, len(arr), 1e30).String())
	assert.Equal(t, "30", GetPercentileNonInterpolated(arr, len(arr), math.Inf(1)).String())

	// Negative p / -Inf clamp to the lower element.
	assert.Equal(t, "10", GetPercentileNonInterpolated(arr, len(arr), -10).String())
	assert.Equal(t, "10", GetPercentileNonInterpolated(arr, len(arr), math.Inf(-1)).String())

	// NaN returns NaN.
	nanRes := GetPercentileNonInterpolated(arr, len(arr), math.NaN())
	f, ok := nanRes.GetFloatValue()
	assert.True(t, ok)
	assert.True(t, math.IsNaN(f))
}
