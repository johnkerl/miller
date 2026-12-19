package cst

import (
	"sync"
	"testing"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/runtime"
	"github.com/johnkerl/miller/v6/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func evalDSLOnRecord(t *testing.T, dsl string, rec *mlrval.Mlrmap) *mlrval.Mlrmap {
	t.Helper()
	opts := cli.DefaultOptions()
	root := NewEmptyRoot(&opts.WriterOptions, DSLInstanceTypePut)
	_, err := root.Build([]string{dsl}, DSLInstanceTypePut, false, false, nil)
	require.NoError(t, err)

	state := runtime.NewEmptyState(opts, false)
	ctx := types.NewContext()
	state.Update(rec, ctx)

	outrec, err := root.ExecuteMainBlock(state)
	require.NoError(t, err)
	return outrec
}

func TestHOFSameNamedUDFsAcrossRoots(t *testing.T) {
	rec := mlrval.NewMlrmapAsRecord()
	rec.PutReference("a", mlrval.FromInt(1))

	// First CST root defines func f and passes it to apply/select/sort/any/every/reduce/fold.
	rec = evalDSLOnRecord(t, `
		func f(x) { return x + 1 }
		func p(x) { return x > 2 }
		func cmp(a, b) { return a <=> b }
		func acc(a, b) { return a + b }
		$y_apply  = apply([1, 2, 3], f);
		$y_select = select([1, 2, 3], p);
		$y_sort   = sort([3, 1, 2], cmp);
		$y_any    = any([1, 2, 3], p);
		$y_every  = every([1, 2, 3], p);
		$y_reduce = reduce([1, 2, 3], acc);
		$y_fold   = fold([1, 2, 3], acc, 0);
	`, rec)

	// Second CST root (like a chained `then put`) defines functions with the exact same names
	// but different bodies. None should hit cached state from the first root.
	rec = evalDSLOnRecord(t, `
		func f(x) { return x * 10 }
		func p(x) { return x < 2 }
		func cmp(a, b) { return b <=> a }
		func acc(a, b) { return a * b }
		$z_apply  = apply([1, 2, 3], f);
		$z_select = select([1, 2, 3], p);
		$z_sort   = sort([3, 1, 2], cmp);
		$z_any    = any([1, 2, 3], p);
		$z_every  = every([1, 2, 3], p);
		$z_reduce = reduce([2, 3, 4], acc);
		$z_fold   = fold([2, 3, 4], acc, 1);
	`, rec)

	assert.Equal(t, "[2, 3, 4]", rec.Get("y_apply").String())
	assert.Equal(t, "[10, 20, 30]", rec.Get("z_apply").String())

	assert.Equal(t, "[3]", rec.Get("y_select").String())
	assert.Equal(t, "[1]", rec.Get("z_select").String())

	assert.Equal(t, "[1, 2, 3]", rec.Get("y_sort").String())
	assert.Equal(t, "[3, 2, 1]", rec.Get("z_sort").String())

	assert.Equal(t, "true", rec.Get("y_any").String())
	assert.Equal(t, "true", rec.Get("z_any").String())

	assert.Equal(t, "false", rec.Get("y_every").String())
	assert.Equal(t, "false", rec.Get("z_every").String())

	assert.Equal(t, "6", rec.Get("y_reduce").String())
	assert.Equal(t, "24", rec.Get("z_reduce").String())

	assert.Equal(t, "6", rec.Get("y_fold").String())
	assert.Equal(t, "24", rec.Get("z_fold").String())
}

func TestHOFRedefinedUDFInREPL(t *testing.T) {
	opts := cli.DefaultOptions()
	root := NewEmptyRoot(&opts.WriterOptions, DSLInstanceTypeREPL).WithRedefinableUDFUDS()
	state := runtime.NewEmptyState(opts, false)
	rec := mlrval.NewMlrmapAsRecord()
	ctx := types.NewContext()
	state.Update(rec, ctx)

	_, err := root.Build([]string{`func g(x) { return x + 1 }; $first = apply([1, 2], g)`}, DSLInstanceTypeREPL, true, false, nil)
	require.NoError(t, err)
	_, err = root.ExecuteREPLImmediate(state)
	require.NoError(t, err)
	root.ResetForREPL()

	_, err = root.Build([]string{`func g(x) { return x * 100 }; $second = apply([1, 2], g)`}, DSLInstanceTypeREPL, true, false, nil)
	require.NoError(t, err)
	_, err = root.ExecuteREPLImmediate(state)
	require.NoError(t, err)

	assert.Equal(t, "[2, 3]", rec.Get("first").String())
	assert.Equal(t, "[100, 200]", rec.Get("second").String())
}

func TestHOFConcurrentExecution(t *testing.T) {
	var wg sync.WaitGroup
	errs := make(chan string, 2)

	run := func(dsl string, want string) {
		defer wg.Done()
		for range 50 {
			rec := mlrval.NewMlrmapAsRecord()
			rec = evalDSLOnRecord(t, dsl, rec)
			got := rec.Get("out").String()
			if got != want {
				errs <- got + " != " + want
				return
			}
		}
	}

	wg.Add(2)
	go run(`func h(x) { return x + 1 }; $out = apply([1, 2, 3], h)`, "[2, 3, 4]")
	go run(`func h(x) { return x * 10 }; $out = apply([1, 2, 3], h)`, "[10, 20, 30]")
	wg.Wait()
	close(errs)

	for msg := range errs {
		t.Fatal(msg)
	}
}
