package transformers

import (
	"bytes"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameNest = "nest"

var nestOptions = []OptionSpec{
	{Flag: "--explode", Type: "bool", Desc: "Explode field values into separate fields/records. One of --explode or --implode is required."},
	{Flag: "--implode", Type: "bool", Desc: "Reverse of --explode. One of --explode or --implode is required."},
	{Flag: "--values", Type: "bool", Desc: "Operate on field values. One of --values or --pairs is required."},
	{Flag: "--pairs", Type: "bool", Desc: "Operate on field key-value pairs. One of --values or --pairs is required."},
	{Flag: "--across-records", Type: "bool", Desc: "Explode/implode across records. One of --across-records or --across-fields is required."},
	{Flag: "--across-fields", Type: "bool", Desc: "Explode/implode across fields. One of --across-records or --across-fields is required."},
	{Flag: "-f", Arg: "{field name}", Type: "string", Desc: "Required field name to operate on."},
	{Flag: "-r", Arg: "{field names}", Type: "regex", Desc: "Regular expression for field names. With --explode, operate on each match. With --implode --values --across-fields, join nonempty matching values in record order."},
	{Flag: "-o", Arg: "{field name}", Type: "string", Desc: "Output field for --implode --values --across-fields -r. Defaults to the pattern text."},
	{Flag: "-g", Arg: "{a,b,c}", Type: "csv-list", Desc: "Group-by field names. Implodes all other fields across records, giving one output record per group. Implies --implode --values --across-records; use this instead of -f or -r."},
	{Flag: "--uniq", Type: "bool", Desc: "With -g, keep only distinct values within each imploded field, in order of first appearance."},
	{Flag: "--nested-fs", Arg: "{string}", Type: "string", Desc: "Field separator for nested values. Defaults to \";\"."},
	{Flag: "--nested-ps", Arg: "{string}", Type: "string", Desc: "Pair separator for nested key-value pairs. Defaults to \":\"."},
	{Flag: "--evar", Arg: "{string}", Type: "string", Desc: "Shorthand for --explode --values --across-records --nested-fs {string}."},
	{Flag: "--ivar", Arg: "{string}", Type: "string", Desc: "Shorthand for --implode --values --across-records --nested-fs {string}."},
}

var NestSetup = TransformerSetup{
	Verb:         verbNameNest,
	UsageFunc:    transformerNestUsage,
	ParseCLIFunc: transformerNestParseCLI,
	IgnoresInput: false,
	Options:      nestOptions,
}

func transformerNestUsage(
	o *os.File,
) {
	argv0 := "mlr"
	verb := verbNameNest

	fmt.Fprintf(o, "Usage: %s %s [options]\n", argv0, verb)
	fmt.Fprintf(o, "Explodes specified field values into separate fields/records, or reverses this.\n")
	WriteVerbOptions(o, nestOptions)
	fmt.Fprintf(o, "Please use \"%s --usage-separator-options\" for information on specifying separators.\n",
		argv0)

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "Examples:\n")

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "  %s %s --explode --values --across-records -f x\n", argv0, verb)
	fmt.Fprintf(o, "  with input record \"x=a;b;c,y=d\" produces output records\n")
	fmt.Fprintf(o, "    \"x=a,y=d\"\n")
	fmt.Fprintf(o, "    \"x=b,y=d\"\n")
	fmt.Fprintf(o, "    \"x=c,y=d\"\n")
	fmt.Fprintf(o, "  Use --implode to do the reverse.\n")

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "  %s %s --explode --values --across-fields -f x\n", argv0, verb)
	fmt.Fprintf(o, "  with input record \"x=a;b;c,y=d\" produces output records\n")
	fmt.Fprintf(o, "    \"x_1=a,x_2=b,x_3=c,y=d\"\n")
	fmt.Fprintf(o, "  Use --implode to do the reverse.\n")

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "  %s %s --explode --pairs --across-records -f x\n", argv0, verb)
	fmt.Fprintf(o, "  with input record \"x=a:1;b:2;c:3,y=d\" produces output records\n")
	fmt.Fprintf(o, "    \"a=1,y=d\"\n")
	fmt.Fprintf(o, "    \"b=2,y=d\"\n")
	fmt.Fprintf(o, "    \"c=3,y=d\"\n")

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "  %s %s --explode --pairs --across-fields -f x\n", argv0, verb)
	fmt.Fprintf(o, "  with input record \"x=a:1;b:2;c:3,y=d\" produces output records\n")
	fmt.Fprintf(o, "    \"a=1,b=2,c=3,y=d\"\n")

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "  %s %s -g x\n", argv0, verb)
	fmt.Fprintf(o, "  with input records \"x=a,y=1,z=3\" and \"x=a,y=2,z=3\" produces output record\n")
	fmt.Fprintf(o, "    \"x=a,y=1;2,z=3;3\"\n")
	fmt.Fprintf(o, "  or, with --uniq,\n")
	fmt.Fprintf(o, "    \"x=a,y=1;2,z=3\"\n")

	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "Notes:\n")
	fmt.Fprintf(o, "* With --pairs, --implode doesn't make sense since the original field name has\n")
	fmt.Fprintf(o, "  been lost.\n")
	fmt.Fprintf(o, "* The combination \"--implode --values --across-records\", and -g, are non-streaming:\n")
	fmt.Fprintf(o, "  no output records are produced until all input records have been read. In\n")
	fmt.Fprintf(o, "  particular, this means it won't work in `tail -f` contexts. But all other flag\n")
	fmt.Fprintf(o, "  combinations result in streaming (`tail -f` friendly) data processing.\n")
	fmt.Fprintf(o, "  If input is coming from `tail -f`, be sure to use `--records-per-batch 1`.\n")
	fmt.Fprintf(o, "* It's up to you to ensure that the nested-fs is distinct from your data's IFS:\n")
	fmt.Fprintf(o, "  e.g. by default the former is semicolon and the latter is comma.\n")
	fmt.Fprintf(o, "See also %s reshape.\n", argv0)
}

