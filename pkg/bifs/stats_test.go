package bifs

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

func stats_test_array(n int) *mlrval.Mlrval {
	a := make([]*mlrval.Mlrval, n)
	for i := range n {
		a[i] = mlrval.FromInt(int64(i))
	}
	return mlrval.FromArray(a)
}

func array_to_map_for_test(a *mlrval.Mlrval) *mlrval.Mlrval {
	array := a.AcquireArrayValue()
	m := mlrval.NewMlrmap()
	for i := range array {
		key := fmt.Sprint(i)
		val := array[i]
		m.PutCopy(key, val)
	}
	return mlrval.FromMap(m)
}

func TestBIF_count(t *testing.T) {
	// Needs array or map
	input := mlrval.FromInt(3)
	output := BIF_count(input)
	assert.True(t, output.IsError())

	for n := range 5 {
		input = stats_test_array(n)
		assert.True(t, mlrval.Equals(BIF_count(input), mlrval.FromInt(int64(n))))

		input = array_to_map_for_test(input)
		assert.True(t, mlrval.Equals(BIF_count(input), mlrval.FromInt(int64(n))))
	}
}

func TestBIF_distinct_count(t *testing.T) {
	// Needs array or map
	input := mlrval.FromInt(3)
	output := BIF_count(input)
	assert.True(t, output.IsError())

	input = mlrval.FromArray([]*mlrval.Mlrval{
		mlrval.FromInt(1),
		mlrval.FromInt(2),
		mlrval.FromInt(3),
		mlrval.FromInt(1),
		mlrval.FromInt(2),
	})
	assert.True(t, mlrval.Equals(BIF_distinct_count(input), mlrval.FromInt(3)))

	input = array_to_map_for_test(input)
	assert.True(t, mlrval.Equals(BIF_distinct_count(input), mlrval.FromInt(3)))
}

func TestBIF_null_count(t *testing.T) {
	// Needs array or map
	input := mlrval.FromInt(3)
	output := BIF_count(input)
	assert.True(t, output.IsError())

	input = mlrval.FromArray([]*mlrval.Mlrval{
		mlrval.FromInt(1),
		mlrval.FromString("two"),
		mlrval.FromString(""), // this counts
		mlrval.FromAnonymousError(),
		mlrval.ABSENT,
		mlrval.NULL, // this counts
	})
	assert.True(t, mlrval.Equals(BIF_null_count(input), mlrval.FromInt(2)))

	input = array_to_map_for_test(input)
	assert.True(t, mlrval.Equals(BIF_null_count(input), mlrval.FromInt(2)))

}

func TestBIF_mode_and_antimode(t *testing.T) {
	// Needs array or map
	input := mlrval.FromInt(3)
	output := BIF_count(input)
	assert.True(t, output.IsError())

	// Empty array
	input = mlrval.FromArray([]*mlrval.Mlrval{})
	assert.True(t, mlrval.Equals(BIF_mode(input), mlrval.VOID))
	assert.True(t, mlrval.Equals(BIF_antimode(input), mlrval.VOID))

	// Empty map
	input = array_to_map_for_test(input)
	assert.True(t, mlrval.Equals(BIF_mode(input), mlrval.VOID))
	assert.True(t, mlrval.Equals(BIF_antimode(input), mlrval.VOID))

	// Clear winner as array
	input = mlrval.FromArray([]*mlrval.Mlrval{
		mlrval.FromInt(1),
		mlrval.FromInt(2),
		mlrval.FromInt(3),
		mlrval.FromInt(1),
		mlrval.FromInt(1),
		mlrval.FromInt(2),
	})
	assert.True(t, mlrval.Equals(BIF_mode(input), mlrval.FromInt(1)))
	assert.True(t, mlrval.Equals(BIF_antimode(input), mlrval.FromInt(3)))

	// Clear winner as map
	input = array_to_map_for_test(input)
	assert.True(t, mlrval.Equals(BIF_mode(input), mlrval.FromInt(1)))
	assert.True(t, mlrval.Equals(BIF_antimode(input), mlrval.FromInt(3)))

	// Ties as array -- first-found breaks the tie
	input = mlrval.FromArray([]*mlrval.Mlrval{
		mlrval.FromInt(1),
		mlrval.FromInt(1),
		mlrval.FromInt(1),
		mlrval.FromInt(2),
		mlrval.FromInt(2),
		mlrval.FromInt(2),
	})
	assert.True(t, mlrval.Equals(BIF_mode(input), mlrval.FromInt(1)))
	assert.True(t, mlrval.Equals(BIF_antimode(input), mlrval.FromInt(1)))

	// Clear winner as map
	input = array_to_map_for_test(input)
	assert.True(t, mlrval.Equals(BIF_mode(input), mlrval.FromInt(1)))
	assert.True(t, mlrval.Equals(BIF_antimode(input), mlrval.FromInt(1)))
}

