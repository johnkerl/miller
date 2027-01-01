package input

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func NewRecordReaderPPRINT(
	readerOptions *cli.TReaderOptions,
	recordsPerBatch int64,
) (IRecordReader, error) {
	if readerOptions.BarredPprintInput {
		// Implemented in this file

		if readerOptions.FixedWidthSpec != "" {
			return nil, fmt.Errorf("--fixed or --fw not allowed with barred input")
		}

		readerOptions.IFS = "|"
		readerOptions.AllowRepeatIFS = false

		reader := &RecordReaderPprintBarredOrMarkdown{
			readerOptions:     readerOptions,
			recordsPerBatch:   recordsPerBatch,
			separatorMatcher:  regexp.MustCompile(`^\+[-+]*\+$`),
			fieldSplitter:     newFieldSplitter(readerOptions),
			formatDisplayName: "PPRINT-barred",
		}
		if reader.readerOptions.UseImplicitHeader {
			reader.recordBatchGetter = getRecordBatchImplicitPprintHeader
		} else {
			reader.recordBatchGetter = getRecordBatchExplicitPprintHeader
		}
		return reader, nil

	} else if readerOptions.FixedWidthSpec != "" {
		reader := &RecordReaderPprintFixedSplit{
			readerOptions:    readerOptions,
			recordsPerBatch:  recordsPerBatch,
			separatorMatcher: regexp.MustCompile(`^[-=─ ]*$`),
		}
		return reader, nil
	}
	// Use the CSVLite record-reader, which is implemented in another file,
	// with multiple spaces instead of commas
	reader := &RecordReaderCSVLite{
		readerOptions:   readerOptions,
		recordsPerBatch: recordsPerBatch,
		fieldSplitter:   newFieldSplitter(readerOptions),

		useVoidRep: true,
		voidRep:    "-",
	}
	if reader.readerOptions.UseImplicitHeader {
		reader.recordBatchGetter = getRecordBatchImplicitCSVHeader
	} else {
		reader.recordBatchGetter = getRecordBatchExplicitCSVHeader
	}
	return reader, nil
}

type RecordReaderPprintFixedSplit struct {
	readerOptions   *cli.TReaderOptions
	recordsPerBatch int64

	separatorMatcher *regexp.Regexp
	fieldSplitter    *fixedWidthSplitter

	inputLineNumber int64
	headerStrings   []string
	errorTracker    *inputErrorTracker
}

