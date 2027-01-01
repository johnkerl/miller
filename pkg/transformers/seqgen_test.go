package transformers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func collectProduceStreamBounded(t *testing.T, tr *TransformerSeqgen, maxRecords int) []*mlrval.Mlrval {
	t.Helper()
	outCh := make(chan []*types.RecordAndContext, 4)
	inDone := make(chan bool, 1)
	outDone := make(chan bool, 1)

	done := make(chan struct{})
	go func() {
		tr.ProduceStream(outCh, inDone, outDone)
		close(done)
	}()

	var values []*mlrval.Mlrval
	exceeded := false
	for {
		batch := <-outCh
		eos := false
		for _, rac := range batch {
			if rac.EndOfStream {
				eos = true
				break
			}
			if !exceeded {
				values = append(values, rac.Record.Get("i").Copy())
				if len(values) > maxRecords {
					exceeded = true
					inDone <- true
				}
			}
		}
		if eos {
			break
		}
	}
	<-done
	if exceeded {
		t.Fatalf("ProduceStream did not terminate within %d records (stalled counter)", maxRecords)
	}
	return values
}

func collectTransformBounded(t *testing.T, tr *TransformerSeqgen) []*mlrval.Mlrval {
	t.Helper()
	ctx := types.NewContext()
	inDone := make(chan bool, 1)
	outDone := make(chan bool, 1)

	var outputs []*types.RecordAndContext
	errCh := make(chan error, 1)
	go func() {
		errCh <- tr.Transform(types.NewEndOfStreamMarker(ctx), &outputs, inDone, outDone)
	}()

	select {
	case err := <-errCh:
		require.NoError(t, err)
	case <-time.After(250 * time.Millisecond):
		inDone <- true
		<-errCh
		t.Fatalf("Transform did not terminate (stalled counter)")
	}

	var values []*mlrval.Mlrval
	for _, rac := range outputs {
		if !rac.EndOfStream {
			values = append(values, rac.Record.Get("i").Copy())
		}
	}
	return values
}

func TestSeqgenStopsWhenStepStalls(t *testing.T) {
	cases := []struct {
		name  string
		start string
		stop  string
		step  string
		want  []string
	}{
		{
			name:  "immediate positive stall",
			start: "1e20",
			stop:  "2e20",
			step:  "1.0",
			want:  []string{"1e20"},
		},
		{
			name:  "immediate negative stall",
			start: "-1e20",
			stop:  "-2e20",
			step:  "-1.0",
			want:  []string{"-1e20"},
		},
		{
			name:  "mid-sequence positive stall at 2^53",
			start: "9007199254740990.0",
			stop:  "9007199254740996.0",
			step:  "1.0",
			want:  []string{"9007199254740990.0", "9007199254740991", "9007199254740992"},
		},
		{
			name:  "mid-sequence negative stall at -2^53",
			start: "-9007199254740990.0",
			stop:  "-9007199254740996.0",
			step:  "-1.0",
			want:  []string{"-9007199254740990.0", "-9007199254740991", "-9007199254740992"},
		},
		{
			name:  "int start with sub-ULP float step does not step backwards",
			start: "9007199254740993",
			stop:  "9007199254740995",
			step:  "0.25",
			want:  []string{"9007199254740993"},
		},
		{
			name:  "int64 max stop does not loop on float promotion",
			start: "9223372036854775806",
			stop:  "9223372036854775807",
			step:  "1",
			want:  []string{"9223372036854775806", "9223372036854775807"},
		},
		{
			name:  "normal ascending sequence",
			start: "1",
			stop:  "3",
			step:  "1",
			want:  []string{"1", "2", "3"},
		},
		{
			name:  "normal descending sequence",
			start: "3",
			stop:  "1",
			step:  "-1",
			want:  []string{"3", "2", "1"},
		},
		{
			name:  "zero step single value",
			start: "5",
			stop:  "5",
			step:  "0",
			want:  []string{"5"},
		},
		{
			name:  "empty sequence",
			start: "5",
			stop:  "1",
			step:  "1",
			want:  []string{},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name+"/ProduceStream", func(t *testing.T) {
			tr, err := NewTransformerSeqgen("i", tc.start, tc.stop, tc.step)
			require.NoError(t, err)
			got := collectProduceStreamBounded(t, tr, 10)
			gotStrings := make([]string, len(got))
			for idx, mv := range got {
				gotStrings[idx] = mv.String()
			}
			assert.Equal(t, tc.want, gotStrings)
		})

		t.Run(tc.name+"/Transform", func(t *testing.T) {
			tr, err := NewTransformerSeqgen("i", tc.start, tc.stop, tc.step)
			require.NoError(t, err)
			got := collectTransformBounded(t, tr)
			gotStrings := make([]string, len(got))
			for idx, mv := range got {
				gotStrings[idx] = mv.String()
			}
			assert.Equal(t, tc.want, gotStrings)
		})
	}
}
