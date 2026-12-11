package transformers

import (
	"fmt"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/input"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNamePaste = "paste"

var pasteOptions = []OptionSpec{
	{Flag: "-f", Arg: "{filename}", Type: "filename", Desc: "File whose records are to be pasted alongside the main input. May be given more than once; files are pasted in the order given."},
}

var PasteSetup = TransformerSetup{
	Verb:         verbNamePaste,
	UsageFunc:    transformerPasteUsage,
	ParseCLIFunc: transformerPasteParseCLI,
	IgnoresInput: false,
	Options:      pasteOptions,
}

func transformerPasteUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options]\n", "mlr", verbNamePaste)
	fmt.Fprintf(o, "Combines records from the main input with records from the files given with -f,\n")
	fmt.Fprintf(o, "side by side, like the system \"paste\" command but for record streams: the Nth\n")
	fmt.Fprintf(o, "main-input record gets the fields of the Nth record of each -f file.\n")
	fmt.Fprintf(o, "If a field name is present in more than one input, the value from the later input\n")
	fmt.Fprintf(o, "wins (the main input first, then the -f files in the order given), and the field\n")
	fmt.Fprintf(o, "keeps its original position. Use \"rename\" or \"reorder\" beforehand if this is not\n")
	fmt.Fprintf(o, "what you want.\n")
	fmt.Fprintf(o, "If the inputs have different numbers of records, the output has as many records\n")
	fmt.Fprintf(o, "as the longest input: records from the shorter inputs are simply absent from the\n")
	fmt.Fprintf(o, "trailing output records. Since Miller needs all -f files up front, they are\n")
	fmt.Fprintf(o, "loaded into memory in full.\n")
	WriteVerbOptions(o, pasteOptions)
	fmt.Fprintf(o, "File-format options default to those for the main input, but may be overridden\n")
	fmt.Fprintf(o, "for the -f files as with \"%s join\": -i {format name}, --icsv, --ijson, etc.,\n", "mlr")
	fmt.Fprintf(o, "--ifs, --ips, --irs, --repifs, --implicit-csv-header, and so on. Please see\n")
	fmt.Fprintf(o, "\"%s join --help\" and \"%s --help\" for more information.\n", "mlr", "mlr")
	fmt.Fprintf(o, "Example: %s --icsv --opprint paste -f b.csv -f c.csv a.csv\n", "mlr")
}

func transformerPasteParseCLI(
	pargi *int,
	argc int,
	args []string,
	mainOptions *cli.TOptions,
	doConstruct bool, // false for first pass of CLI-parse, true for second pass
) (RecordTransformer, error) {

	// Skip the verb name from the current spot in the mlr command line
	argi := *pargi
	verb := args[argi]
	argi++

	var fileNames []string
	var readerOptions cli.TOptions
	if mainOptions != nil { // for 'mlr --usage-all-verbs', it's nil
		readerOptions = *mainOptions // struct copy
	}

	for argi < argc /* variable increment: 1 or 2 depending on flag */ {
		opt := args[argi]
		if !strings.HasPrefix(opt, "-") {
			break // No more flag options to process
		}
		if args[argi] == "--" {
			break // All transformers must do this so main-flags can follow verb-flags
		}
		argi++

		switch opt {
		case "-h", "--help":
			transformerPasteUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-f":
			fileName, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			fileNames = append(fileNames, fileName)

		default:
			// As in join: let the input-format flags apply to the -f files only.
			largi := argi - 1
			handled, err := cli.FLAG_TABLE.Parse(args, argc, &largi, &readerOptions)
			if err != nil {
				return nil, err
			}
			if !handled {
				return nil, cli.VerbErrorf(verb, "option \"%s\" not recognized", opt)
			}
			argi = largi
		}
	}

	if err := cli.FinalizeReaderOptions(&readerOptions.ReaderOptions); err != nil {
		return nil, cli.VerbErrorf(verb, "%v", err)
	}

	if len(fileNames) == 0 {
		return nil, cli.VerbErrorf(verb, "at least one -f option is required")
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	return NewTransformerPaste(fileNames, &readerOptions), nil
}

type TransformerPaste struct {
	fileNames     []string
	readerOptions *cli.TOptions

	ingested bool
	// One slice of records per -f file.
	recordsByFile [][]*types.RecordAndContext
	// Number of main-input records seen so far.
	numMainRecords int
}

func NewTransformerPaste(fileNames []string, readerOptions *cli.TOptions) *TransformerPaste {
	return &TransformerPaste{
		fileNames:     fileNames,
		readerOptions: readerOptions,
	}
}

func (tr *TransformerPaste) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)

	if !tr.ingested { // First call
		if err := tr.ingestFiles(); err != nil {
			return err
		}
		tr.ingested = true
	}

	if !inrecAndContext.EndOfStream {
		if inrecAndContext.Record != nil { // else e.g. an OutputString pass-through
			tr.mergeInto(inrecAndContext.Record, tr.numMainRecords)
			tr.numMainRecords++
		}
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
		return nil
	}

	// End of stream: the -f files may be longer than the main input.
	for i := tr.numMainRecords; ; i++ {
		var outrec *mlrval.Mlrmap = nil
		var context *types.Context = nil
		for _, records := range tr.recordsByFile {
			if i < len(records) {
				if outrec == nil {
					outrec = mlrval.NewMlrmapAsRecord()
					context = &records[i].Context
				}
				outrec.Merge(records[i].Record)
			}
		}
		if outrec == nil {
			break
		}
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, types.NewRecordAndContext(outrec, context))
	}
	*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	return nil
}

// mergeInto adds the fields of the index-th record of each -f file, if any, to the given record.
func (tr *TransformerPaste) mergeInto(inrec *mlrval.Mlrmap, index int) {
	for _, records := range tr.recordsByFile {
		if index < len(records) {
			inrec.Merge(records[index].Record)
		}
	}
}

// ingestFiles reads every -f file, in full, into memory.
func (tr *TransformerPaste) ingestFiles() error {
	for _, fileName := range tr.fileNames {
		records, err := tr.ingestFile(fileName)
		if err != nil {
			return err
		}
		tr.recordsByFile = append(tr.recordsByFile, records)
	}
	return nil
}

func (tr *TransformerPaste) ingestFile(fileName string) ([]*types.RecordAndContext, error) {
	recordReader, err := input.Create(&tr.readerOptions.ReaderOptions, 1)
	if err != nil {
		return nil, err
	}

	initialContext := types.NewNilContext()
	initialContext.UpdateForStartOfFile(fileName)

	readerChannel := make(chan []*types.RecordAndContext, 2)
	errorChannel := make(chan error, 1)
	downstreamDoneChannel := make(chan bool, 1)

	fileNameArray := [1]string{fileName}
	go recordReader.Read(fileNameArray[:], *initialContext, readerChannel, errorChannel, downstreamDoneChannel)

	records := []*types.RecordAndContext{}
	for {
		select {
		case err := <-errorChannel:
			return nil, err

		case recsAndContexts := <-readerChannel:
			lib.InternalCodingErrorIf(len(recsAndContexts) != 1)
			recAndContext := recsAndContexts[0]
			if recAndContext.EndOfStream {
				// The reader may send an error just before its end-of-stream
				// marker, on a separate channel; check for it as join does.
				select {
				case err := <-errorChannel:
					return nil, err
				default:
				}
				return records, nil
			}
			if recAndContext.Record != nil {
				records = append(records, recAndContext)
			}
		}
	}
}
