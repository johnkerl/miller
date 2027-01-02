package output

import (
	"bufio"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// IRecordWriter is the abstract interface for all record-writers.  They are
// specific to output file format, e.g. CSV, PPRINT, JSON, etc.
//
// Convention: nil outrec signifies end of record stream.
//
// The ChannelWriter will call bufferedOutputStream.Flush() after every record
// if the --fflush flag (writerOptions.FlushOnEveryRecord) is present, so each
// writer does not have to -- unless the writer retains records e.g. for PPRINT
// format.
type IRecordWriter interface {
	Write(
		outrec *mlrval.Mlrmap,
		context *types.Context,
		bufferedOutputStream *bufio.Writer,
		outputIsStdout bool,
	) error
}

// Batched writers already hold the first row for column sizing. Compare its
// field names in order without building a grouping key for every subsequent row.
func sameTableHeader(first, row *mlrval.Mlrmap) bool {
	if first.FieldCount != row.FieldCount {
		return false
	}
	a, b := first.Head, row.Head
	for a != nil {
		if a.Key != b.Key {
			return false
		}
		a, b = a.Next, b.Next
	}
	return true
}

// Compare in record order without constructing a new key for every row.
func sameStreamingHeader(header []string, record *mlrval.Mlrmap) bool {
	if int64(len(header)) != record.FieldCount {
		return false
	}
	entry := record.Head
	for _, name := range header {
		if name != entry.Key {
			return false
		}
		entry = entry.Next
	}
	return true
}
