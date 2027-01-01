package transformers

import (
	"fmt"
	"math"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/bifs"
	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/transformers/utils"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameJoinAsof = "join-asof"

const (
	asofDirectionBackward = "backward"
	asofDirectionForward  = "forward"
	asofDirectionNearest  = "nearest"
)

var joinAsofOptions = []OptionSpec{
	{Flag: "-f", Arg: "{left file name}", Type: "filename", Desc: "Left file name for the join. Required."},
	{Flag: "-j", Arg: "{name}", Type: "string", Desc: "As-of field name for output. Required. This is a single field name: please use -g for fields which must match exactly."},
	{Flag: "-l", Arg: "{name}", Type: "string", Desc: "As-of field name in the left file; defaults to the -j value if omitted."},
	{Flag: "-r", Arg: "{name}", Type: "string", Desc: "As-of field name in the right file(s); defaults to the -j value if omitted."},
	{Flag: "-g", Arg: "{a,b,c}", Type: "csv-list", Desc: "Comma-separated names, for output, of fields which must match exactly. The nearest left record is then found among those having the same values for these fields."},
	{Flag: "--lg", Arg: "{a,b,c}", Type: "csv-list", Desc: "Comma-separated exact-match field names in the left file; defaults to -g values if omitted."},
	{Flag: "--rg", Arg: "{a,b,c}", Type: "csv-list", Desc: "Comma-separated exact-match field names in the right file(s); defaults to -g values if omitted."},
	{Flag: "--dir", Arg: "{direction}", Type: "string", Desc: "One of backward, forward, or nearest. Default backward."},
	{Flag: "--strict", Type: "bool", Desc: "Do not pair records whose as-of values are equal."},
	{Flag: "--tolerance", Arg: "{number}", Type: "string", Desc: "Do not pair records whose as-of values differ by more than this."},
	{Flag: "--asof-key-field", Arg: "{name}", Type: "string", Desc: "If supplied, paired output records also have the left record's as-of value, in a field with this name."},
	{Flag: "--lk", Aliases: []string{"--left-keep-field-names"}, Arg: "{a,b,c}", Type: "csv-list", Desc: "If supplied, this means keep only the specified field names from the left file. Automatically includes the as-of field name and the exact-match field names."},
	{Flag: "--lp", Arg: "{text}", Type: "string", Desc: "Additional prefix for non-join output field names from the left file. Applies to paired and unpaired output records."},
	{Flag: "--rp", Arg: "{text}", Type: "string", Desc: "Additional prefix for non-join output field names from the right file(s). Applies to paired and unpaired output records."},
	{Flag: "--np", Type: "bool", Desc: "Do not emit paired records."},
	{Flag: "--ul", Type: "bool", Desc: "Emit unpaired records from the left file, at end of stream."},
	{Flag: "--ur", Type: "bool", Desc: "Emit unpaired records from the right file(s)."},
	{Flag: "--prepipe", Arg: "{command}", Type: "string", Desc: "Shell command to prepipe the left-file input through. As in main input options; see mlr --help for details. Defaults to the main prepipe command, if any."},
	{Flag: "--prepipex", Arg: "{command}", Type: "string", Desc: "Shell command to prepipe the left-file input through (no shell quoting). As in main input options; see mlr --help for details."},
}

var JoinAsofSetup = TransformerSetup{
	Verb:         verbNameJoinAsof,
	UsageFunc:    transformerJoinAsofUsage,
	ParseCLIFunc: transformerJoinAsofParseCLI,
	IgnoresInput: false,
	Options:      joinAsofOptions,
}

type tJoinAsofOptions struct {
	leftFileName string

	// The as-of field name is first, then the exact-match field names. These
	// three are the same length.
	outputJoinFieldNames []string
	leftJoinFieldNames   []string
	rightJoinFieldNames  []string

	direction        string
	strict           bool
	tolerance        *mlrval.Mlrval // nil if there is none
	asofKeyFieldName string

	leftKeepFieldNames []string
	leftPrefix         string
	rightPrefix        string

	emitPairables        bool
	emitLeftUnpairables  bool
	emitRightUnpairables bool

	// These allow the joiner to have its own different format/delimiter for the left-file:
	joinFlagOptions cli.TOptions
}

func transformerJoinAsofUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options]\n", "mlr", verbNameJoinAsof)
	fmt.Fprintf(o, "Joins each record from all file names at the end of the Miller argument list with\n")
	fmt.Fprintf(o, "at most one record from the specified left file name: the one whose as-of field,\n")
	fmt.Fprintf(o, "such as a timestamp, is nearest. By direction, that is:\n")
	fmt.Fprintf(o, "  backward: the last one at or before the right record's value. This is the default.\n")
	fmt.Fprintf(o, "  forward:  the first one at or after the right record's value.\n")
	fmt.Fprintf(o, "  nearest:  the closest one in either direction; backward if there is a tie.\n")
	fmt.Fprintf(o, "This is like merge_asof in pandas, join_asof in Polars, ASOF JOIN in DuckDB and\n")
	fmt.Fprintf(o, "ClickHouse, and rolling joins in R's data.table.\n")
	WriteVerbOptions(o, joinAsofOptions)
	fmt.Fprintf(o, "The left file is loaded into memory; the right file(s) are streamed. Neither needs\n")
	fmt.Fprintf(o, "to be sorted. If several left records have the same as-of value, the last is used.\n")
	fmt.Fprintf(o, "As-of values can be numbers, or strings which sort in time order such as\n")
	fmt.Fprintf(o, "2023-01-01T00:00:00Z. Numbers are not paired with strings, and empty values are not\n")
	fmt.Fprintf(o, "paired. Only numbers are paired when using --dir nearest or --tolerance.\n")
	fmt.Fprintf(o, "File-format options default to those for the right file names on the Miller\n")
	fmt.Fprintf(o, "argument list, but may be overridden for the left file, as with the join verb: for\n")
	fmt.Fprintf(o, "example, 'mlr --csv ... %s --ijson -f ...'. Please see '%s join --help'.\n", verbNameJoinAsof, "mlr")
	fmt.Fprintf(o, "Examples:\n")
	fmt.Fprintf(o, "  %s %s -f rates.csv -j time trades.csv\n", "mlr --csv", verbNameJoinAsof)
	fmt.Fprintf(o, "  %s %s -f rates.csv -j time -g currency --tolerance 60 --ur trades.csv\n", "mlr --csv", verbNameJoinAsof)
	fmt.Fprintf(o, "  %s %s -f rates.csv -j time -l quote_time -r trade_time --lk rate trades.csv\n", "mlr --csv", verbNameJoinAsof)
}

