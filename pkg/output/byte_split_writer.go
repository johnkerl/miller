package output

import (
	"bufio"
	"bytes"
	"errors"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

// ByteSplitWriter stages one record at a time. The regular asynchronous file
// writer cannot tell split how many encoded bytes a record will add in advance.
type ByteSplitWriter struct {
	options    *cli.TWriterOptions
	limit      int64
	filename   func(int64) string
	fileNumber int64
	file       *FileOutputHandler
	written    int64
	encoder    IRecordWriter
	record     bytes.Buffer
	stream     *bufio.Writer
}

func NewByteSplitWriter(options *cli.TWriterOptions, limit int64, filename func(int64) string) *ByteSplitWriter {
	w := &ByteSplitWriter{options: options, limit: limit, filename: filename}
	w.stream = bufio.NewWriter(&w.record)
	return w
}

func (w *ByteSplitWriter) WriteRecordAndContext(in *types.RecordAndContext) error {
	for {
		if w.encoder == nil {
			encoder, err := Create(w.options)
			if err != nil {
				return err
			}
			w.encoder = encoder
		}
		w.record.Reset()
		_, failed := channelWriterHandleBatch([]*types.RecordAndContext{in}, w.encoder, w.options, w.stream, false)
		if failed {
			return errors.New("exiting due to data error")
		}
		if err := w.stream.Flush(); err != nil {
			return err
		}
		if int64(w.record.Len()) <= w.limit-w.written {
			break
		}
		if w.file == nil {
			return cli.VerbErrorf("split", "record at NR=%d needs %d bytes including any header; -b limit is %d bytes",
				in.Context.NR, w.record.Len(), w.limit)
		}
		// Re-encode with a fresh writer so any new file header counts too.
		if err := w.Close(); err != nil {
			return err
		}
	}

	// Don't create or truncate the next file until the first record fits.
	if w.file == nil {
		w.fileNumber++
		file, err := NewFileWriteOutputHandler(w.filename(w.fileNumber), w.options)
		if err != nil {
			return err
		}
		w.file = file
	}
	n, err := w.file.bufferedOutputStream.Write(w.record.Bytes())
	w.written += int64(n)
	if err == nil && w.options.FlushOnEveryRecord {
		err = w.file.bufferedOutputStream.Flush()
	}
	return err
}

func (w *ByteSplitWriter) Close() error {
	if w.file == nil {
		return nil
	}
	file := w.file
	w.file = nil
	w.encoder = nil
	w.written = 0
	return errors.Join(file.bufferedOutputStream.Flush(), file.handle.Close())
}
