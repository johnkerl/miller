package utils

import (
	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/input"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// IngestFileToSlice reads all records from a file into memory. This is for
// verbs such as join and join-asof which hold their left file in memory.
//
// Note: this logic is very similar to that in stream.go, which is what
// processes the main/right files.
func IngestFileToSlice(
	fileName string,
	readerOptions *cli.TReaderOptions,
) ([]*types.RecordAndContext, error) {
	// TODO: perhaps increase recordsPerBatch
	recordReader, err := input.Create(readerOptions, 1)
	if err != nil {
		return nil, err
	}

	// Since Go is concurrent, the context struct needs to be duplicated and
	// passed through the channels along with each record.
	initialContext := types.NewNilContext()
	initialContext.UpdateForStartOfFile(fileName)

	readerChannel := make(chan []*types.RecordAndContext, 2)
	errorChannel := make(chan error, 1)
	downstreamDoneChannel := make(chan bool, 1)

	go recordReader.Read([]string{fileName}, *initialContext, readerChannel, errorChannel, downstreamDoneChannel)

	recordsAndContexts := []*types.RecordAndContext{}
	for {
		select {

		case err := <-errorChannel:
			return nil, err

		case batch := <-readerChannel:
			for _, recordAndContext := range batch {
				if recordAndContext.EndOfStream {
					// The record-reader may have sent an error (e.g. the file
					// is missing or unreadable) immediately before its end-of-stream
					// marker. Since those are separate channels, the select can see
					// the end-of-stream marker first -- so, check the error channel
					// before declaring the ingest complete.
					select {
					case err := <-errorChannel:
						return nil, err
					default:
						return recordsAndContexts, nil
					}
				}
				// The record is nil if e.g. the only payload is OutputString
				if recordAndContext.Record != nil {
					recordsAndContexts = append(recordsAndContexts, recordAndContext)
				}
			}
		}
	}
}