func transformerJoinAsofParseCLI(
	pargi *int,
	argc int,
	args []string,
	mainOptions *cli.TOptions, // Options for the right-files
	doConstruct bool, // false for first pass of CLI-parse, true for second pass
) (RecordTransformer, error) {

	// Skip the verb name from the current spot in the mlr command line
	argi := *pargi
	verb := args[argi]
	argi++

	// Parse local flags
	opts := &tJoinAsofOptions{
		direction:     asofDirectionBackward,
		emitPairables: true,
	}
	if mainOptions != nil { // for 'mlr --usage-all-verbs', it's nil
		opts.joinFlagOptions = *mainOptions // struct copy
	}

	var outputAsofFieldName, leftAsofFieldName, rightAsofFieldName string
	var outputGroupFieldNames, leftGroupFieldNames, rightGroupFieldNames []string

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
			transformerJoinAsofUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-f":
			opts.leftFileName, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)

		case "-j":
			outputAsofFieldName, err = getAsofFieldNameArg(verb, opt, args, &argi, argc)

		case "-l":
			leftAsofFieldName, err = getAsofFieldNameArg(verb, opt, args, &argi, argc)

		case "-r":
			rightAsofFieldName, err = getAsofFieldNameArg(verb, opt, args, &argi, argc)

		case "-g":
			outputGroupFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)

		case "--lg":
			leftGroupFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)

		case "--rg":
			rightGroupFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)

		case "--dir":
			opts.direction, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err == nil && opts.direction != asofDirectionBackward &&
				opts.direction != asofDirectionForward && opts.direction != asofDirectionNearest {
				err = cli.VerbErrorf(verb, "--dir must be one of %s, %s, or %s; got \"%s\"",
					asofDirectionBackward, asofDirectionForward, asofDirectionNearest, opts.direction)
			}

		case "--strict":
			opts.strict = true

		case "--tolerance":
			var text string
			text, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)
			if err == nil {
				opts.tolerance = mlrval.FromInferredType(text)
				if !isNonNaNNumber(opts.tolerance) || mlrval.LessThan(opts.tolerance, mlrval.FromInt(0)) {
					err = cli.VerbErrorf(verb, "--tolerance must be a non-negative number; got \"%s\"", text)
				}
			}

		case "--asof-key-field":
			opts.asofKeyFieldName, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)

		case "--lk", "--left-keep-field-names":
			opts.leftKeepFieldNames, err = cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)

		case "--lp":
			opts.leftPrefix, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)

		case "--rp":
			opts.rightPrefix, err = cli.VerbGetStringArg(verb, opt, args, &argi, argc)

		case "--np":
			opts.emitPairables = false

		case "--ul":
			opts.emitLeftUnpairables = true

		case "--ur":
			opts.emitRightUnpairables = true

		default:
			// Input options for the left file, including --prepipe and --prepipex.
			// The flag-table parser needs argi not yet advanced past the flag.
			largi := argi - 1
			var handled bool
			handled, err = cli.FLAG_TABLE.Parse(args, argc, &largi, &opts.joinFlagOptions)
			if err == nil && !handled {
				err = cli.VerbErrorf(verb, "option \"%s\" not recognized", opt)
			}
			argi = largi
		}

		if err != nil {
			return nil, err
		}
	}

	if err := cli.FinalizeReaderOptions(&opts.joinFlagOptions.ReaderOptions); err != nil {
		return nil, cli.VerbErrorf(verb, "%v", err)
	}

	if opts.leftFileName == "" {
		return nil, cli.VerbErrorf(verb, "need left file name")
	}
	if outputAsofFieldName == "" {
		return nil, cli.VerbErrorf(verb, "need output field name")
	}
	if !opts.emitPairables && !opts.emitLeftUnpairables && !opts.emitRightUnpairables {
		return nil, cli.VerbErrorf(verb, "all emit flags are unset; no output is possible")
	}

	if leftAsofFieldName == "" {
		leftAsofFieldName = outputAsofFieldName
	}
	if rightAsofFieldName == "" {
		rightAsofFieldName = outputAsofFieldName
	}
	if leftGroupFieldNames == nil {
		leftGroupFieldNames = outputGroupFieldNames
	}
	if rightGroupFieldNames == nil {
		rightGroupFieldNames = outputGroupFieldNames
	}
	if len(leftGroupFieldNames) != len(outputGroupFieldNames) ||
		len(rightGroupFieldNames) != len(outputGroupFieldNames) {
		return nil, cli.VerbErrorf(verb, "-g, --lg, and --rg field lists must have same length")
	}

	opts.outputJoinFieldNames = append([]string{outputAsofFieldName}, outputGroupFieldNames...)
	opts.leftJoinFieldNames = append([]string{leftAsofFieldName}, leftGroupFieldNames...)
	opts.rightJoinFieldNames = append([]string{rightAsofFieldName}, rightGroupFieldNames...)

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	return NewTransformerJoinAsof(opts), nil
}

