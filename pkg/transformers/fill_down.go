package transformers

import (
	"fmt"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameFillDown = "fill-down"

var fillDownOptions = []OptionSpec{
	{Flag: "--all", Type: "bool", Desc: "Operate on all fields in the input."},
	{Flag: "-a", Aliases: []string{"--only-if-absent"}, Type: "bool", Desc: "If a given record has a missing value for a given field, fill that from the corresponding value from a previous record, if any. By default, a 'missing' field either is absent, or has the empty-string value. With -a, a field is 'missing' only if it is absent."},
	{Flag: "-f", Arg: "{a,b,c}", Type: "csv-list", Desc: "Field names for fill-down."},
	{Flag: "-g", Arg: "{a,b,c}", Type: "csv-list", Desc: "Fill independently within each group. Records missing any group-by field pass through unchanged."},
}

var FillDownSetup = TransformerSetup{
	Verb:         verbNameFillDown,
	UsageFunc:    transformerFillDownUsage,
	ParseCLIFunc: transformerFillDownParseCLI,
	IgnoresInput: false,
	Options:      fillDownOptions,
}

func transformerFillDownUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options]\n", "mlr", verbNameFillDown)
	fmt.Fprintln(o, "If a given record has a missing value for a given field, fill that from")
	fmt.Fprintln(o, "the corresponding value from a previous record, if any.")
	fmt.Fprintln(o, "By default, a 'missing' field either is absent, or has the empty-string value.")
	fmt.Fprintln(o, "With -a, a field is 'missing' only if it is absent.")
	fmt.Fprintln(o, "")
	WriteVerbOptions(o, fillDownOptions)
}

func transformerFillDownParseCLI(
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

	var fillDownFieldNames []string = nil
	var groupByFieldNames []string
	doAll := false
	onlyIfAbsent := false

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
			transformerFillDownUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-f":
			fillDownFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}

		case "-g":
			groupByFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}

		case "--all":
			doAll = true

		case "-a", "--only-if-absent":
			onlyIfAbsent = true

		default:
			return nil, cli.VerbErrorf(verb, "option \"%s\" not recognized", opt)
		}
	}

	if fillDownFieldNames == nil && !doAll {
		return nil, cli.VerbErrorf(verb, "-f field names or --all required")
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerFillDown(
		fillDownFieldNames,
		doAll,
		onlyIfAbsent,
	)
	if err != nil {
		return nil, err
	}

	transformer.groupByFieldNames = groupByFieldNames
	return transformer, nil
}

type TransformerFillDown struct {
	// input
	fillDownFieldNames []string
	groupByFieldNames  []string
	doAll              bool
	onlyIfAbsent       bool

	// state
	lastValuesByGroup map[string]map[string]*mlrval.Mlrval
}

func NewTransformerFillDown(
	fillDownFieldNames []string,
	doAll bool,
	onlyIfAbsent bool,
) (*TransformerFillDown, error) {
	return &TransformerFillDown{
		fillDownFieldNames: fillDownFieldNames,
		doAll:              doAll,
		onlyIfAbsent:       onlyIfAbsent,
		lastValuesByGroup:  make(map[string]map[string]*mlrval.Mlrval),
	}, nil
}

func (tr *TransformerFillDown) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)

	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record
		// Without -g, all records share the empty grouping key.
		groupingKey, ok := inrec.GetSelectedValuesJoined(tr.groupByFieldNames)
		if ok {
			lastValues := tr.lastValuesByGroup[groupingKey]
			if lastValues == nil {
				lastValues = make(map[string]*mlrval.Mlrval)
				tr.lastValuesByGroup[groupingKey] = lastValues
			}

			if tr.doAll {
				for pe := inrec.Head; pe != nil; pe = pe.Next {
					tr.fillField(inrec, pe.Key, pe.Value, lastValues)
				}
			} else {
				for _, name := range tr.fillDownFieldNames {
					tr.fillField(inrec, name, inrec.Get(name), lastValues)
				}
			}
		}
	}
	*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
	return nil
}

func (tr *TransformerFillDown) fillField(
	inrec *mlrval.Mlrmap,
	name string,
	value *mlrval.Mlrval,
	lastValues map[string]*mlrval.Mlrval,
) {
	if value != nil && (tr.onlyIfAbsent || !value.IsVoid()) {
		lastValues[name] = value.Copy()
	} else if prev := lastValues[name]; prev != nil {
		inrec.PutCopy(name, prev)
	}
}