func (reader *RecordReaderPprintFixedSplit) Read(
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
				reader.processHandle(
					handle,
					"(stdin)",
					&context,
					readerChannel,
					errorChannel,
					downstreamDoneChannel,
				)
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
					done := reader.processHandle(
						handle,
						filename,
						&context,
						readerChannel,
						errorChannel,
						downstreamDoneChannel,
					)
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

func (reader *RecordReaderPprintFixedSplit) processHandle(
	handle io.Reader,
	filename string,
	context *types.Context,
	readerChannel chan<- []*types.RecordAndContext,
	errorChannel chan error,
	downstreamDoneChannel <-chan bool,
) bool {
	if reader.errorTracker == nil {
		reader.errorTracker = newInputErrorTracker(reader.readerOptions.MaxInputErrors)
	}
	context.UpdateForStartOfFile(filename)
	reader.inputLineNumber = 0
	reader.headerStrings = nil
	// Column positions can come from the header line, so each file has its own
	reader.fieldSplitter = nil

	recordsPerBatch := reader.recordsPerBatch
	lineReader := NewLineReader(NewBOMStrippingReader(handle), reader.readerOptions.IRS)
	linesChannel := make(chan []string, recordsPerBatch)
	scannerStop := make(chan struct{})
	scannerDone := make(chan lineReaderResult, 1)
	go func() {
		scannerDone <- channelizedLineReader(
			lineReader, linesChannel, downstreamDoneChannel, scannerStop, recordsPerBatch,
		)
	}()

	for {
		recordsAndContexts, eof := reader.getRecords(linesChannel, filename, context, errorChannel)
		if len(recordsAndContexts) > 0 {
			readerChannel <- recordsAndContexts
		}
		if eof {
			break
		}
	}
	close(scannerStop)
	return (<-scannerDone).finish(filename, reader.errorTracker, errorChannel)
}

func (reader *RecordReaderPprintFixedSplit) getRecords(
	linesChannel <-chan []string,
	filename string,
	context *types.Context,
	errorChannel chan error,
) (recordsAndContexts []*types.RecordAndContext, eof bool) {
	recordsAndContexts = []*types.RecordAndContext{}
	dedupeFieldNames := reader.readerOptions.DedupeFieldNames

	lines, more := <-linesChannel
	if !more {
		return recordsAndContexts, true
	}

	arena := mlrval.NewRecordArena(len(lines) * 8)

	for _, line := range lines {
		reader.inputLineNumber++

		if reader.readerOptions.CommentHandling != cli.CommentsAreData {
			if strings.HasPrefix(line, reader.readerOptions.CommentString) {
				if reader.readerOptions.CommentHandling == cli.PassComments {
					recordsAndContexts = append(recordsAndContexts, types.NewOutputString(line+"\n", context))
					continue
				} else if reader.readerOptions.CommentHandling == cli.SkipComments {
					continue
				}
			}
		}

		if line == "" {
			reader.headerStrings = nil
			reader.fieldSplitter = nil
			continue
		}

		// Skip lines like
		// ---------------------------------------
		// =======================================
		// ───────────────────────────────────────
		// ----      ---------     -----
		if reader.separatorMatcher.MatchString(line) {
			continue
		}

		if reader.fieldSplitter == nil {
			var err error
			reader.fieldSplitter, err = NewFixedWidthSplitter(reader.readerOptions.FixedWidthSpec, line)
			if err != nil {
				reader.errorTracker.report(err, errorChannel)
				return recordsAndContexts, true
			}
		}

		fields := reader.fieldSplitter.Split(line)
		for i, field := range fields {
			fields[i] = strings.TrimSpace(field)
		}

		if reader.headerStrings == nil {
			if reader.readerOptions.UseImplicitHeader {
				n := len(fields)
				reader.headerStrings = make([]string, n)
				for i := range n {
					reader.headerStrings[i] = strconv.Itoa(i + 1)
				}
				context.HeaderFieldNames = headerFieldNames(reader.headerStrings, dedupeFieldNames)
			} else {
				reader.headerStrings = fields
				context.HeaderFieldNames = headerFieldNames(reader.headerStrings, dedupeFieldNames)
				continue
			}
		} else {
			if !reader.readerOptions.AllowRaggedCSVInput && len(reader.headerStrings) != len(fields) {
				err := fmt.Errorf(
					"fixed-width header/data length mismatch %d != %d at filename %s line %d",
					len(reader.headerStrings), len(fields), filename, reader.inputLineNumber,
				)
				if reader.errorTracker.report(err, errorChannel) {
					return recordsAndContexts, true
				}
				continue
			}
		}

		record := arena.NewRecord()
		if !reader.readerOptions.AllowRaggedCSVInput {
			for i, field := range fields {
				arena.PutDeferred(record, reader.headerStrings[i], field, dedupeFieldNames)
			}
		} else {
			nh := int64(len(reader.headerStrings))
			nd := int64(len(fields))
			n := lib.IntMin2(nh, nd)
			for i := int64(0); i < n; i++ {
				field := fields[i]
				arena.PutDeferred(record, reader.headerStrings[i], field, dedupeFieldNames)
			}
			if nh < nd {
				// if header shorter than data: use 1-up itoa keys
				for i := nh; i < nd; i++ {
					key := strconv.FormatInt(i+1, 10)
					arena.PutDeferred(record, key, fields[i], dedupeFieldNames)
				}
			}
			if nh > nd {
				for i := nd; i < nh; i++ {
					_, err := record.PutReferenceMaybeDedupe(
						reader.headerStrings[i],
						mlrval.VOID.Copy(),
						dedupeFieldNames,
					)
					if err != nil {
						if reader.errorTracker.report(err, errorChannel) {
							return recordsAndContexts, true
						}
					}
				}
			}
		}

		context.UpdateForInputRecord()
		recordsAndContexts = append(recordsAndContexts, types.NewRecordAndContext(record, context))
	}

	return recordsAndContexts, false
}

type RecordReaderPprintBarredOrMarkdown struct {
	readerOptions   *cli.TReaderOptions
	recordsPerBatch int64 // distinct from readerOptions.RecordsPerBatch for join/repl

	separatorMatcher         *regexp.Regexp
	separatorAfterHeaderOnly bool
	afterHeader              bool
	fieldSplitter            iFieldSplitter
	recordBatchGetter        recordBatchGetterPprint

	// formatDisplayName is used only in header/data length-mismatch error
	// messages, e.g. "PPRINT-barred", "Markdown", "box".
	formatDisplayName string

	inputLineNumber int64
	headerStrings   []string
	errorTracker    *inputErrorTracker
}

// Markdown has one delimiter row immediately after the header. A later
// row of dashes and colons is data. Barred PPRINT and box allow borders
// anywhere. Keep the position across batches, resetting with each schema.
func (reader *RecordReaderPprintBarredOrMarkdown) isSeparator(line string) bool {
	if reader.separatorAfterHeaderOnly {
		if reader.headerStrings == nil {
			reader.afterHeader = true
			return false
		}
		if !reader.afterHeader {
			return false
		}
		reader.afterHeader = false
		// A delimiter must have one cell per header. Let malformed rows
		// reach the usual header/data length check.
		return reader.separatorMatcher.MatchString(line) && strings.Count(line, "|") == len(reader.headerStrings)+1
	}
	return reader.separatorMatcher.MatchString(line)
}

// recordBatchGetterPprint points to either an explicit-PPRINT-header or
// implicit-PPRINT-header record-batch getter.
type recordBatchGetterPprint func(
	reader *RecordReaderPprintBarredOrMarkdown,
	linesChannel <-chan []string,
	filename string,
	context *types.Context,
	errorChannel chan error,
) (
	recordsAndContexts []*types.RecordAndContext,
	eof bool,
)

func (reader *RecordReaderPprintBarredOrMarkdown) Read(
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
				reader.processHandle(
					handle,
					"(stdin)",
					&context,
					readerChannel,
					errorChannel,
					downstreamDoneChannel,
				)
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
					done := reader.processHandle(
						handle,
						filename,
						&context,
						readerChannel,
						errorChannel,
						downstreamDoneChannel,
					)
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

func (reader *RecordReaderPprintBarredOrMarkdown) processHandle(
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
	reader.inputLineNumber = 0
	reader.headerStrings = nil

	recordsPerBatch := reader.recordsPerBatch
	lineReader := NewLineReader(handle, reader.readerOptions.IRS)
	linesChannel := make(chan []string, recordsPerBatch)
	scannerStop := make(chan struct{})
	scannerDone := make(chan lineReaderResult, 1)
	go func() {
		scannerDone <- channelizedLineReader(
			lineReader, linesChannel, downstreamDoneChannel, scannerStop, recordsPerBatch,
		)
	}()

	for {
		recordsAndContexts, eof := reader.recordBatchGetter(reader, linesChannel, filename, context, errorChannel)
		if len(recordsAndContexts) > 0 {
			readerChannel <- recordsAndContexts
		}
		if eof {
			break
		}
	}
	close(scannerStop)
	return (<-scannerDone).finish(filename, reader.errorTracker, errorChannel)
}

func getRecordBatchExplicitPprintHeader(
	reader *RecordReaderPprintBarredOrMarkdown,
	linesChannel <-chan []string,
	filename string,
	context *types.Context,
	errorChannel chan error,
) (
	recordsAndContexts []*types.RecordAndContext,
	eof bool,
) {
	recordsAndContexts = []*types.RecordAndContext{}
	dedupeFieldNames := reader.readerOptions.DedupeFieldNames

	lines, more := <-linesChannel
	if !more {
		return recordsAndContexts, true
	}

	arena := mlrval.NewRecordArena(len(lines) * 8)

	for _, line := range lines {

		reader.inputLineNumber++

		// Check for comments-in-data feature
		// TODO: function-pointer this away
		if reader.readerOptions.CommentHandling != cli.CommentsAreData {
			if strings.HasPrefix(line, reader.readerOptions.CommentString) {
				if reader.readerOptions.CommentHandling == cli.PassComments {
					recordsAndContexts = append(recordsAndContexts, types.NewOutputString(line+"\n", context))
					continue
				} else if reader.readerOptions.CommentHandling == cli.SkipComments {
					continue
				}
				// else comments are data
			}
		}

		if line == "" {
			// Reset to new schema
			reader.headerStrings = nil
			continue
		}

		// Example input:
		// +-----+-----+----+---------------------+---------------------+
		// | a   | b   | i  | x                   | y                   |
		// +-----+-----+----+---------------------+---------------------+
		// | pan | pan | 1  | 0.3467901443380824  | 0.7268028627434533  |
		// | eks | pan | 2  | 0.7586799647899636  | 0.5221511083334797  |
		// +-----+-----+----+---------------------+---------------------+

		// Skip lines like
		// +-----+-----+----+---------------------+---------------------+
		if reader.isSeparator(line) {
			continue
		}

		// Skip the leading and trailing pipes
		paddedFields := reader.fieldSplitter.Split(line)
		npad := len(paddedFields)
		if npad < 2 {
			continue
		}
		fields := make([]string, npad-2)
		for i := range paddedFields {
			if i == 0 || i == npad-1 {
				continue
			}
			fields[i-1] = strings.TrimSpace(paddedFields[i])
		}

		if reader.headerStrings == nil {
			reader.headerStrings = fields
			context.HeaderFieldNames = headerFieldNames(reader.headerStrings, dedupeFieldNames)
			// Get data lines on subsequent loop iterations
		} else {
			if !reader.readerOptions.AllowRaggedCSVInput && len(reader.headerStrings) != len(fields) {
				err := fmt.Errorf(
					"%s header/data length mismatch %d != %d at filename %s line %d",
					reader.formatDisplayName, len(reader.headerStrings), len(fields), filename, reader.inputLineNumber,
				)
				if reader.errorTracker.report(err, errorChannel) {
					return recordsAndContexts, true
				}
				continue
			}

			record := arena.NewRecord()
			if !reader.readerOptions.AllowRaggedCSVInput {
				for i, field := range fields {
					arena.PutDeferred(record, reader.headerStrings[i], field, dedupeFieldNames)
				}
			} else {
				nh := int64(len(reader.headerStrings))
				nd := int64(len(fields))
				n := lib.IntMin2(nh, nd)
				var i int64
				for i = 0; i < n; i++ {
					field := fields[i]
					arena.PutDeferred(record, reader.headerStrings[i], field, dedupeFieldNames)
				}
				if nh < nd {
					// if header shorter than data: use 1-up itoa keys
					for i = nh; i < nd; i++ {
						key := strconv.FormatInt(i+1, 10)
						arena.PutDeferred(record, key, fields[i], dedupeFieldNames)
					}
				}
				if nh > nd {
					// if header longer than data: use "" values
					for i = nd; i < nh; i++ {
						_, err := record.PutReferenceMaybeDedupe(
							reader.headerStrings[i],
							mlrval.VOID.Copy(),
							dedupeFieldNames,
						)
						if err != nil {
							if reader.errorTracker.report(err, errorChannel) {
								return recordsAndContexts, true
							}
						}
					}
				}
			}

			context.UpdateForInputRecord()
			recordsAndContexts = append(recordsAndContexts, types.NewRecordAndContext(record, context))

		}
	}

	return recordsAndContexts, false
}

func getRecordBatchImplicitPprintHeader(
	reader *RecordReaderPprintBarredOrMarkdown,
	linesChannel <-chan []string,
	filename string,
	context *types.Context,
	errorChannel chan error,
) (
	recordsAndContexts []*types.RecordAndContext,
	eof bool,
) {
	recordsAndContexts = []*types.RecordAndContext{}
	dedupeFieldNames := reader.readerOptions.DedupeFieldNames

	lines, more := <-linesChannel
	if !more {
		return recordsAndContexts, true
	}

	arena := mlrval.NewRecordArena(len(lines) * 8)

	for _, line := range lines {

		reader.inputLineNumber++

		// Check for comments-in-data feature
		// TODO: function-pointer this away
		if reader.readerOptions.CommentHandling != cli.CommentsAreData {
			if strings.HasPrefix(line, reader.readerOptions.CommentString) {
				if reader.readerOptions.CommentHandling == cli.PassComments {
					recordsAndContexts = append(recordsAndContexts, types.NewOutputString(line+"\n", context))
					continue
				} else if reader.readerOptions.CommentHandling == cli.SkipComments {
					continue
				}
				// else comments are data
			}
		}

		if line == "" {
			// Reset to new schema
			reader.headerStrings = nil
			continue
		}

		// Example input:
		// +-----+-----+----+---------------------+---------------------+
		// | a   | b   | i  | x                   | y                   |
		// +-----+-----+----+---------------------+---------------------+
		// | pan | pan | 1  | 0.3467901443380824  | 0.7268028627434533  |
		// | eks | pan | 2  | 0.7586799647899636  | 0.5221511083334797  |
		// +-----+-----+----+---------------------+---------------------+

		// Skip lines like
		// +-----+-----+----+---------------------+---------------------+
		if reader.isSeparator(line) {
			continue
		}

		// Skip the leading and trailing pipes
		paddedFields := reader.fieldSplitter.Split(line)
		npad := len(paddedFields)
		if npad < 2 {
			continue
		}
		fields := make([]string, npad-2)
		for i := range paddedFields {
			if i == 0 || i == npad-1 {
				continue
			}
			fields[i-1] = strings.TrimSpace(paddedFields[i])
		}

		if reader.headerStrings == nil {
			n := len(fields)
			reader.headerStrings = make([]string, n)
			for i := range n {
				reader.headerStrings[i] = strconv.Itoa(i + 1)
			}
			context.HeaderFieldNames = headerFieldNames(reader.headerStrings, dedupeFieldNames)
		} else {
			if !reader.readerOptions.AllowRaggedCSVInput && len(reader.headerStrings) != len(fields) {
				err := fmt.Errorf(
					"%s header/data length mismatch %d != %d at filename %s line %d",
					reader.formatDisplayName, len(reader.headerStrings), len(fields), filename, reader.inputLineNumber,
				)
				if reader.errorTracker.report(err, errorChannel) {
					return recordsAndContexts, true
				}
				continue
			}
		}

		record := arena.NewRecord()
		if !reader.readerOptions.AllowRaggedCSVInput {
			for i, field := range fields {
				arena.PutDeferred(record, reader.headerStrings[i], field, dedupeFieldNames)
			}
		} else {
			nh := int64(len(reader.headerStrings))
			nd := int64(len(fields))
			n := lib.IntMin2(nh, nd)
			var i int64
			for i = 0; i < n; i++ {
				field := fields[i]
				arena.PutDeferred(record, reader.headerStrings[i], field, dedupeFieldNames)
			}
			if nh < nd {
				// if header shorter than data: use 1-up itoa keys
				for i = nh; i < nd; i++ {
					key := strconv.FormatInt(i+1, 10)
					arena.PutDeferred(record, key, fields[i], dedupeFieldNames)
				}
			}
			if nh > nd {
				// if header longer than data: use "" values
				for i = nd; i < nh; i++ {
					_, err := record.PutReferenceMaybeDedupe(
						reader.headerStrings[i],
						mlrval.VOID.Copy(),
						dedupeFieldNames,
					)
					if err != nil {
						if reader.errorTracker.report(err, errorChannel) {
							return recordsAndContexts, true
						}
					}
				}
			}
		}

		context.UpdateForInputRecord()
		recordsAndContexts = append(recordsAndContexts, types.NewRecordAndContext(record, context))
	}

	return recordsAndContexts, false
}