// getAsofFieldNameArg is for the as-of field name, which is a single name where
// the join verb takes a list.
func getAsofFieldNameArg(verb string, opt string, args []string, pargi *int, argc int) (string, error) {
	name, err := cli.VerbGetStringArg(verb, opt, args, pargi, argc)
	if err != nil {
		return "", err
	}
	if strings.Contains(name, ",") {
		return "", cli.VerbErrorf(verb,
			"%s takes a single field name; got \"%s\". Please use -g for fields which must match exactly", opt, name)
	}
	return name, nil
}

// asofLeftRecord is a record from the left file, along with whether any right
// record has been paired with it.
type asofLeftRecord struct {
	recordAndContext *types.RecordAndContext
	key              *mlrval.Mlrval
	wasPaired        bool
}

type TransformerJoinAsof struct {
	opts *tJoinAsofOptions

	leftFieldNameSet     map[string]bool
	rightFieldNameSet    map[string]bool
	leftKeepFieldNameSet map[string]bool

	ingested bool
	// All left records, in file order. This is for emitting the unpaired ones.
	leftRecords []*asofLeftRecord
	// Left records which can be paired, by exact-match field values. Each bucket is sorted by key.
	leftBuckets map[string][]*asofLeftRecord
}

func NewTransformerJoinAsof(
	opts *tJoinAsofOptions,
) *TransformerJoinAsof {
	tr := &TransformerJoinAsof{
		opts:                 opts,
		leftFieldNameSet:     lib.StringListToSet(opts.leftJoinFieldNames),
		rightFieldNameSet:    lib.StringListToSet(opts.rightJoinFieldNames),
		leftKeepFieldNameSet: lib.StringListToSet(opts.leftKeepFieldNames),
		leftBuckets:          make(map[string][]*asofLeftRecord),
	}
	if tr.leftKeepFieldNameSet != nil {
		for _, name := range opts.leftJoinFieldNames {
			tr.leftKeepFieldNameSet[name] = true
		}
	}
	return tr
}