func transformerNestParseCLI(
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

	// Parse local flags
	fieldName := ""
	outputName := ""
	var groupByFieldNames []string
	doUniq := false
	doRegexes := false
	nestedFS := ";"
	nestedPS := ":"
	doExplode := true
	doPairs := true
	doAcrossFields := true
	doExplodeSpecified := false
	doPairsSpecified := false
	doAcrossFieldsSpecified := false
	evfs := ""
	ivfs := ""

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
			transformerNestUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-f":
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			fieldName = s

		case "-r":
			doRegexes = true
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			fieldName = s

		case "-o":
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			if s == "" {
				return nil, cli.VerbErrorf(verb, "-o requires a nonempty output field name")
			}
			outputName = s

		case "-g":
			ss, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			groupByFieldNames = ss

		case "--uniq":
			doUniq = true

		case "--explode", "-e":
			doExplode = true
			doExplodeSpecified = true
		case "--implode", "-i":
			doExplode = false
			doExplodeSpecified = true

		case "--values", "-v":
			doPairs = false
			doPairsSpecified = true
		case "--pairs", "-p":
			doPairs = true
			doPairsSpecified = true

		case "--across-fields", "-F":
			doAcrossFields = true
			doAcrossFieldsSpecified = true
		case "--across-records", "-R":
			doAcrossFields = false
			doAcrossFieldsSpecified = true

		case "--nested-fs", "-S":
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			nestedFS = s
		case "--nested-ps", "-P":
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			nestedPS = s

		case "--evar":
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			evfs = s
			doExplode = true
			doExplodeSpecified = true
			doPairs = false
			doPairsSpecified = true
			doAcrossFields = false
			doAcrossFieldsSpecified = true

		case "--ivar":
			s, err := cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			ivfs = s
			doExplode = false
			doExplodeSpecified = true
			doPairs = false
			doPairsSpecified = true
			doAcrossFields = false
			doAcrossFieldsSpecified = true

		default:
			transformerNestUsage(os.Stderr)
			return nil, fmt.Errorf("%s %s: option \"%s\" not recognized", "mlr", verb, opt)
		}
	}

	if evfs != "" {
		doExplode = true
		doPairs = false
		doAcrossFields = false
		nestedFS = evfs
	}
	if ivfs != "" {
		doExplode = false
		doPairs = false
		doAcrossFields = false
		nestedFS = ivfs
	}

	if doUniq && groupByFieldNames == nil {
		return nil, cli.VerbErrorf(verb, "--uniq requires -g")
	}
	if groupByFieldNames != nil {
		if fieldName != "" || outputName != "" {
			return nil, cli.VerbErrorf(verb, "-g cannot be combined with -f, -r, or -o")
		}
		if (doExplodeSpecified && doExplode) || (doPairsSpecified && doPairs) ||
			(doAcrossFieldsSpecified && doAcrossFields) {
			return nil, cli.VerbErrorf(verb, "-g requires --implode --values --across-records")
		}
		*pargi = argi
		if !doConstruct { // All transformers must do this for main command-line parsing
			return nil, nil
		}
		return newTransformerNestByGroup(groupByFieldNames, nestedFS, doUniq), nil
	}

	if fieldName == "" {
		transformerNestUsage(os.Stderr)
		return nil, fmt.Errorf("%s %s: -f, -r, or -g is required", "mlr", verb)
	}
	if !doExplodeSpecified {
		transformerNestUsage(os.Stderr)
		return nil, fmt.Errorf("%s %s: --explode or --implode is required", "mlr", verb)
	}
	if !doPairsSpecified {
		transformerNestUsage(os.Stderr)
		return nil, fmt.Errorf("%s %s: --values or --pairs is required", "mlr", verb)
	}
	if !doAcrossFieldsSpecified {
		transformerNestUsage(os.Stderr)
		return nil, fmt.Errorf("%s %s: --across-records or --across-fields is required", "mlr", verb)
	}
	if doPairs && !doExplode {
		transformerNestUsage(os.Stderr)
		return nil, fmt.Errorf("%s %s: --implode with --pairs doesn't make sense", "mlr", verb)
	}
	if doRegexes && !doExplode && !doAcrossFields {
		return nil, cli.VerbErrorf(verb, "-r with --implode requires --across-fields")
	}
	if outputName != "" && (doExplode || !doRegexes) {
		return nil, cli.VerbErrorf(verb, "-o requires --implode --values --across-fields -r")
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerNest(
		fieldName,
		doRegexes,
		nestedFS,
		nestedPS,
		doExplode,
		doPairs,
		doAcrossFields,
	)
	if err != nil {
		return nil, err
	}

	if doRegexes && !doExplode {
		transformer.recordTransformerFunc = transformer.implodeMatchingFields
		if outputName != "" {
			transformer.fieldName = outputName
		}
	}

	return transformer, nil
}

