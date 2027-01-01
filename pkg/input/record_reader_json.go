package input

import (
	"fmt"
	"io"
	"strings"

	"encoding/json"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

type RecordReaderJSON struct {
	readerOptions   *cli.TReaderOptions
	recordsPerBatch int64 // distinct from readerOptions.RecordsPerBatch for join/repl
	sawBrackets     bool
	errorTracker    *inputErrorTracker
}

func NewRecordReaderJSON(
	readerOptions *cli.TReaderOptions,
	recordsPerBatch int64,
) (*RecordReaderJSON, error) {
	return &RecordReaderJSON{
		readerOptions:   readerOptions,
		recordsPerBatch: recordsPerBatch,
	}, nil
}

func (reader *RecordReaderJSON) Read(
	filenames []string,
	context types.Context,
	readerChannel chan<- []*types.RecordAndContext, // list of *types.RecordAndContext
	errorChannel chan error,
	downstreamDoneChannel <-chan bool, // for mlr head
) {
	reader.errorTracker = newInputErrorTracker(reader.readerOptions.MaxInputErrors)
	if filenames != nil { // nil for mlr -n
		if len(filenames) == 0 { // read from stdin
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
	context.JSONHadBrackets = reader.sawBrackets
	reader.errorTracker.finish(errorChannel)
	readerChannel <- types.NewEndOfStreamMarkerList(&context)
}

func (reader *RecordReaderJSON) processHandle(
	handle io.Reader,
	filename string,
	context *types.Context,
	readerChannel chan<- []*types.RecordAndContext, // list of *types.RecordAndContext
	errorChannel chan error,
	downstreamDoneChannel <-chan bool, // for mlr head
) {
	if reader.errorTracker == nil {
		reader.errorTracker = newInputErrorTracker(reader.readerOptions.MaxInputErrors)
	}
	context.UpdateForStartOfFile(filename)
	// TODO: comment
	recordsPerBatch := reader.recordsPerBatch

	handle = NewBOMStrippingReader(handle)
	if reader.readerOptions.CommentHandling != cli.CommentsAreData {
		handle = NewJSONCommentEnabledReader(handle, reader.readerOptions, readerChannel)
	}
	decoder := json.NewDecoder(handle)
	decoder.UseNumber()
	recordsAndContexts := make([]*types.RecordAndContext, 0, recordsPerBatch)

	i := int64(0)
readLoop:
	for {
		// See if downstream processors will be ignoring further data (e.g. mlr
		// head).  If so, stop reading. This makes 'mlr head hugefile' exit
		// quickly, as it should. Do this channel-check every so often to avoid
		// scheduler overhead.
		i++
		if i%recordsPerBatch == 0 && reader.downstreamDone(downstreamDoneChannel) {
			break
		}

		startToken, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			reader.errorTracker.report(err, errorChannel)
			break
		}

		// An outermost array is a list of records. Read them one at a time, so
		// that records go downstream before the end of the array is read.
		if startToken == json.Delim('[') {
			reader.sawBrackets = true
			for decoder.More() {
				i++
				if i%recordsPerBatch == 0 && reader.downstreamDone(downstreamDoneChannel) {
					break readLoop
				}

				mlrval, eof, err := mlrval.MlrvalDecodeFromJSON(decoder)
				if eof {
					err = fmt.Errorf("JSON parser: unexpected premature EOF")
				}
				if err != nil {
					reader.errorTracker.report(err, errorChannel)
					break readLoop
				}
				if reader.processValue(mlrval, context, &recordsAndContexts, readerChannel, errorChannel) {
					return
				}
			}
			// The decoder returns an error if this is not the closing bracket.
			if _, err := decoder.Token(); err != nil {
				if err == io.EOF {
					err = fmt.Errorf("JSON parser: unexpected premature EOF")
				}
				reader.errorTracker.report(err, errorChannel)
				break
			}
			continue
		}

		mlrval, _, err := mlrval.MlrvalDecodeFromJSONToken(decoder, startToken)
		if err != nil {
			reader.errorTracker.report(err, errorChannel)
			break
		}
		if reader.processValue(mlrval, context, &recordsAndContexts, readerChannel, errorChannel) {
			return
		}
	}

	if len(recordsAndContexts) > 0 {
		readerChannel <- recordsAndContexts
	}
}

// downstreamDone reports whether downstream processors will ignore further
// data, e.g. for mlr head.
func (reader *RecordReaderJSON) downstreamDone(downstreamDoneChannel <-chan bool) bool {
	select {
	case <-downstreamDoneChannel:
		return true
	default:
		return false
	}
}

// processValue adds a map to the batch of records, and sends the batch when it
// is full. Other types are valid but unmillerable JSON. It returns true if the
// reader should stop.
func (reader *RecordReaderJSON) processValue(
	mlrval *mlrval.Mlrval,
	context *types.Context,
	recordsAndContexts *[]*types.RecordAndContext,
	readerChannel chan<- []*types.RecordAndContext,
	errorChannel chan error,
) bool {
	if !mlrval.IsMap() {
		err := fmt.Errorf(
			"valid but unmillerable JSON. Expected map (JSON object); got %s",
			mlrval.GetTypeName(),
		)
		return reader.errorTracker.report(err, errorChannel)
	}
	record := mlrval.GetMap()
	if record == nil {
		err := fmt.Errorf("internal coding error detected in JSON record-reader")
		return reader.errorTracker.report(err, errorChannel)
	}
	context.UpdateForInputRecord()
	*recordsAndContexts = append(*recordsAndContexts, types.NewRecordAndContext(record, context))

	if int64(len(*recordsAndContexts)) >= reader.recordsPerBatch {
		readerChannel <- *recordsAndContexts
		*recordsAndContexts = make([]*types.RecordAndContext, 0, reader.recordsPerBatch)
	}
	return false
}

// JSON comment-stripping
//
// Miller lets users (on an opt-in basis) have comments in their data files,
// for all formats including JSON. Comments are only honored at start of line.
// Users can have them be printed to stdout straight away, or simply discarded.
//
// For most file formats Miller is doing line-based I/O and can deal with
// comment lines easily and simply. But for JSON, the Go library needs an
// io.Reader object which we implement here.
//
// This could be done by peeking into the return value from the underlying
// io.Reader, detecting comment-line starts and line-endings within the byte
// array that io.Reader deals with. That's an appealing plan of action, but it
// gets messy if the comment-string is multi-character since then a comment
// string could be split between successive calls to Read() on the underlying
// handle.
//
// Instead we use a line-oriented scanner to do line-splitting for us.

// JSONCommentEnabledReader implements io.Reader to strip comment lines
// off of CSV data.
type JSONCommentEnabledReader struct {
	lineReader    ILineReader
	readerOptions *cli.TReaderOptions
	context       *types.Context                   // Needed for channelized stdout-printing logic
	readerChannel chan<- []*types.RecordAndContext // list of *types.RecordAndContext

	// In case a line was ingested which was longer than the read-buffer passed
	// to us, in which case we need to split up that line and return it over
	// the course of two or more calls.
	lineBytes []byte
}

func NewJSONCommentEnabledReader(
	underlying io.Reader,
	readerOptions *cli.TReaderOptions,
	readerChannel chan<- []*types.RecordAndContext, // list of *types.RecordAndContext
) *JSONCommentEnabledReader {
	return &JSONCommentEnabledReader{
		lineReader:    NewLineReader(underlying, "\n"),
		readerOptions: readerOptions,
		context:       types.NewNilContext(),
		readerChannel: readerChannel,

		lineBytes: nil,
	}
}

func (bsr *JSONCommentEnabledReader) Read(p []byte) (n int, err error) {
	if bsr.lineBytes != nil {
		return bsr.populateFromLine(p), nil
	}

	done := false

	// Loop until we can get a non-comment line to pass on, or end of file.
	for !done {
		// EOF
		line, err := bsr.lineReader.Read()
		if err != nil {
			return 0, err
		}

		// Non-comment line
		if !strings.HasPrefix(line, bsr.readerOptions.CommentString) {
			bsr.lineBytes = []byte(line)
			return bsr.populateFromLine(p), nil
		}

		// Comment line
		if bsr.readerOptions.CommentHandling == cli.PassComments {
			// Insert the string into the record-output stream, so that goroutine can
			// print it, resulting in deterministic output-ordering.
			recordsAndContexts := []*types.RecordAndContext{
				types.NewOutputString(line+"\n", bsr.context),
			}
			bsr.readerChannel <- recordsAndContexts
		}

		if done {
			break
		}
	}
	return 0, nil
}

// populateFromLine is a helper for Read. It takes a full line from the
// bufio.Scanner, and writes as much as it can to the caller's p-buffer.  If
// the entirety is written, the line is marked as done so a subsequent call to
// Read will retrieve the next line from the input file. Otherwise, as much as
// possible is transferred, and the rest is marked for transfer on a subsequent
// call.
func (bsr *JSONCommentEnabledReader) populateFromLine(p []byte) int {
	numBytesWritten := 0
	if len(bsr.lineBytes) < len(p) {
		copy(p, bsr.lineBytes)
		numBytesWritten = len(bsr.lineBytes)
		bsr.lineBytes = nil
	} else {
		for i := range p {
			p[i] = bsr.lineBytes[i]
		}
		numBytesWritten = len(p)
		bsr.lineBytes = bsr.lineBytes[len(p):]
	}
	return numBytesWritten
}