func (tr *TransformerJoinAsof) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)

	if !tr.ingested { // First call
		if err := tr.ingestLeftFile(); err != nil {
			return err
		}
		tr.ingested = true
	}

	if inrecAndContext.EndOfStream {
		if tr.opts.emitLeftUnpairables {
			for _, left := range tr.leftRecords {
				if !left.wasPaired {
					*outputRecordsAndContexts = append(*outputRecordsAndContexts, transformUnpairedRecord(
						left.recordAndContext, tr.opts.leftJoinFieldNames, tr.opts.outputJoinFieldNames, tr.opts.leftPrefix,
					))
				}
			}
		}
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext) // emit end-of-stream marker
		return nil
	}

	left := tr.findLeftRecord(inrecAndContext.Record)
	if left != nil {
		left.wasPaired = true
		if tr.opts.emitPairables {
			*outputRecordsAndContexts = append(*outputRecordsAndContexts, tr.formPair(left, inrecAndContext))
		}
	} else if tr.opts.emitRightUnpairables {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, transformUnpairedRecord(
			inrecAndContext, tr.opts.rightJoinFieldNames, tr.opts.outputJoinFieldNames, tr.opts.rightPrefix,
		))
	}
	return nil
}

func (tr *TransformerJoinAsof) ingestLeftFile() error {
	recordsAndContexts, err := utils.IngestFileToSlice(
		tr.opts.leftFileName, &tr.opts.joinFlagOptions.ReaderOptions,
	)
	if err != nil {
		return err
	}

	tr.leftRecords = make([]*asofLeftRecord, len(recordsAndContexts))
	for i, recordAndContext := range recordsAndContexts {
		record := utils.KeepLeftFieldNames(recordAndContext.Record, tr.leftKeepFieldNameSet)
		recordAndContext.Record = record

		left := &asofLeftRecord{recordAndContext: recordAndContext}
		tr.leftRecords[i] = left

		key, groupingKey, ok := getAsofKeys(record, tr.opts.leftJoinFieldNames)
		if ok {
			left.key = key
			tr.leftBuckets[groupingKey] = append(tr.leftBuckets[groupingKey], left)
		}
	}

	for _, bucket := range tr.leftBuckets {
		slices.SortStableFunc(bucket, func(a, b *asofLeftRecord) int {
			return mlrval.Cmp(a.key, b.key)
		})
	}
	return nil
}

// getAsofKeys returns the as-of value and the grouping key for the exact-match
// fields. The last return value is false if the record can't be paired.
func getAsofKeys(record *mlrval.Mlrmap, joinFieldNames []string) (*mlrval.Mlrval, string, bool) {
	key := record.Get(joinFieldNames[0])
	if key == nil || key.IsVoid() || (key.IsNumeric() && !isNonNaNNumber(key)) {
		return nil, "", false
	}
	groupingKey, ok := record.GetSelectedValuesJoined(joinFieldNames[1:])
	return key, groupingKey, ok
}

func isNonNaNNumber(value *mlrval.Mlrval) bool {
	number, ok := value.GetNumericToFloatValue()
	return ok && !math.IsNaN(number)
}