type TransformerNest struct {
	fieldName string
	nestedFS  string
	nestedPS  string

	doRegexes  bool
	fieldRegex *regexp.Regexp // when doRegexes, for matching field names

	// For implode across fields (when !doRegexes)
	regex *regexp.Regexp

	// For implode across records
	otherKeysToOtherValuesToBuckets *lib.OrderedMap[*lib.OrderedMap[*tNestBucket]]

	// For implode by group
	groupByFieldNames []string
	doUniq            bool
	groups            *lib.OrderedMap[*tNestGroup]

	recordTransformerFunc RecordTransformerFunc
}

func NewTransformerNest(
	fieldName string,
	doRegexes bool,
	nestedFS string,
	nestedPS string,
	doExplode bool,
	doPairs bool,
	doAcrossFields bool,
) (*TransformerNest, error) {

	tr := &TransformerNest{
		fieldName: fieldName,
		doRegexes: doRegexes,
		nestedFS:  cli.SeparatorFromArg(nestedFS), // "pipe" -> "|", etc
		nestedPS:  cli.SeparatorFromArg(nestedPS),
	}

	// For implode across fields: regex to match exploded form (e.g. x_1, x_2)
	if doRegexes {
		fieldRegex, err := lib.CompileMillerRegex(fieldName)
		if err != nil {
			return nil, cli.VerbErrorf(verbNameNest, "cannot compile regex [%s]", fieldName)
		}
		tr.fieldRegex = fieldRegex
		// implode uses fieldRegex directly when doRegexes
		tr.regex = fieldRegex
	} else {
		regexString := "^" + regexp.QuoteMeta(fieldName) + "_[0-9]+$"
		regex, err := lib.CompileMillerRegex(regexString)
		if err != nil {
			return nil, cli.VerbErrorf(verbNameNest, "cannot compile regex [%s]", regexString)
		}
		tr.regex = regex
	}

	// For implode across records
	tr.otherKeysToOtherValuesToBuckets = lib.NewOrderedMap[*lib.OrderedMap[*tNestBucket]]()

	if doExplode {
		if doPairs {
			if doAcrossFields {
				tr.recordTransformerFunc = tr.explodePairsAcrossFields
			} else {
				tr.recordTransformerFunc = tr.explodePairsAcrossRecords
			}
		} else {
			if doAcrossFields {
				tr.recordTransformerFunc = tr.explodeValuesAcrossFields
			} else {
				tr.recordTransformerFunc = tr.explodeValuesAcrossRecords
			}
		}
	} else {
		if doPairs {
			lib.InternalCodingErrorIf(true)
			// Should have been caught in CLI-parser.
		} else {
			if doAcrossFields {
				tr.recordTransformerFunc = tr.implodeValuesAcrossFields
			} else {
				tr.recordTransformerFunc = tr.implodeValueAcrossRecords
			}
		}
	}

	return tr, nil
}

