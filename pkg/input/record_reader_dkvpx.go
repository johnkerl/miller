// RecordReaderDKVPX reads DKVPX format: IFS-delimited (default comma) key=value
// pairs (default pair separator "=") with CSV-style quoting. It uses the dkvpx
// package for parsing.
package input

import (
	"fmt"
	"io"
	"unicode/utf8"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/dkvpx"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

type RecordReaderDKVPX struct {
	readerOptions   *cli.TReaderOptions
	recordsPerBatch int64
	ifs             rune // The dkvpx reader requires single-character IFS
	ips             rune // The dkvpx reader requires single-character IPS
	errorTracker    *inputErrorTracker
}

func NewRecordReaderDKVPX(
	readerOptions *cli.TReaderOptions,
	recordsPerBatch int64,
) (*RecordReaderDKVPX, error) {
	if readerOptions.IRS != "\n" && readerOptions.IRS != "\r\n" {
		return nil, fmt.Errorf("for DKVPX, IRS cannot be altered; LF vs CR/LF is autodetected")
	}
	if utf8.RuneCountInString(readerOptions.IFS) != 1 {
		return nil, fmt.Errorf("for DKVPX, IFS can only be a single character")
	}
	if utf8.RuneCountInString(readerOptions.IPS) != 1 {
		return nil, fmt.Errorf("for DKVPX, IPS can only be a single character")
	}
	ifs, _ := utf8.DecodeRuneInString(readerOptions.IFS)
	ips, _ := utf8.DecodeRuneInString(readerOptions.IPS)
	return &RecordReaderDKVPX{
		readerOptions:   readerOptions,
		recordsPerBatch: recordsPerBatch,
		ifs:             ifs,
		ips:             ips,
	}, nil
}

func (reader *RecordReaderDKVPX) Read(
	filenames []string,
	context types.Context,
	readerChannel chan<- []*types.RecordAndContext,
	errorChannel chan error,
	downstreamDoneChannel <-chan bool,
) {
	reader.errorTracker = newInputErrorTracker(reader.readerOptions.MaxInputErrors)
	if filenames != nil {
		if len(filenames) == 0 {
			handle, err := lib.OpenStdin(
				reader.readerOptions.Prepipe,
				reader.readerOptions.PrepipeIsRaw,
				reader.readerOptions.FileInputEncoding,
			)
			if err != nil {
				reader.errorTracker.report(err, errorChannel)
			} else {
				reader.processHandle(handle, "(stdin)", &context, readerChannel, errorChannel, downstreamDoneChannel)
			}
		} else {
			for _, filename := range filenames {
				handle, err := lib.OpenFileForRead(
					filename,
					reader.readerOptions.Prepipe,
					reader.readerOptions.PrepipeIsRaw,
					reader.readerOptions.FileInputEncoding,
				)
				if err != nil {
					if reader.errorTracker.report(err, errorChannel) {
						break
					}
				} else {
					reader.processHandle(handle, filename, &context, readerChannel, errorChannel, downstreamDoneChannel)
					_ = handle.Close()
					if reader.errorTracker.shouldStop() {
						break
					}
				}
			}
		}
	}
	reader.errorTracker.finish(errorChannel)
	readerChannel <- types.NewEndOfStreamMarkerList(&context)
}

func (reader *RecordReaderDKVPX) processHandle(
	handle io.Reader,
	filename string,
	context *types.Context,
	readerChannel chan<- []*types.RecordAndContext,
	errorChannel chan<- error,
	downstreamDoneChannel <-chan bool,
) {
	if reader.errorTracker == nil {
		reader.errorTracker = newInputErrorTracker(reader.readerOptions.MaxInputErrors)
	}
	context.UpdateForStartOfFile(filename)
	recordsPerBatch := reader.recordsPerBatch

	dkvpxReader := dkvpx.NewReader(NewBOMStrippingReader(handle))
	dkvpxReader.Comma = reader.ifs
	dkvpxReader.Equals = reader.ips
	if reader.readerOptions.CommentHandling != cli.CommentsAreData &&
		len(reader.readerOptions.CommentString) == 1 {
		dkvpxReader.Comment = rune(reader.readerOptions.CommentString[0])
	}

	dkvpxRecordsChannel := make(chan []*lib.OrderedMap[string], recordsPerBatch)
	scannerStop := make(chan struct{})
	scannerDone := make(chan struct{})
	go func() {
		defer close(scannerDone)
		channelizedDKVPXRecordScanner(dkvpxReader, dkvpxRecordsChannel, downstreamDoneChannel, scannerStop,
			errorChannel, reader.errorTracker, recordsPerBatch)
	}()

	for {
		recordsAndContexts, eof := reader.getRecordBatch(dkvpxRecordsChannel, errorChannel, context)
		if len(recordsAndContexts) > 0 {
			readerChannel <- recordsAndContexts
		}
		if eof {
			break
		}
	}
	close(scannerStop)
	<-scannerDone
}

func channelizedDKVPXRecordScanner(
	dkvpxReader *dkvpx.Reader,
	dkvpxRecordsChannel chan<- []*lib.OrderedMap[string],
	downstreamDoneChannel <-chan bool,
	stopScanner <-chan struct{},
	errorChannel chan<- error,
	errorTracker *inputErrorTracker,
	recordsPerBatch int64,
) {
	i := int64(0)
	done := false

	dkvpxRecords := make([]*lib.OrderedMap[string], 0, recordsPerBatch)

	for {
		select {
		case <-stopScanner:
			close(dkvpxRecordsChannel)
			return
		default:
		}

		i++

		dkvpxRecord, err := dkvpxReader.Read()
		if lib.IsEOF(err) {
			break
		}
		if err != nil {
			errorTracker.report(err, errorChannel)
			break
		}

		dkvpxRecords = append(dkvpxRecords, dkvpxRecord)

		if i%recordsPerBatch == 0 {
			select {
			case <-downstreamDoneChannel:
				done = true
			case <-stopScanner:
				close(dkvpxRecordsChannel)
				return
			default:
			}
			if done {
				break
			}
			select {
			case dkvpxRecordsChannel <- dkvpxRecords:
			case <-stopScanner:
				close(dkvpxRecordsChannel)
				return
			}
			dkvpxRecords = make([]*lib.OrderedMap[string], 0, recordsPerBatch)
		}

		if done {
			break
		}
	}
	select {
	case dkvpxRecordsChannel <- dkvpxRecords:
	case <-stopScanner:
		close(dkvpxRecordsChannel)
		return
	}
	close(dkvpxRecordsChannel)
}

func (reader *RecordReaderDKVPX) getRecordBatch(
	dkvpxRecordsChannel <-chan []*lib.OrderedMap[string],
	errorChannel chan<- error,
	context *types.Context,
) ([]*types.RecordAndContext, bool) {
	recordsAndContexts := []*types.RecordAndContext{}
	dedupeFieldNames := reader.readerOptions.DedupeFieldNames

	dkvpxRecords, more := <-dkvpxRecordsChannel
	if !more {
		return recordsAndContexts, true
	}

	nfields := 0
	for _, omap := range dkvpxRecords {
		nfields += int(omap.FieldCount)
	}
	arena := mlrval.NewRecordArena(nfields)

	for _, omap := range dkvpxRecords {
		record := arena.NewRecord()

		for pe := omap.Head; pe != nil; pe = pe.Next {
			arena.PutDeferred(record, pe.Key, pe.Value, dedupeFieldNames)
		}

		context.UpdateForInputRecord()
		recordsAndContexts = append(recordsAndContexts, types.NewRecordAndContext(record, context))
	}

	return recordsAndContexts, false
}