func (tr *TransformerJoinAsof) findLeftRecord(rightRecord *mlrval.Mlrmap) *asofLeftRecord {
	key, groupingKey, ok := getAsofKeys(rightRecord, tr.opts.rightJoinFieldNames)
	if !ok {
		return nil
	}
	return findAsofMatch(tr.leftBuckets[groupingKey], key, tr.opts.direction, tr.opts.strict, tr.opts.tolerance)
}

// findAsofMatch returns the left record to be paired with the given right key,
// or nil if there is none. The left records must be sorted ascending by key.
func findAsofMatch(
	lefts []*asofLeftRecord,
	rightKey *mlrval.Mlrval,
	direction string,
	strict bool,
	tolerance *mlrval.Mlrval,
) *asofLeftRecord {
	if (direction == asofDirectionNearest || tolerance != nil) && !rightKey.IsNumeric() {
		return nil // There's no distance between strings
	}

	// The left records with keys equal to the right key are those from
	// equalStart up to but not including equalEnd.
	equalStart := sort.Search(len(lefts), func(i int) bool { return mlrval.Cmp(lefts[i].key, rightKey) >= 0 })
	equalEnd := upperBound(lefts, rightKey)

	backwardEnd, forwardStart := equalEnd, equalStart
	if strict {
		backwardEnd, forwardStart = equalStart, equalEnd
	}

	var match *asofLeftRecord
	if direction != asofDirectionForward && backwardEnd > 0 {
		match = onlyIfSameKind(lefts[backwardEnd-1], rightKey)
	}
	if direction != asofDirectionBackward && forwardStart < len(lefts) {
		// Use the last of the left records having the same key
		forwardEnd := upperBound(lefts, lefts[forwardStart].key)
		forward := onlyIfSameKind(lefts[forwardEnd-1], rightKey)
		if match == nil || (forward != nil &&
			mlrval.LessThan(asofDistance(forward.key, rightKey), asofDistance(match.key, rightKey))) {
			match = forward
		}
	}

	if match != nil && tolerance != nil && mlrval.GreaterThan(asofDistance(match.key, rightKey), tolerance) {
		return nil
	}
	return match
}

// upperBound returns the index of the first left record with key greater than
// the given one.
func upperBound(lefts []*asofLeftRecord, key *mlrval.Mlrval) int {
	return sort.Search(len(lefts), func(i int) bool { return mlrval.Cmp(lefts[i].key, key) > 0 })
}

// onlyIfSameKind is since numbers sort before strings: without this, a right
// key of "N/A" would be paired with the largest number in the left file.
func onlyIfSameKind(left *asofLeftRecord, rightKey *mlrval.Mlrval) *asofLeftRecord {
	if left.key.IsNumeric() != rightKey.IsNumeric() {
		return nil
	}
	return left
}

func asofDistance(a, b *mlrval.Mlrval) *mlrval.Mlrval {
	return bifs.BIF_abs(bifs.BIF_minus_binary(a, b))
}

func (tr *TransformerJoinAsof) formPair(
	left *asofLeftRecord,
	rightRecordAndContext *types.RecordAndContext,
) *types.RecordAndContext {
	rightrec := rightRecordAndContext.Record
	outrec := mlrval.NewMlrmapAsRecord()

	// The as-of value is the right record's. The exact-match values are the same on both sides.
	for i, name := range tr.opts.rightJoinFieldNames {
		outrec.PutCopy(tr.opts.outputJoinFieldNames[i], rightrec.Get(name))
	}
	if tr.opts.asofKeyFieldName != "" {
		outrec.PutCopy(tr.opts.asofKeyFieldName, left.key)
	}

	for pl := left.recordAndContext.Record.Head; pl != nil; pl = pl.Next {
		if !tr.leftFieldNameSet[pl.Key] {
			outrec.PutCopy(tr.opts.leftPrefix+pl.Key, pl.Value)
		}
	}
	for pr := rightrec.Head; pr != nil; pr = pr.Next {
		if !tr.rightFieldNameSet[pr.Key] {
			outrec.PutCopy(tr.opts.rightPrefix+pr.Key, pr.Value)
		}
	}

	context := rightRecordAndContext.Context // struct copy
	return types.NewRecordAndContext(outrec, &context)
}
