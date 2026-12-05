package transformers

import (
	"math"
	"testing"
)

func TestSec2GMTIntToNanoseconds(t *testing.T) {
	cases := []struct {
		preDivide float64
		input     int64
		want      int64
		wantOK    bool
	}{
		{1.0, 1700000000, 1700000000000000000, true},
		{1.0e3, 1700000000001, 1700000000001000000, true},
		{1.0e3, -1, -1000000, true},
		{1.0e6, 1700000000000001, 1700000000000001000, true},
		{1.0e9, 1700000000000000001, 1700000000000000001, true},
		{1.0e9, math.MaxInt64, math.MaxInt64, true},
		// Too large to scale to nanoseconds: the caller falls back to float.
		{1.0, 9999999999999, 0, false},
		{1.0e3, math.MinInt64, 0, false},
	}

	for _, tc := range cases {
		tr, err := NewTransformerSec2GMT("t", tc.preDivide, 0)
		if err != nil {
			t.Fatal(err)
		}
		got, ok := tr.intToNanoseconds(tc.input)
		if ok != tc.wantOK || (ok && got != tc.want) {
			t.Errorf(
				"intToNanoseconds(%d) with preDivide %g = (%d, %v); want (%d, %v)",
				tc.input, tc.preDivide, got, ok, tc.want, tc.wantOK,
			)
		}
	}
}