func TestBIF_sum(t *testing.T) {
	// Needs array or map
	input := mlrval.FromInt(3)
	output := BIF_count(input)
	assert.True(t, output.IsError())

	// TODO: test empty array/map
	for n := 1; n < 5; n++ {
		input = stats_test_array(n)
		var isum1 int64
		var isum2 int64
		var isum3 int64
		var isum4 int64
		for _, e := range input.AcquireArrayValue() {
			v := e.AcquireIntValue()
			isum1 += v
			isum2 += v * v
			isum3 += v * v * v
			isum4 += v * v * v * v
		}
		assert.True(t, mlrval.Equals(BIF_sum(input), mlrval.FromInt(isum1)))
		assert.True(t, mlrval.Equals(BIF_sum2(input), mlrval.FromInt(isum2)))
		assert.True(t, mlrval.Equals(BIF_sum3(input), mlrval.FromInt(isum3)))
		assert.True(t, mlrval.Equals(BIF_sum4(input), mlrval.FromInt(isum4)))

		input = array_to_map_for_test(input)
		assert.True(t, mlrval.Equals(BIF_sum(input), mlrval.FromInt(isum1)))
		assert.True(t, mlrval.Equals(BIF_sum2(input), mlrval.FromInt(isum2)))
		assert.True(t, mlrval.Equals(BIF_sum3(input), mlrval.FromInt(isum3)))
		assert.True(t, mlrval.Equals(BIF_sum4(input), mlrval.FromInt(isum4)))
	}
}

// More easily tested (much lower keystroking) within the regression-test framework:

// BIF_mean
// BIF_meaneb
// BIF_variance
// BIF_stddev
// BIF_skewness
// BIF_kurtosis

// BIF_min
// BIF_max

// BIF_minlen
// BIF_maxlen

// BIF_median
// BIF_median_with_options
// BIF_percentile
// BIF_percentile_with_options
// BIF_percentiles
// BIF_percentiles_with_options

// BIF_sort_collection

func TestBIF_moments_non_numeric_elements(t *testing.T) {
	momentFuncs := []struct {
		name string
		fn   func(*mlrval.Mlrval) *mlrval.Mlrval
	}{
		{"variance", BIF_variance},
		{"stddev", BIF_stddev},
		{"meaneb", BIF_meaneb},
		{"skewness", BIF_skewness},
		{"kurtosis", BIF_kurtosis},
	}

	inputs := []*mlrval.Mlrval{
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.FromInt(1), mlrval.FromString("a")}),
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.FromString("a"), mlrval.FromInt(1)}),
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.FromString("a")}),
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.FromInt(1), mlrval.TRUE}),
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.NULL, mlrval.VOID}),
		mlrval.FromArray([]*mlrval.Mlrval{mlrval.FromInt(1), mlrval.FromAnonymousError()}),
	}

	for _, mf := range momentFuncs {
		for _, arr := range inputs {
			out := mf.fn(arr)
			assert.True(t, out.IsError(), "%s(%s) should return error", mf.name, arr.String())

			m := array_to_map_for_test(arr)
			outMap := mf.fn(m)
			assert.True(t, outMap.IsError(), "%s(%s) should return error", mf.name, m.String())
		}
	}
}

func TestBIF_finalize_moments_propagate_error(t *testing.T) {
	errVal := mlrval.FromAnonymousError()
	n2 := mlrval.FromInt(2)
	z := mlrval.FromInt(0)

	assert.Same(t, errVal, BIF_finalize_variance(n2, errVal, z))
	assert.Same(t, errVal, BIF_finalize_variance(n2, z, errVal))

	assert.Same(t, errVal, BIF_finalize_stddev(n2, errVal, z))
	assert.Same(t, errVal, BIF_finalize_stddev(n2, z, errVal))

	assert.Same(t, errVal, BIF_finalize_mean_eb(n2, errVal, z))
	assert.Same(t, errVal, BIF_finalize_mean_eb(n2, z, errVal))

	assert.Same(t, errVal, BIF_finalize_skewness(n2, errVal, z, z))
	assert.Same(t, errVal, BIF_finalize_skewness(n2, z, errVal, z))
	assert.Same(t, errVal, BIF_finalize_skewness(n2, z, z, errVal))

	assert.Same(t, errVal, BIF_finalize_kurtosis(n2, errVal, z, z, z))
	assert.Same(t, errVal, BIF_finalize_kurtosis(n2, z, errVal, z, z))
	assert.Same(t, errVal, BIF_finalize_kurtosis(n2, z, z, errVal, z))
	assert.Same(t, errVal, BIF_finalize_kurtosis(n2, z, z, z, errVal))
}

func TestBIF_median_and_percentile_with_output_array_option(t *testing.T) {
	arr := mlrval.FromArray([]*mlrval.Mlrval{
		mlrval.FromInt(10),
		mlrval.FromInt(20),
		mlrval.FromInt(30),
	})

	for _, key := range []string{"oa", "output_array_not_map"} {
		optsMap := mlrval.NewMlrmap()
		optsMap.PutReference(key, mlrval.TRUE)
		opts := mlrval.FromMap(optsMap)

		gotMedian := BIF_median_with_options(arr, opts)
		assert.True(t, mlrval.Equals(gotMedian, mlrval.FromInt(20)), "median with %s=true", key)

		gotPct := BIF_percentile_with_options(arr, mlrval.FromInt(50), opts)
		assert.True(t, mlrval.Equals(gotPct, mlrval.FromInt(20)), "percentile with %s=true", key)
	}

	// Non-boolean oa option still returns a type error.
	badOptsMap := mlrval.NewMlrmap()
	badOptsMap.PutReference("oa", mlrval.FromString("not-a-bool"))
	badOpts := mlrval.FromMap(badOptsMap)
	assert.True(t, BIF_median_with_options(arr, badOpts).IsError())
	assert.True(t, BIF_percentile_with_options(arr, mlrval.FromInt(50), badOpts).IsError())
}
