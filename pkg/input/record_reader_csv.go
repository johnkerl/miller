package input

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"unicode/utf8"

	csv "github.com/johnkerl/miller/v6/pkg/go-csv"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

type RecordReaderCSV struct {
	readerOptions       *cli.TReaderOptions
	recordsPerBatch     int64 // distinct from readerOptions.RecordsPerBatch for join/repl
	ifs                 rune
	comment             rune
	csvLazyQuotes       bool // Maps directly to Go's CSV library's LazyQuotes
	csvTrimLeadingSpace bool // Maps directly to Go's CSV library's TrimLeadingSpace

	filename             string
	rowNumber            int64
	needHeader           bool
	header               []string // record keys, deduped if so configured
	rawHeader            []string // header line as read; nil if implicit
	duplicateHeaderNames map[string]bool
	// headerIsUnique lets records skip the per-field duplicate-key lookup.
	// The first record with a full set of fields sets it, so that a file with
	// no such records does not pay for the check.
	headerIsUnique bool
	headerChecked  bool
	errorTracker   *inputErrorTracker
}

func NewRecordReaderCSV(
	readerOptions *cli.TReaderOptions,
	recordsPerBatch int64,
) (*RecordReaderCSV, error) {
	if readerOptions.IRS != "\n" && readerOptions.IRS != "\r\n" {
		return nil, fmt.Errorf("for CSV, IRS cannot be altered; LF vs CR/LF is autodetected")
	}
	ifs, size := utf8.DecodeRuneInString(readerOptions.IFS)
	if ifs == utf8.RuneError || size != len(readerOptions.IFS) {
		return nil, fmt.Errorf("for CSV, IFS can only be a single character")
	}
	var comment rune
	if readerOptions.CommentHandling != cli.CommentsAreData {
		comment, size = utf8.DecodeRuneInString(readerOptions.CommentString)
		if comment == utf8.RuneError || size != len(readerOptions.CommentString) {
			return nil, fmt.Errorf("for CSV, the comment prefix must be a single character")
		}
	}
	return &RecordReaderCSV{
		readerOptions:       readerOptions,
		ifs:                 ifs,
		comment:             comment,
		recordsPerBatch:     recordsPerBatch,
		csvLazyQuotes:       readerOptions.CSVLazyQuotes,
		csvTrimLeadingSpace: readerOptions.CSVTrimLeadingSpace,
	}, nil
}

func (reader *RecordReaderCSV) Read(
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
					done := reader.processHandle(handle, filename, &context, readerChannel, errorChannel, downstreamDoneChannel)
					_ = handle.Close()
					if done || reader.errorTracker.shouldStop() {
						break
					}
				}
			}
		}
	}
	reader.errorTracker.finish(errorChannel)
	readerChannel <- types.NewEndOfStreamMarkerList(&context)
}

type csvScanError struct {
	recordIndex int
	err         error
	fatal       bool
}

type csvRecordBatch struct {
	records        [][]string
	commentIndices []int // which of the records are comment lines, in ascending order
	errs           []csvScanError
}

// processHandle returns whether the scanner received a downstream-done signal.
// Keep that state across files: the scanner consumes the signal, so the next
// file must not wait for another one.
func (reader *RecordReaderCSV) processHandle(
	handle io.Reader,
	filename string,
	context *types.Context,
	readerChannel chan<- []*types.RecordAndContext, // list of *types.RecordAndContext
	errorChannel chan error,
	downstreamDoneChannel <-chan bool, // for mlr head
) bool {
	if reader.errorTracker == nil {
		reader.errorTracker = newInputErrorTracker(reader.readerOptions.MaxInputErrors)
	}
	context.UpdateForStartOfFile(filename)
	recordsPerBatch := reader.recordsPerBatch

	// Reset state for start of next input file
	reader.filename = filename
	reader.rowNumber = 0
	reader.needHeader = !reader.readerOptions.UseImplicitHeader
	reader.header = nil
	reader.rawHeader = nil
	reader.duplicateHeaderNames = nil

	csvReader := csv.NewReader(NewBOMStrippingReader(handle))
	csvReader.Comma = reader.ifs
	csvReader.Comment = reader.comment
	csvReader.LazyQuotes = reader.csvLazyQuotes
	csvReader.TrimLeadingSpace = reader.csvTrimLeadingSpace

	csvRecordsChannel := make(chan csvRecordBatch, readAheadBatches)
	scannerStop := make(chan struct{})
	scannerDone := make(chan bool, 1)
	multiErrorMode := reader.errorTracker.multiErrorMode()
	go func() {
		scannerDone <- channelizedCSVRecordScanner(
			csvReader, csvRecordsChannel, downstreamDoneChannel, scannerStop,
			multiErrorMode, recordsPerBatch,
		)
	}()

	for {
		recordsAndContexts, eof := reader.getRecordBatch(csvRecordsChannel, errorChannel, context)
		if len(recordsAndContexts) > 0 {
			readerChannel <- recordsAndContexts
		}
		if eof {
			break
		}
	}
	close(scannerStop)
	return <-scannerDone
}

