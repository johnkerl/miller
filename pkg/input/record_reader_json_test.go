package input

import (
	"io"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// Records in an outermost array go downstream before the end of the array is
// read.
func TestRecordReaderJSON_StreamsOutermostArray(t *testing.T) {
	readerOptions := cli.DefaultReaderOptions()
	reader, err := NewRecordReaderJSON(&readerOptions, 1)
	assert.NoError(t, err)

	ctx := types.Context{}
	readerChannel := make(chan []*types.RecordAndContext, 4)
	errorChannel := make(chan error, 1)

	pipeReader, pipeWriter := io.Pipe()
	defer func() { _ = pipeWriter.Close() }()
	go reader.processHandle(pipeReader, "(test)", &ctx, readerChannel, errorChannel, nil)
	go func() {
		_, _ = pipeWriter.Write([]byte(`[{"x": 1}, {"x": 2},`))
	}()

	for _, want := range []string{"1", "2"} {
		select {
		case records := <-readerChannel:
			assert.Len(t, records, 1)
			assert.Equal(t, "x", records[0].Record.Head.Key)
			assert.Equal(t, want, records[0].Record.Head.Value.String())
		case <-time.After(5 * time.Second):
			t.Fatal("no record before the end of the array")
		}
	}
}
