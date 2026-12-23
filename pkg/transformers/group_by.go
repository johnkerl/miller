package transformers

import (
	"fmt"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameGroupBy = "group-by"

var groupByOptions = []OptionSpec{}

var GroupBySetup = TransformerSetup{
	Verb:         verbNameGroupBy,
	UsageFunc:    transformerGroupByUsage,
	ParseCLIFunc: transformerGroupByParseCLI,
	IgnoresInput: false,
	Options:      groupByOptions,
}

func transformerGroupByUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options] {comma-separated field names}\n", "mlr", verbNameGroupBy)
	fmt.Fprintln(o, "Outputs records in batches having identical values at specified field names.")
	WriteVerbOptions(o, groupByOptions)
}

func transformerGroupByParseCLI(
	pargi *int,
	argc int,
	args []string,
	_ *cli.TOptions,
	doConstruct bool, // false for first pass of CLI-parse, true for second pass
) (RecordTransformer, error) {

	// Skip the verb name from the current spot in the mlr command line
	argi := *pargi
	argi++

	for argi < argc /* variable increment: 1 or 2 depending on flag */ {
		opt := args[argi]
		if !strings.HasPrefix(opt, "-") {
			break // No more flag options to process
		}
		if args[argi] == "--" {
			break // All transformers must do this so main-flags can follow verb-flags
		}

		if opt == "-h" || opt == "--help" {
			transformerGroupByUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		} else {
			return nil, cli.VerbErrorf(verbNameGroupBy, "option \"%s\" not recognized", opt)
		}
	}

	// Get the group-by field names from the command line
	if argi >= argc {
		return nil, cli.VerbErrorf(verbNameGroupBy, "group-by field names required")
	}
	groupByFieldNames := lib.SplitString(args[argi], ",")
	argi++

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerGroupBy(
		groupByFieldNames,
	)
	if err != nil {
		return nil, err
	}

	return transformer, nil
}

type TransformerGroupBy struct {
	// input
	groupByFieldNames []string

	// state
	// map from string to record slices
	store              *types.RecordStore
	recordListsByGroup *lib.OrderedMap[*[]types.RecordRef]
}

func NewTransformerGroupBy(
	groupByFieldNames []string,
) (*TransformerGroupBy, error) {

	tr := &TransformerGroupBy{
		groupByFieldNames: groupByFieldNames,

		store:              types.NewRecordStore(),
		recordListsByGroup: lib.NewOrderedMap[*[]types.RecordRef](),
	}

	return tr, nil
}

func (tr *TransformerGroupBy) Transform(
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
func (tr *TransformerGroupBy) EmitHeldRecords(emit func(*types.RecordAndContext)) {
	defer tr.store.Clear()

	for outer := tr.recordListsByGroup.Head; outer != nil; outer = outer.Next {
		for _, ref := range *outer.Value {
			emit(tr.store.Get(ref))
		}
	}
}