// TODO: comment
func channelizedCSVRecordScanner(
	csvReader *csv.Reader,
	csvRecordsChannel chan<- csvRecordBatch,
	downstreamDoneChannel <-chan bool, // for mlr head
	stopScanner <-chan struct{},
	multiErrorMode bool,
	recordsPerBatch int64,
) bool {
	i := int64(0)
	done := false

	batch := csvRecordBatch{
		records: make([][]string, 0, recordsPerBatch),
	}

	for {
		select {
		case <-stopScanner:
			close(csvRecordsChannel)
			return done
		default:
		}

		i++

		csvRecord, err := csvReader.Read()
		if lib.IsEOF(err) {
			break
		}
		if err != nil && !errors.Is(err, csv.ErrFieldCount) {
			// See https://golang.org/pkg/encoding/csv.
			// We handle field-count ourselves. With any other error, the
			// record is nil or lacks the fields from the error onward.
			var parseErr *csv.ParseError
			isParseErr := errors.As(err, &parseErr)
			batch.errs = append(batch.errs, csvScanError{
				recordIndex: len(batch.records),
				err:         err,
				fatal:       !isParseErr,
			})
			if !multiErrorMode || !isParseErr {
				break
			}
		} else if err != nil {
			// The reader can hand back a record along with an error. For a read
			// error such as EISDIR on a directory, every later read returns that
			// same error along with the same record, so stop on it.
			var parseErr *csv.ParseError
			if !errors.As(err, &parseErr) {
				batch.errs = append(batch.errs, csvScanError{
					recordIndex: len(batch.records),
					err:         err,
					fatal:       true,
				})
				break
			}
			batch.records = append(batch.records, csvRecord)
		} else {
			if csvReader.LastIsComment() {
				batch.commentIndices = append(batch.commentIndices, len(batch.records))
			}
			batch.records = append(batch.records, csvRecord)
		}

		// See if downstream processors will be ignoring further data (e.g. mlr
		// head).  If so, stop reading. This makes 'mlr head hugefile' exit
		// quickly, as it should.
		if i%recordsPerBatch == 0 {
			select {
			case <-downstreamDoneChannel:
				done = true
			case <-stopScanner:
				close(csvRecordsChannel)
				return done
			default:
			}
			if done {
				break
			}
			select {
			case csvRecordsChannel <- batch:
			case <-stopScanner:
				close(csvRecordsChannel)
				return done
			}
			batch = csvRecordBatch{
				records: make([][]string, 0, recordsPerBatch),
			}
		}

		if done {
			break
		}
	}
	if len(batch.records) > 0 || len(batch.errs) > 0 {
		select {
		case csvRecordsChannel <- batch:
		case <-stopScanner:
			close(csvRecordsChannel)
			return done
		}
	}
	close(csvRecordsChannel) // end-of-stream marker
	return done
}

