package transformers

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// Verbs which write files, or have end blocks, must not tell the record-reader
// to stop early when a downstream 'head' has seen enough records.
func TestDownstreamDoneForwarding(t *testing.T) {
	dir := t.TempDir()
	redirect := ` > "` + filepath.ToSlash(filepath.Join(dir, "out")) + `", `

	cases := []struct {
		name        string
		args        []string
		wantForward bool
	}{
		{"put assignment", []string{"put", `$y = $x + 1`}, true},
		{"put emit to record stream", []string{"put", "-q", `emit mapsum($*, {"y": 1})`}, true},
		{"put print", []string{"put", `print $x`}, true},
		{"filter", []string{"filter", `$x > 0`}, true},
		{"put end block", []string{"put", `@sum += $x; end { emit @sum }`}, false},
		{"put tee redirect", []string{"put", `tee` + redirect + `$*`}, false},
		{"put emit redirect", []string{"put", `emit` + redirect + `$*`}, false},
		{"put print redirect", []string{"put", `print` + redirect + `$x`}, false},
		{"put dump redirect", []string{"put", `dump` + redirect + `$*`}, false},
		{"put redirect in function", []string{"put", `subr s(map m) { tee` + redirect + `$* } call s($*)`}, false},
		{"filter end block", []string{"filter", `@sum += $x; end { emit @sum } true`}, false},
		{"tee", []string{"tee", filepath.Join(dir, "tee")}, false},
		{"split", []string{"split", "-n", "2", "-v", "--prefix", filepath.Join(dir, "split")}, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			options := cli.DefaultOptions()
			require.NoError(t, cli.FinalizeWriterOptions(&options.WriterOptions))
			setup := LookUp(tc.args[0])
			require.NotNil(t, setup)
			argi := 0
			tr, err := setup.ParseCLIFunc(&argi, len(tc.args), tc.args, options, true)
			require.NoError(t, err)

			inDone := make(chan bool, 1)
			outDone := make(chan bool, 1)
			inDone <- true

			context := types.NewContext()
			record := mlrval.NewMlrmapAsRecord()
			record.PutCopy("x", mlrval.FromInt(3))
			var outputs []*types.RecordAndContext
			require.NoError(t, tr.Transform(types.NewRecordAndContext(record, context), &outputs, inDone, outDone))
			require.NoError(t, tr.Transform(types.NewEndOfStreamMarker(context), &outputs, inDone, outDone))

			assert.Empty(t, inDone, "the flag should always be read, to unblock the sender")
			assert.Equal(t, tc.wantForward, len(outDone) == 1)
		})
	}
}
