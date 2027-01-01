package transformers

import (
	"fmt"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameCountSimilar = "count-similar"

var countSimilarOptions = []OptionSpec{
	{Flag: "-g", Arg: "{a,b,c}", Type: "csv-list", Desc: "Group-by-field names for counts, e.g. a,b,c"},
	{Flag: "-o", Arg: "{name}", Type: "string", Desc: "Field name for output-counts. Defaults to \"count\"."},
}

var CountSimilarSetup = TransformerSetup{
	Verb:         verbNameCountSimilar,
	UsageFunc:    transformerCountSimilarUsage,
	ParseCLIFunc: transformerCountSimilarParseCLI,
	IgnoresInput: false,
	Options:      countSimilarOptions,
}

func transformerCountSimilarUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options]\n", "mlr", verbNameCountSimilar)
	fmt.Fprintf(o, "Ingests all records, then emits each record augmented by a count of\n")
	fmt.Fprintf(o, "the number of other records having the same group-by field values.\n")
	WriteVerbOptions(o, countSimilarOptions)
}

func transformerCountSimilarParseCLI(
	pargi *int,
	argc int,
	args []string,
	_ *cli.TOptions,
	doConstruct bool, // false for first pass of CLI-parse, true for second pass
) (RecordTransformer, error) {

	// Skip the verb name from the current spot in the mlr command line
	argi := *pargi
	verb := args[argi]
	argi++

	var groupByFieldNames []string = nil
	counterFieldName := "count"

	var err error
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
			transformerCountSimilarUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-g":
			groupByFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}

		case "-o":
			counterFieldName, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}

		default:
			return nil, cli.VerbErrorf(verb, "option \"%s\" not recognized", opt)
		}
	}

	if groupByFieldNames == nil {
		return nil, cli.VerbErrorf(verb, "-g field names required")
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerCountSimilar(
		groupByFieldNames,
		counterFieldName,
	)
	if err != nil {
		return nil, err
	}

	return transformer, nil
}

type TransformerCountSimilar struct {
	// Input:
	groupByFieldNames []string
	counterFieldName  string

	// State:
	store              *types.RecordStore
	recordListsByGroup *lib.OrderedMap[*[]types.RecordRef] // map from string to records
}

func NewTransformerCountSimilar(
	groupByFieldNames []string,
	counterFieldName string,
) (*TransformerCountSimilar, error) {
	tr := &TransformerCountSimilar{
		groupByFieldNames:  groupByFieldNames,
		counterFieldName:   counterFieldName,
		store:              types.NewRecordStore(),
		recordListsByGroup: lib.NewOrderedMap[*[]types.RecordRef](),
	}
	return tr, nil
}

func (tr *TransformerCountSimilar) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)
	inrec := inrecAndContext.Record

	groupingKey, ok := inrec.GetSelectedValuesJoined(tr.groupByFieldNames)
	if !ok { // This particular record doesn't have the specified fields; ignore
		return nil
	}

	recordListForGroup := tr.recordListsByGroup.Get(groupingKey)
	if recordListForGroup == nil { // first time
		recordListForGroup = &[]types.RecordRef{}
		tr.recordListsByGroup.Put(groupingKey, recordListForGroup)
	}

	*recordListForGroup = append(*recordListForGroup, tr.store.Add(inrecAndContext))
	return nil
}

// EmitHeldRecords implements RecordHolder.
func (tr *TransformerCountSimilar) EmitHeldRecords(emit func(*types.RecordAndContext)) {
	defer tr.store.Clear()

	for outer := tr.recordListsByGroup.Head; outer != nil; outer = outer.Next {
		// TODO: make 64-bit friendly
		groupSize := len(*outer.Value)
		mgroupSize := mlrval.FromInt(int64(groupSize))
		for _, ref := range *outer.Value {
			recordAndContext := tr.store.Get(ref)
			recordAndContext.Record.PutCopy(tr.counterFieldName, mgroupSize)
			emit(recordAndContext)
		}
	}
}