// TODO: comment copiously we're trying to handle slow/fast/short/long reads: tail -f, smallfile, bigfile.
func (reader *RecordReaderCSV) getRecordBatch(
	csvRecordsChannel <-chan csvRecordBatch,
	errorChannel chan error,
	context *types.Context,
) (
	recordsAndContexts []*types.RecordAndContext,
	eof bool,
) {
	recordsAndContexts = []*types.RecordAndContext{}
	dedupeFieldNames := reader.readerOptions.DedupeFieldNames

	batch, more := <-csvRecordsChannel
	if !more {
		return recordsAndContexts, true
	}

	// Batch-arena: draw all field entries/values for this batch of records from
	// two slabs instead of allocating each field individually. See RecordArena.
	nfields := 0
	for _, csvRecord := range batch.records {
		nfields += len(csvRecord)
	}
	arena := mlrval.NewRecordArena(nfields)

	// Batch-allocate the RecordAndContext wrappers too: one slab for the whole
	// batch instead of one heap object per record. Comment/output-string entries
	// (rare) still allocate individually via maybeConsumeComment.
	racSlab := make([]types.RecordAndContext, len(batch.records))
	racIndex := 0

	errIdx := 0
	reportScanErrorsUpTo := func(recordIdx int) bool {
		for errIdx < len(batch.errs) && batch.errs[errIdx].recordIndex <= recordIdx {
			se := batch.errs[errIdx]
			errIdx++
			reader.rowNumber++
			stop := reader.errorTracker.report(se.err, errorChannel)
			if se.fatal || stop {
				return true
			}
		}
		return false
	}

	commentIndices := batch.commentIndices
	for recIdx, csvRecord := range batch.records {
		if reportScanErrorsUpTo(recIdx) {
			return recordsAndContexts, true
		}

		isComment := len(commentIndices) > 0 && commentIndices[0] == recIdx
		if isComment {
			commentIndices = commentIndices[1:]
		}

		if reader.needHeader {
			isData := reader.maybeConsumeComment(csvRecord, isComment, context, &recordsAndContexts)
			if !isData {
				continue
			}

			reader.rawHeader = csvRecord
			if dedupeFieldNames {
				reader.duplicateHeaderNames = getDuplicateFieldNames(csvRecord)
			}
			reader.headerChecked = false
			reader.header, context.HeaderFieldNames = headerKeys(csvRecord, dedupeFieldNames)
			reader.rowNumber++
			reader.needHeader = false
			continue
		}

		isData := reader.maybeConsumeComment(csvRecord, isComment, context, &recordsAndContexts)
		if !isData {
			continue
		}
		reader.rowNumber++

		if reader.header == nil { // implicit CSV header
			n := len(csvRecord)
			reader.header = make([]string, n)
			for i := range n {
				reader.header[i] = strconv.Itoa(i + 1)
			}
			reader.headerChecked = false
			context.HeaderFieldNames = headerFieldNames(reader.header, dedupeFieldNames)
		}

		record := arena.NewRecord()

		nh := int64(len(reader.header))
		nd := int64(len(csvRecord))

		if nh == nd {
			if !reader.headerChecked {
				reader.headerIsUnique = allUnique(reader.header)
				reader.headerChecked = true
			}
			if reader.headerIsUnique {
				for i := range nh {
					arena.PutDeferredNew(record, reader.header[i], csvRecord[i])
				}
			} else {
				for i := range nh {
					key := reader.header[i]
					arena.PutDeferred(record, key, csvRecord[i], dedupeFieldNames)
				}
			}

		} else {
			if !reader.readerOptions.AllowRaggedCSVInput {
				if reader.readerOptions.SkipTrivialRecords && !hasNonEmptyField(csvRecord) {
					// The then-chain includes the skip-trivial-records verb,
					// so trivial records -- e.g. blank lines at the end of
					// the file -- are to be skipped, not treated as fatal
					// header/data length mismatches. See issue #1535.
					continue
				}
				err := fmt.Errorf(
					"CSV header/data length mismatch %d != %d at filename %s row %d",
					nh, nd, reader.filename, reader.rowNumber,
				)
				if reader.errorTracker.report(err, errorChannel) {
					return recordsAndContexts, true
				}
				continue
			}

			i := int64(0)
			n := lib.IntMin2(nh, nd)
			for i = 0; i < n; i++ {
				key := reader.header[i]
				arena.PutDeferred(record, key, csvRecord[i], dedupeFieldNames)
			}
			if nh < nd {
				// if header shorter than data: use 1-up itoa keys
				for i = nh; i < nd; i++ {
					key := strconv.FormatInt(i+1, 10)
					arena.PutDeferred(record, key, csvRecord[i], dedupeFieldNames)
				}
			}
			// Keep unique missing fields absent, as before. Missing duplicate
			// header fields need an explicit VOID value so the deduped column
			// remains part of the row schema. The names come from the raw
			// header since an absent unique field does not take its name: with
			// header a,b_2,b,b the data line 1 gives a=1,b=,b_2=.
			if nh > nd && len(reader.duplicateHeaderNames) > 0 {
				nextSuffixes := make(map[string]int)
				for _, name := range reader.rawHeader[nd:] {
					if reader.duplicateHeaderNames[name] {
						key := dedupeFieldName(name, record.Has, nextSuffixes)
						record.PutReference(key, mlrval.VOID.Copy())
					}
				}
			}
		}

		context.UpdateForInputRecord()

		rac := &racSlab[racIndex]
		racIndex++
		rac.Record = record
		rac.Context = *context
		recordsAndContexts = append(recordsAndContexts, rac)
	}

	if reportScanErrorsUpTo(len(batch.records)) {
		return recordsAndContexts, true
	}

	return recordsAndContexts, false
}