func newTransformerNestByGroup(
	groupByFieldNames []string,
	nestedFS string,
	doUniq bool,
) *TransformerNest {
	tr := &TransformerNest{
		nestedFS:          cli.SeparatorFromArg(nestedFS), // "pipe" -> "|", etc
		groupByFieldNames: groupByFieldNames,
		doUniq:            doUniq,
		groups:            lib.NewOrderedMap[*tNestGroup](),
	}
	tr.recordTransformerFunc = tr.implodeByGroup
	return tr
}

func (tr *TransformerNest) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)
	return tr.recordTransformerFunc(inrecAndContext, outputRecordsAndContexts, inputDownstreamDoneChannel, outputDownstreamDoneChannel)
}

// getMatchingFieldNames returns field names matching tr.fieldRegex in record order.
// When !tr.doRegexes, returns [tr.fieldName] if present, else [].
func (tr *TransformerNest) getMatchingFieldNames(inrec *mlrval.Mlrmap) []string {
	if !tr.doRegexes {
		if inrec.Get(tr.fieldName) != nil {
			return []string{tr.fieldName}
		}
		return nil
	}
	var names []string
	for pe := inrec.Head; pe != nil; pe = pe.Next {
		if tr.fieldRegex.MatchString(pe.Key) {
			names = append(names, pe.Key)
		}
	}
	return names
}

