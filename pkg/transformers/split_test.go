package transformers

import (
	"os"
	"path/filepath"
	"strings"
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

func TestSplitByBytes(t *testing.T) {
	for _, tc := range []struct {
		name   string
		flags  []string
		values []string
		want   []string
	}{
		{
			"CSV exact fit and repeated header",
			[]string{"--ocsv", "-b", "11"},
			[]string{"a,b", "AB", "c"},
			[]string{"v\n\"a,b\"\nAB\n", "v\nc\n"},
		},
		{
			"UTF-8 and CRLF",
			[]string{"-b", "10", "--ocsv", "--ors", "crlf"},
			[]string{"\u00e9", "zz"},
			[]string{"v\r\n\u00e9\r\n", "v\r\nzz\r\n"},
		},
		{
			"headerless multiline field",
			[]string{"-b", "8", "--ocsv", "--headerless-csv-output"},
			[]string{"a\nb", "x", "y"},
			[]string{"\"a\nb\"\nx\n", "y\n"},
		},
		{
			"record larger than the writer buffer",
			[]string{"-b", "8KiB"},
			[]string{strings.Repeat("x", 8189), "z"},
			[]string{"v=" + strings.Repeat("x", 8189) + "\n", "v=z\n"},
		},
		{"empty input", []string{"-b", "1MB"}, nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			args := append([]string{"split", "--folder", dir, "--prefix", "part", "--suffix", "txt", "-v"}, tc.flags...)
			argi := 0
			tr, err := transformerSplitParseCLI(&argi, len(args), args, cli.DefaultOptions(), true)
			require.NoError(t, err)
			var records []*mlrval.Mlrmap
			for _, value := range tc.values {
				rec := mlrval.NewMlrmapAsRecord()
				rec.PutCopy("v", mlrval.FromString(value))
				records = append(records, rec)
			}
			out := runTransformerOnRecords(t, tr, records)
			assert.Equal(t, records, out)
			files, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Len(t, files, len(tc.want))
			for i, expected := range tc.want {
				data, err := os.ReadFile(filepath.Join(dir, files[i].Name()))
				require.NoError(t, err)
				assert.Equal(t, expected, string(data))
			}
		})
	}
}

func TestSplitByBytesOversizedRecord(t *testing.T) {
	dir := t.TempDir()
	next := filepath.Join(dir, "split_2.csv")
	require.NoError(t, os.WriteFile(next, []byte("original"), 0600))
	args := []string{"split", "--ocsv", "-b", "5", "--folder", dir}
	argi := 0
	tr, err := transformerSplitParseCLI(&argi, len(args), args, cli.DefaultOptions(), true)
	require.NoError(t, err)
	ctx := types.NewContext()
	var out []*types.RecordAndContext
	for _, value := range []string{"ok", "too"} {
		rec := mlrval.NewMlrmapAsRecord()
		rec.PutCopy("v", mlrval.FromString(value))
		ctx.UpdateForInputRecord()
		err = tr.Transform(types.NewRecordAndContext(rec, ctx), &out, nil, nil)
		if value == "ok" {
			require.NoError(t, err)
		}
	}
	require.ErrorContains(t, err, "6 bytes")
	assert.ErrorContains(t, err, "5 bytes")
	data, err := os.ReadFile(filepath.Join(dir, "split_1.csv"))
	require.NoError(t, err)
	assert.Equal(t, "v\nok\n", string(data))
	data, err = os.ReadFile(next)
	require.NoError(t, err)
	assert.Equal(t, "original", string(data))
}

func TestSplitByBytesRejectsInvalidOptions(t *testing.T) {
	for _, flags := range [][]string{
		{"-b"}, {"-b", "0"}, {"-b", "-1"}, {"-b", "12x"}, {"-b", "9223372036854775807GB"},
		{"-b", "10", "-a"}, {"-b", "10", "-n", "2"}, {"-m", "2", "-b", "10"},
		{"-g", "v", "-b", "10"}, {"-b", "10", "--opprint"}, {"-b", "10", "--ojson"},
	} {
		t.Run(strings.Join(flags, " "), func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "unused")
			args := append([]string{"split", "--folder", dir}, flags...)
			for _, construct := range []bool{false, true} {
				argi := 0
				_, err := transformerSplitParseCLI(&argi, len(args), args, cli.DefaultOptions(), construct)
				require.ErrorContains(t, err, "-b")
			}
			assert.NoDirExists(t, dir)
		})
	}
}