func getDuplicateFieldNames(fieldNames []string) map[string]bool {
	seen := make(map[string]bool, len(fieldNames))
	var duplicates map[string]bool
	for _, fieldName := range fieldNames {
		if seen[fieldName] {
			if duplicates == nil {
				duplicates = make(map[string]bool)
			}
			duplicates[fieldName] = true
		} else {
			seen[fieldName] = true
		}
	}
	return duplicates
}

// allUnique returns true if no string appears twice in keys.
func allUnique(keys []string) bool {
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if _, ok := seen[key]; ok {
			return false
		}
		seen[key] = struct{}{}
	}
	return true
}

// maybeConsumeComment returns true if the CSV record should be processed as
// data, false otherwise.
func (reader *RecordReaderCSV) maybeConsumeComment(
	csvRecord []string,
	isComment bool,
	context *types.Context,
	recordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
) bool {
	if !isComment {
		return true
	}

	if reader.readerOptions.CommentHandling == cli.PassComments {
		// What we want to do here is simple enough: write the record back into
		// a buffer -- basically string-join on IFS but with csvWriter's
		// double-quote handling -- and then pass the resulting string along
		// down-channel to the goroutine which writes strings.
		//
		// However, sadly, bytes.Buffer does not implement io.Writer because
		// its Write method has pointer receiver. So we have a WorkaroundBuffer
		// struct below which has non-pointer receiver.

		// Contract with our fork of the go-csv CSV Reader, and, our own constructor.
		lib.InternalCodingErrorIf(len(csvRecord) != 1)
		*recordsAndContexts = append(*recordsAndContexts, types.NewOutputString(csvRecord[0], context))

	}
	// else, reader.readerOptions.CommentHandling == cli.SkipComments: discard entirely
	return false
}

// BOM-stripping
//
// Some CSVs start with a "byte-order mark" which is the 3-byte sequence
// \xef\xbb\xbf".  Any file with such contents trips up csv.Reader:
//
// * If a header line is not double-quoted then we can simply look at the first
//   record returned by csv.Reader and strip away the first three bytes if they
//   are the BOM.
//
// * But if a header line is double-quoted then csv.Reader will complain that
//   the header line has RFC-incompliant double-quoting (it would want the BOM
//   to be *inside* the double quotes).
//
// So we must wrap the io.Reader which is passed to csv.Reader. This
// BOMStrippingReader class does precisely that.

// BOMStrippingReader implements io.Reader to strip leading byte-order-mark
// characters off of CSV data.
type BOMStrippingReader struct {
	underlying io.Reader
	pastBOM    bool
}

func NewBOMStrippingReader(underlying io.Reader) *BOMStrippingReader {
	return &BOMStrippingReader{
		underlying: underlying,
		pastBOM:    false,
	}
}

func (bsr *BOMStrippingReader) Read(p []byte) (n int, err error) {
	if bsr.pastBOM {
		return bsr.underlying.Read(p)
	}
	bsr.pastBOM = true

	// Process any returned data before propagating the read error.
	n, err = bsr.underlying.Read(p)

	// Either this is a small file (maybe a zero-length file, which happens) or
	// it's a big file but we were invoked with a tiny buffer size of 1 or 2.
	// The latter case would be a bit messy to handle; but also we consider it
	// negligibly likely (we expect buffer lengths on the order of kilobytes).
	if n < 3 {
		return n, err
	}

	// If the BOM is present, slip the contents of the buffer down by three.
	if p[0] == CSV_BOM[0] && p[1] == CSV_BOM[1] && p[2] == CSV_BOM[2] {
		for i := 0; i < n-3; i++ {
			p[i] = p[i+3]
		}
		return n - 3, err
	}

	// No BOM found (normal case).
	return n, err
}
