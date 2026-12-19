package transformers

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestSplitParseCLIRejectsNonPositiveCounts(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		wantFlag string
	}{
		{"size zero", []string{"split", "-n", "0"}, "-n"},
		{"size negative", []string{"split", "-n", "-2"}, "-n"},
		{"mod zero", []string{"split", "-m", "0"}, "-m"},
		{"mod negative", []string{"split", "-m", "-3"}, "-m"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, doConstruct := range []bool{false, true} {
				argi := 0
				opts := cli.DefaultOptions()
				tr, err := transformerSplitParseCLI(&argi, len(tc.args), tc.args, opts, doConstruct)
				require.Error(t, err)
				assert.Nil(t, tr)
				assert.Contains(t, err.Error(), tc.wantFlag+" must be positive")
			}
		})
	}
}

func TestNewTransformerSplitRejectsNonPositiveCounts(t *testing.T) {
	opts := cli.DefaultOptions()
	require.NoError(t, cli.FinalizeWriterOptions(&opts.WriterOptions))

	for _, n := range []int64{0, -1, -5} {
		outDir := filepath.Join(t.TempDir(), "should-not-exist-size")
		tr, err := NewTransformerSplit(n, false, true, nil, false, true, "_", false, "split", "dkvp", outDir, &opts.WriterOptions)
		require.Error(t, err)
		assert.Nil(t, tr)
		_, statErr := os.Stat(outDir)
		assert.True(t, os.IsNotExist(statErr), "invalid split count should not create output folder")

		outDirMod := filepath.Join(t.TempDir(), "should-not-exist-mod")
		tr, err = NewTransformerSplit(n, true, false, nil, false, true, "_", false, "split", "dkvp", outDirMod, &opts.WriterOptions)
		require.Error(t, err)
		assert.Nil(t, tr)
		_, statErr = os.Stat(outDirMod)
		assert.True(t, os.IsNotExist(statErr), "invalid split count should not create output folder")
	}

	// Group mode does not require positive n.
	tr, err := NewTransformerSplit(0, false, false, []string{"g"}, false, true, "_", false, "split", "dkvp", t.TempDir(), &opts.WriterOptions)
	require.NoError(t, err)
	require.NotNil(t, tr)
}

func TestSplitPositiveCountsWriteFiles(t *testing.T) {
	for _, flag := range []string{"-n", "-m"} {
		t.Run(flag, func(t *testing.T) {
			outDir := t.TempDir()
			opts := cli.DefaultOptions()
			args := []string{"split", flag, "2", "--folder", outDir, "--prefix", "part"}
			argi := 0
			tr, err := transformerSplitParseCLI(&argi, len(args), args, opts, true)
			require.NoError(t, err)

			ctx := types.NewContext()
			inDone := make(chan bool, 1)
			outDone := make(chan bool, 1)
			var outputs []*types.RecordAndContext
			for i := int64(1); i <= 3; i++ {
				rec := mlrval.NewMlrmapAsRecord()
				rec.PutCopy("i", mlrval.FromInt(i))
				ctx.UpdateForInputRecord()
				require.NoError(t, tr.Transform(types.NewRecordAndContext(rec, ctx), &outputs, inDone, outDone))
			}
			require.NoError(t, tr.Transform(types.NewEndOfStreamMarker(ctx), &outputs, inDone, outDone))

			_, err1 := os.Stat(filepath.Join(outDir, "part_1.dkvp"))
			_, err2 := os.Stat(filepath.Join(outDir, "part_2.dkvp"))
			assert.NoError(t, err1)
			assert.NoError(t, err2)
		})
	}
}
