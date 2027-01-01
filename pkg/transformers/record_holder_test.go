package transformers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func runChainForTest(n int, recordTransformers ...RecordTransformer) <-chan []*types.RecordAndContext {
	input := make([]*types.RecordAndContext, 0, n+1)
	context := types.NewContext()
	for i := range n {
		record := mlrval.NewMlrmapAsRecord()
		record.PutReference("i", mlrval.FromInt(int64(i)))
		context.UpdateForInputRecord()
		input = append(input, types.NewRecordAndContext(record, context))
	}
	input = append(input, types.NewEndOfStreamMarker(context))

	readerChannel := make(chan []*types.RecordAndContext, 1)
	writerChannel := make(chan []*types.RecordAndContext, 1)
	readerChannel <- input
	ChainTransformer(readerChannel, make(chan bool, 1), recordTransformers, writerChannel,
		make(chan error, 1), cli.DefaultOptions())
	return writerChannel
}

// Records held until end of stream should go downstream in batches of the usual
// size, not all at once.
func TestHeldRecordsAreEmittedInBatches(t *testing.T) {
	const n = 3*cli.DEFAULT_RECORDS_PER_BATCH + 7

	tac, err := NewTransformerTac()
	assert.Nil(t, err)
	writerChannel := runChainForTest(n, tac)

	next := int64(n - 1)
	for {
		batch := <-writerChannel
		assert.LessOrEqual(t, len(batch), cli.DEFAULT_RECORDS_PER_BATCH+1)
		for _, recordAndContext := range batch {
			if recordAndContext.EndOfStream {
				assert.Equal(t, int64(-1), next)
				return
			}
			i, ok := recordAndContext.Record.Get("i").GetIntValue()
			assert.True(t, ok)
			assert.Equal(t, next, i)
			assert.Equal(t, next+1, recordAndContext.Context.NR)
			next--
		}
	}
}

// Each head tells the verb before it that it's done, and passes on the same from the
// verb after it. That mustn't block when the verb before it is busy sending.
func TestHeldRecordsThenSeveralHeads(t *testing.T) {
	tac, err := NewTransformerTac()
	assert.Nil(t, err)
	chain := []RecordTransformer{tac}
	for _, n := range []int64{10, 5, 2} {
		head, err := NewTransformerHead(n, nil)
		assert.Nil(t, err)
		chain = append(chain, head)
	}
	writerChannel := runChainForTest(20*cli.DEFAULT_RECORDS_PER_BATCH, chain...)

	count := 0
	timeout := time.After(10 * time.Second)
	for {
		select {
		case batch := <-writerChannel:
			for _, recordAndContext := range batch {
				if recordAndContext.EndOfStream {
					assert.Equal(t, 2, count)
					return
				}
				count++
			}
		case <-timeout:
			t.Fatal("deadlock")
		}
	}
}
