// This file contains the interface for file-format-specific record-readers, as
// well as a collection of utility functions.

package input

import (
	"strconv"

	"github.com/johnkerl/miller/v6/pkg/types"
)

// Each scanner channel entry is a batch of records. One queued batch
// overlaps scanning with decoding and bounds the work left when head stops.
const readAheadBatches = 1

// Since Go is concurrent, the context struct (AWK-like variables such as
// FILENAME, NF, NF, FNR, etc.) needs to be duplicated and passed through the
// channels along with each record. Hence the initial context, which readers
// update on each new file/record, and the channel of types.RecordAndContext
// rather than channel of mlrval.Mlrmap.

type IRecordReader interface {
	Read(
		filenames []string,
		initialContext types.Context,
		readerChannel chan<- []*types.RecordAndContext, // list of *types.RecordAndContext
		errorChannel chan error,
		downstreamDoneChannel <-chan bool, // for mlr head
	)
}

// hasNonEmptyField returns true if any of the split-out fields is non-empty.
// A blank input line splits to zero fields or to a single empty field; a line
// consisting only of field separators splits to all-empty fields. Used by the
// CSV/TSV readers to support skipping trivial records at read time, when the
// skip-trivial-records verb is present in the then-chain. See issue #1535.
func hasNonEmptyField(fields []string) bool {
	for _, field := range fields {
		if field != "" {
			return true
		}
	}
	return false
}

// blankInputLineHint returns a hint to be appended to CSV/TSV header/data
// length mismatch errors when the offending input line is blank -- e.g. one
// or more blank lines at the end of the file. Without this, the bare
// mismatch error can be hard to act on, especially for large files. See
// issue #1572.
func blankInputLineHint(fields []string) string {
	if hasNonEmptyField(fields) {
		return ""
	}
	return "; this input line is blank -- use the skip-trivial-records verb to have blank input lines skipped"
}

// headerFieldNames returns the record keys which a header line produces: the
// header fields themselves, with repeated names renamed to name_2, name_3, etc.
// when dedupe is on, the same way as Mlrmap.PutReferenceMaybeDedupe does it.
// The readers put this in the context so that verbs such as unsparsify can see
// the full header even for ragged short rows. See issue #2286.
func headerFieldNames(header []string, dedupe bool) []string {
	fieldNames := make([]string, 0, len(header))
	seen := make(map[string]bool, len(header))
	isTaken := func(name string) bool { return seen[name] }
	nextSuffixes := make(map[string]int)
	for _, key := range header {
		if dedupe {
			key = dedupeFieldName(key, isTaken, nextSuffixes)
		} else if seen[key] {
			continue
		}
		seen[key] = true
		fieldNames = append(fieldNames, key)
	}
	return fieldNames
}

// headerKeys returns the record key for each column of a header line, and the
// headerFieldNames for the context. With dedupe on, the keys are already
// deduped, so the readers do not need to rename repeated names again for every
// record. With dedupe off, they are the header fields as they are.
func headerKeys(header []string, dedupe bool) (keys []string, fieldNames []string) {
	fieldNames = headerFieldNames(header, dedupe)
	if dedupe {
		return fieldNames, fieldNames
	}
	return header, fieldNames
}

// dedupeFieldName returns name if it is not taken, else the first of name_2,
// name_3, etc. which is not taken. The caller must then take the returned name.
// nextSuffixes has the next suffix to try for each repeated name, so that many
// fields with the same name do not each start again from 2. This needs names
// to stay taken between calls.
func dedupeFieldName(name string, isTaken func(string) bool, nextSuffixes map[string]int) string {
	if !isTaken(name) {
		return name
	}
	for i := max(nextSuffixes[name], 2); ; i++ {
		newName := name + "_" + strconv.Itoa(i)
		if !isTaken(newName) {
			nextSuffixes[name] = i + 1
			return newName
		}
	}
}
