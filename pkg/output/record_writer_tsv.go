package output

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/colorizer"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

type RecordWriterTSV struct {
	writerOptions     *cli.TWriterOptions
	needToPrintHeader bool
	firstRecordKeys   []string
	firstRecordNF     int64
}

func NewRecordWriterTSV(writerOptions *cli.TWriterOptions) (*RecordWriterTSV, error) {
	if writerOptions.OFS != "\t" {
		return nil, fmt.Errorf("for TSV, OFS cannot be altered")
	}
	if writerOptions.ORS != "\n" && writerOptions.ORS != "\r\n" {
		return nil, fmt.Errorf("for TSV, ORS must be newline or carriage-return/newline")
	}
	return &RecordWriterTSV{
		writerOptions:     writerOptions,
		needToPrintHeader: !writerOptions.HeaderlessOutput,
		firstRecordKeys:   nil,
		firstRecordNF:     -1,
	}, nil
}

func (writer *RecordWriterTSV) Write(
	outrec *mlrval.Mlrmap,
	_ *types.Context,
	bufferedOutputStream *bufio.Writer,
	outputIsStdout bool,
) error {
	if outrec == nil {
		// End of record stream: nothing special for this output format
		return nil
	}

	if writer.firstRecordKeys == nil {
		writer.firstRecordKeys = outrec.GetKeys()
		writer.firstRecordNF = int64(len(writer.firstRecordKeys))
	}

	if writer.needToPrintHeader {
		for pe := outrec.Head; pe != nil; pe = pe.Next {
			bufferedOutputStream.WriteString(
				colorizer.MaybeColorizeKey(
					lib.TSVEncodeField(pe.Key),
					outputIsStdout,
				),
			)

			if pe.Next != nil {
				bufferedOutputStream.WriteString(writer.writerOptions.OFS)
			}
		}

		bufferedOutputStream.WriteString(writer.writerOptions.ORS)

		writer.needToPrintHeader = false
	}

	// Check the shared prefix before writing any part of the row.
	var i int64
	for pe := outrec.Head; pe != nil && i < writer.firstRecordNF; pe = pe.Next {
		if pe.Key != writer.firstRecordKeys[i] {
			return fmt.Errorf(
				"TSV schema change: first keys \"%s\"; current keys \"%s\"",
				strings.Join(writer.firstRecordKeys, writer.writerOptions.OFS),
				strings.Join(outrec.GetKeys(), writer.writerOptions.OFS),
			)
		}
		i++
	}

	// Emit all fields, padding short rows to the first record's width.
	pe := outrec.Head
	for i := int64(0); i < max(outrec.FieldCount, writer.firstRecordNF); i++ {
		if i > 0 {
			bufferedOutputStream.WriteString(writer.writerOptions.OFS)
		}
		if pe != nil {
			bufferedOutputStream.WriteString(colorizer.MaybeColorizeValue(
				lib.TSVEncodeField(pe.Value.String()),
				outputIsStdout,
			))
			pe = pe.Next
		}
	}

	bufferedOutputStream.WriteString(writer.writerOptions.ORS)

	return nil
}
