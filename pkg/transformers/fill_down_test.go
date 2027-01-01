package transformers

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestFillDownGroupedStreamsRecords(t *testing.T) {
	args := []string{"fill-down", "-g", "site", "-f", "v"}
	argi := 0
	tr, err := transformerFillDownParseCLI(&argi, len(args), args, nil, true)
	require.NoError(t, err)

	ctx := types.NewContext()
	var outputs []*types.RecordAndContext
	for i, site := range []string{"A", "B", "A"} {
		rec := mlrval.NewMlrmapAsRecord()
		rec.PutCopy("site", mlrval.FromString(site))
		if i == 0 {
			rec.PutCopy("v", mlrval.FromInt(7))
		}
		ctx.UpdateForInputRecord()
		require.NoError(t, tr.Transform(types.NewRecordAndContext(rec, ctx), &outputs, nil, nil))
		require.Len(t, outputs, i+1)
	}
	require.Nil(t, outputs[1].Record.Get("v"))
	require.Equal(t, mlrval.FromInt(7), outputs[2].Record.Get("v"))
}