func (tr *TransformerNest) explodeValuesAcrossFields(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {

		inrec := inrecAndContext.Record
		fieldNames := tr.getMatchingFieldNames(inrec)
		if len(fieldNames) == 0 {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}

		for _, fieldName := range fieldNames {
			originalEntry := inrec.GetEntry(fieldName)
			if originalEntry == nil {
				continue
			}

			recordEntry := originalEntry
			mvalue := originalEntry.Value
			svalue := mvalue.String()

			// Not lib.SplitString so 'x=' will map to 'x_1=', rather than no field at all
			pieces := strings.Split(svalue, tr.nestedFS)
			i := 1
			for _, piece := range pieces {
				key := fieldName + "_" + strconv.Itoa(i)
				value := mlrval.FromDeferredType(piece)
				recordEntry = inrec.PutReferenceAfter(recordEntry, key, value)
				i++
			}

			inrec.Unlink(originalEntry)
		}
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)

	} else {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

func (tr *TransformerNest) explodeValuesAcrossRecords(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record
		fieldNames := tr.getMatchingFieldNames(inrec)
		if len(fieldNames) == 0 {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}
		fieldName := fieldNames[0]

		mvalue := inrec.Get(fieldName)
		if mvalue == nil {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}
		svalue := mvalue.String()

		// Not lib.SplitString so 'x=' will map to 'x=', rather than no field at all
		pieces := strings.SplitSeq(svalue, tr.nestedFS)
		for piece := range pieces {
			outrec := inrec.Copy()
			outrec.PutReference(fieldName, mlrval.FromDeferredType(piece))
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, types.NewRecordAndContext(outrec, &inrecAndContext.Context))
		}

	} else {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

// putReferenceAfterOrFirst is PutReferenceAfter, but with a nil entry meaning the start of the record,
// both as argument and as return value.
func putReferenceAfterOrFirst(
	record *mlrval.Mlrmap,
	entry *mlrval.MlrmapEntry,
	key string,
	value *mlrval.Mlrval,
) *mlrval.MlrmapEntry {
	if entry == nil {
		record.PrependReference(key, value)
		if record.Head.Key != key { // replaced further on in the record
			return nil
		}
		return record.Head
	}
	return record.PutReferenceAfter(entry, key, value)
}

func (tr *TransformerNest) explodePairsAcrossFields(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {

		inrec := inrecAndContext.Record
		fieldNames := tr.getMatchingFieldNames(inrec)
		if len(fieldNames) == 0 {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}

		for _, fieldName := range fieldNames {
			originalEntry := inrec.GetEntry(fieldName)
			if originalEntry == nil {
				continue
			}

			mvalue := originalEntry.Value
			svalue := mvalue.String()

			recordEntry := originalEntry.Prev
			inrec.Unlink(originalEntry)
			// Not lib.SplitString so 'x=' will map to 'x=', rather than no field at all
			pieces := strings.SplitSeq(svalue, tr.nestedFS)
			for piece := range pieces {
				pair := strings.SplitN(piece, tr.nestedPS, 2)
				if len(pair) == 2 { // there is a pair
					recordEntry = putReferenceAfterOrFirst(
						inrec,
						recordEntry,
						pair[0],
						mlrval.FromDeferredType(pair[1]),
					)
				} else { // there is not a pair
					recordEntry = putReferenceAfterOrFirst(
						inrec,
						recordEntry,
						fieldName,
						mlrval.FromDeferredType(piece),
					)
				}
			}
		}
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)

	} else {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

func (tr *TransformerNest) explodePairsAcrossRecords(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record
		fieldNames := tr.getMatchingFieldNames(inrec)
		if len(fieldNames) == 0 {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}
		fieldName := fieldNames[0]

		mvalue := inrec.Get(fieldName)
		if mvalue == nil {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}

		svalue := mvalue.String()

		// Not lib.SplitString so 'x=' will map to 'x=', rather than no record at all
		pieces := strings.SplitSeq(svalue, tr.nestedFS)
		for piece := range pieces {
			outrec := inrec.Copy()

			originalEntry := outrec.GetEntry(fieldName)
			previousEntry := originalEntry.Prev
			outrec.Unlink(originalEntry)

			// Put the new field where the old one was -- unless there's already a field with the new
			// name, in which case replace its value.
			pair := strings.SplitN(piece, tr.nestedPS, 2)
			if len(pair) == 2 { // there is a pair
				putReferenceAfterOrFirst(outrec, previousEntry, pair[0], mlrval.FromDeferredType(pair[1]))
			} else { // there is not a pair
				putReferenceAfterOrFirst(outrec, previousEntry, fieldName, mlrval.FromDeferredType(piece))
			}

			*outputRecordsAndContexts = append(*outputRecordsAndContexts, types.NewRecordAndContext(outrec, &inrecAndContext.Context))
		}

	} else {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

func (tr *TransformerNest) implodeValuesAcrossFields(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record

		var previousEntry *mlrval.MlrmapEntry = nil
		fieldCount := 0
		var buffer bytes.Buffer
		for pe := inrec.Head; pe != nil; /* increment in loop */ {
			if tr.regex.MatchString(pe.Key) {
				if fieldCount > 0 {
					buffer.WriteString(tr.nestedFS)
				}
				buffer.WriteString(pe.Value.String())
				fieldCount++

				// Keep the location so we can implode in-place.
				if previousEntry == nil {
					previousEntry = pe.Prev
				}
				pnext := pe.Next
				inrec.Unlink(pe)
				pe = pnext
			} else {
				pe = pe.Next
			}
		}

		if fieldCount > 0 {
			newValue := mlrval.FromString(buffer.String())
			if previousEntry == nil { // No record before the unlinked one, i.e. list-head.
				inrec.PrependReference(tr.fieldName, newValue)
			} else {
				inrec.PutReferenceAfter(previousEntry, tr.fieldName, newValue)
			}
		}

		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)

	} else {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

// Join matching fields in record order. Rename uses the existing output slot when present.
func (tr *TransformerNest) implodeMatchingFields(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext,
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {
		record := inrecAndContext.Record
		var first *mlrval.MlrmapEntry
		var values []string
		for entry := record.Head; entry != nil; {
			next := entry.Next
			if tr.fieldRegex.MatchString(entry.Key) {
				if !entry.Value.IsEmptyString() {
					values = append(values, entry.Value.String())
				}
				if first == nil {
					first = entry
				} else {
					record.Unlink(entry)
				}
			}
			entry = next
		}
		if first != nil {
			first.Value = mlrval.FromString(strings.Join(values, tr.nestedFS))
			if first.Key != tr.fieldName {
				record.Rename(first.Key, tr.fieldName)
			}
		}
	}
	*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
	return nil
}

func (tr *TransformerNest) implodeValueAcrossRecords(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record

		originalEntry := inrec.GetEntry(tr.fieldName)
		if originalEntry == nil {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}

		fieldValueCopy := originalEntry.Value.Copy()

		// Don't unset tr.fieldName in the record, so we can implode in-place at the end.
		otherKeysJoined := inrec.GetKeysJoinedExcept(originalEntry)
		var otherValuesToBuckets *lib.OrderedMap[*tNestBucket] = nil
		iOtherValuesToBuckets := tr.otherKeysToOtherValuesToBuckets.Get(otherKeysJoined)
		if iOtherValuesToBuckets == nil {
			otherValuesToBuckets = lib.NewOrderedMap[*tNestBucket]()
			tr.otherKeysToOtherValuesToBuckets.Put(otherKeysJoined, otherValuesToBuckets)
		} else {
			otherValuesToBuckets = iOtherValuesToBuckets
		}

		otherValuesJoined := inrec.GetValuesJoinedExcept(originalEntry)
		bucket := otherValuesToBuckets.Get(otherValuesJoined)
		if bucket == nil {
			bucket = newNestBucket(inrec)
			otherValuesToBuckets.Put(otherValuesJoined, bucket)
		}

		pair := mlrval.NewMlrmapAsRecord()
		pair.PutReference(tr.fieldName, fieldValueCopy)
		bucket.pairs = append(bucket.pairs, pair)

	} else { // end of input stream

		for pe := tr.otherKeysToOtherValuesToBuckets.Head; pe != nil; pe = pe.Next {
			otherValuesToBuckets := pe.Value
			for pf := otherValuesToBuckets.Head; pf != nil; pf = pf.Next {
				var buffer bytes.Buffer
				bucket := pf.Value
				outrec := bucket.representative
				bucket.representative = nil // ownership transfer

				i := 0
				for _, pr := range bucket.pairs {
					if i > 0 {
						buffer.WriteString(tr.nestedFS)
					}
					i++
					buffer.WriteString(pr.Head.Value.String())
				}

				// tr.fieldName was already present so we'll overwrite it in-place here.
				outrec.PutReference(tr.fieldName, mlrval.FromString(buffer.String()))
				*outputRecordsAndContexts = append(*outputRecordsAndContexts, types.NewRecordAndContext(outrec, &inrecAndContext.Context))
			}
		}

		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

// implodeByGroup joins the values of every non-group-by field, with one output
// record per distinct combination of group-by values. Records lacking any of
// the group-by fields are passed through.
func (tr *TransformerNest) implodeByGroup(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record

		groupingKey, ok := inrec.GetSelectedValuesJoined(tr.groupByFieldNames)
		if !ok {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
			return nil
		}

		group := tr.groups.Get(groupingKey)
		if group == nil {
			group = &tNestGroup{
				outrec: mlrval.NewMlrmapAsRecord(),
				values: make(map[string][]string),
				seen:   make(map[[2]string]bool),
			}
			tr.groups.Put(groupingKey, group)
		}

		for pe := inrec.Head; pe != nil; pe = pe.Next {
			if !group.outrec.Has(pe.Key) {
				group.outrec.PutReference(pe.Key, pe.Value)
			}
			if slices.Contains(tr.groupByFieldNames, pe.Key) {
				continue
			}
			value := pe.Value.String()
			if tr.doUniq {
				if group.seen[[2]string{pe.Key, value}] {
					continue
				}
				group.seen[[2]string{pe.Key, value}] = true
			}
			group.values[pe.Key] = append(group.values[pe.Key], value)
		}

	} else { // end of input stream

		for pe := tr.groups.Head; pe != nil; pe = pe.Next {
			group := pe.Value
			for pf := group.outrec.Head; pf != nil; pf = pf.Next {
				if values, ok := group.values[pf.Key]; ok {
					pf.Value = mlrval.FromString(strings.Join(values, tr.nestedFS))
				}
			}
			*outputRecordsAndContexts = append(
				*outputRecordsAndContexts,
				types.NewRecordAndContext(group.outrec, &inrecAndContext.Context),
			)
		}

		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
	}
	return nil
}

type tNestGroup struct {
	outrec *mlrval.Mlrmap
	values map[string][]string
	seen   map[[2]string]bool // field name and value, for --uniq
}

type tNestBucket struct {
	representative *mlrval.Mlrmap
	pairs          []*mlrval.Mlrmap
}

func newNestBucket(representative *mlrval.Mlrmap) *tNestBucket {
	return &tNestBucket{
		representative: representative,
		pairs:          []*mlrval.Mlrmap{},
	}
}
