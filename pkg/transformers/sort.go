// OVERVIEW
//
// * Suppose we are sorting records lexically ascending on field "a" and then
//   numerically descending on field "x".
//
// * CLI syntax is "mlr sort -f a -nr x".
//
// * We consume all input records and for each extract the string values of
//   fields a and x. For each uniq combination of a-value (e.g. "red", "green",
//   "blue") and x-value (e.g. "1", "1.0", "2.4") -- e.g. pairs ["red","1"],
//   and so on -- we make a *bucket* or a *group*. E.g. the records
//     {"a":"red","b":"circle","x":"1.0","y":"3.9"}
//     {"a":"red","b":"square","x":"1.0","z":"5.7", "q":"even"}
//   would both land in the ["red","1.0"] group.
//
// * A group does not hold its records. It holds the array of Mlrvals for its
//   sort-key values (e.g. ["red", 1.0]) and a count of its records. All records
//   having sort keys are kept in a single slice, in the order encountered, each
//   one paired with a pointer to its group.
//
// * Groups are retained in a slice, in order of first appearance. A hash map
//   keyed by the joined string values finds the group for each new record. Two
//   values with the same spelling can sort differently, such as the JSON number
//   1 and the JSON string "1" in a numeric sort. Then they get separate groups,
//   and the hash map holds whichever of them was made most recently. So there
//   can be more than one group for the same string key.
//
// * At end of stream we sort the slice of groups. The comparator walks through
//   the Mlrval arrays one slot at a time, looking at the first difference, e.g.
//   if one has "a"="red" and the other has "a"="blue". If the first field
//   matches then the comparison moves to the second field, and so on.
//
// * Note in particular that string keys ["a":"red","x":"1"] and
//   ["a":"red","x":"1.0"] map to different groups, but will sort equally. The
//   sort is stable, so records from those two groups must come out interleaved
//   just as they came in, not one whole group after the other. To do this, each
//   run of equal groups reserves one contiguous range of the output, sized by
//   the sum of their counts, and the groups in the run share a cursor pointing
//   to the next free slot in that range. Then we make one pass over the
//   records, in input order, placing each at its group's cursor.
//
// * The exception is numeric ties which are only approximate (see
//   approximateSortTie): those groups don't share a range, so input order is
//   not guaranteed between them.
//
// * Records lacking any of the sort fields are output last, in the order
//   encountered.

package transformers

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/mlrval"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameSort = "sort"

var sortOptions = []OptionSpec{
	{Flag: "-f", Arg: "{a,b,c}", Type: "csv-list", Desc: "Lexical ascending sort on the specified field names.", Repeatable: true},
	{Flag: "-r", Arg: "{a,b,c}", Type: "csv-list", Desc: "Lexical descending sort on the specified field names.", Repeatable: true},
	{Flag: "-c", Arg: "{a,b,c}", Type: "csv-list", Desc: "Case-folded lexical ascending sort on the specified field names.", Repeatable: true},
	{Flag: "-cr", Arg: "{a,b,c}", Type: "csv-list", Desc: "Case-folded lexical descending sort on the specified field names.", Repeatable: true},
	{Flag: "-n", Arg: "{a,b,c}", Type: "csv-list", Desc: "Numerical ascending sort on the specified field names; nulls sort last.", Repeatable: true},
	{Flag: "-nf", Arg: "{a,b,c}", Type: "csv-list", Desc: "Same as -n.", Repeatable: true},
	{Flag: "-nr", Arg: "{a,b,c}", Type: "csv-list", Desc: "Numerical descending sort on the specified field names; nulls sort first.", Repeatable: true},
	{Flag: "-t", Arg: "{a,b,c}", Type: "csv-list", Desc: "Natural ascending sort on the specified field names.", Repeatable: true},
	{Flag: "-b", Type: "bool", Desc: "Move sort fields to start of record, as in reorder -b."},
	{Flag: "-tr", Aliases: []string{"-rt"}, Arg: "{a,b,c}", Type: "csv-list", Desc: "Natural descending sort on the specified field names.", Repeatable: true},
}

var SortSetup = TransformerSetup{
	Verb:         verbNameSort,
	UsageFunc:    transformerSortUsage,
	ParseCLIFunc: transformerSortParseCLI,
	IgnoresInput: false,
	Options:      sortOptions,
}

func transformerSortUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s {flags}\n", "mlr", verbNameSort)
	fmt.Fprintf(o, "Sorts records primarily by the first specified field, secondarily by the second\n")
	fmt.Fprintf(o, "field, and so on.  (Any records not having all specified sort keys will appear\n")
	fmt.Fprintf(o, "at the end of the output, in the order they were encountered, regardless of the\n")
	fmt.Fprintf(o, "specified sort order.) The sort is stable: records that compare equal will sort\n")
	fmt.Fprintf(o, "in the order they were encountered in the input record stream.\n")
	fmt.Fprintf(o, "\n")
	WriteVerbOptions(o, sortOptions)
	fmt.Fprintf(o, "\n")
	fmt.Fprintf(o, "Example:\n")
	fmt.Fprintf(o, "  %s %s -f a,b -nr x,y,z\n", "mlr", verbNameSort)
	fmt.Fprintf(o, "which is the same as:\n")
	fmt.Fprintf(o, "  %s %s -f a -f b -nr x -nr y -nr z\n", "mlr", verbNameSort)
}

func transformerSortParseCLI(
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

	groupByFieldNames := []string{}
	comparatorFuncs := []mlrval.CmpFuncInt{}
	doMoveToHead := false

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
			transformerSortUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-f":
			subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			for _, item := range subList {
				groupByFieldNames = append(groupByFieldNames, item)
				comparatorFuncs = append(comparatorFuncs, mlrval.LexicalAscendingComparator)
			}

		case "-c":
			// See comments over "-n" -- similar hack.
			if err := cli.VerbCheckArgCount(verb, opt, args, argi, argc, 1); err != nil {
				return nil, err
			}
			if args[argi] == "-r" {
				// Treat like "-cr"
				if err := cli.VerbCheckArgCount(verb, args[argi], args, argi, argc, 1); err != nil {
					return nil, err
				}
				argi++
				subList, err := cli.VerbGetStringArrayArg(verb, "-cr", args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.CaseFoldDescendingComparator)
				}
			} else {

				subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.CaseFoldAscendingComparator)
				}
			}

		case "-t":
			// See comments over "-n" -- similar hack.
			if err := cli.VerbCheckArgCount(verb, opt, args, argi, argc, 1); err != nil {
				return nil, err
			}
			if args[argi] == "-r" {
				// Treat like "-tr"
				if err := cli.VerbCheckArgCount(verb, args[argi], args, argi, argc, 1); err != nil {
					return nil, err
				}
				argi++
				subList, err := cli.VerbGetStringArrayArg(verb, "-tr", args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.NaturalAscendingComparator)
				}
			} else {
				subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.NaturalDescendingComparator)
				}
			}

		case "-r":
			// See comments over "-n" -- similar hack.
			if err := cli.VerbCheckArgCount(verb, opt, args, argi, argc, 1); err != nil {
				return nil, err
			}
			if args[argi] == "-t" {
				// Treat like "-rt" which is same as "-tr"
				if err := cli.VerbCheckArgCount(verb, args[argi], args, argi, argc, 1); err != nil {
					return nil, err
				}
				argi++
				subList, err := cli.VerbGetStringArrayArg(verb, "-tr", args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.NaturalAscendingComparator)
				}
			} else {
				subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.LexicalDescendingComparator)
				}
			}

		case "-n":
			// This is a bit of a hack.
			//
			// As of Miller 6 we have a getoptish feature wherein "-xyz" is
			// expanded to "-x -y -z" while "--xyz" is left intact. This is OK
			// to do globally (before any verb such as this one sees the
			// command line) since Miller is quite consistent (in main, verbs,
			// auxents, and terminals) that multi-character options start with
			// two dashes, e.g.  "--csv" ...
			//
			// ... with the sole exception being -nf/-nr, right here. This goes
			// back to the very start of Miller, and we don't want to break the
			// command-line interface to sort.
			//
			// Before Miller 6, opt and next arg would have been "-nf x,y,z" or
			// "-nr x,y,z".  Now they're split into "-n -f x,y,z" or "-n -r
			// x,y,z", respectively. Note that "-n x,y,z" and "-f x,y,z" and
			// "-r x,y,z" are also valid. This means -n needs a field-name list
			// after it unless it's followed immediately by -r or -f.
			//
			// So here we special-case this: if "-n" is followed immediately by
			// "-f", we treat it the same as "-nf". Likewise, "-n" followed by
			// "-r" is treated like "-nr".
			if err := cli.VerbCheckArgCount(verb, opt, args, argi, argc, 1); err != nil {
				return nil, err
			}

			switch args[argi] {
			case "-f":
				// Treat like "-nf"
				argi++
				subList, err := cli.VerbGetStringArrayArg(verb, "-nf", args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.NumericAscendingComparator)
				}

			case "-r":
				// Treat like "-nr"
				argi++
				subList, err := cli.VerbGetStringArrayArg(verb, "-nr", args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.NumericDescendingComparator)
				}

			default:
				// Treat like "-n"
				subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
				if err != nil {
					return nil, err
				}
				for _, item := range subList {
					groupByFieldNames = append(groupByFieldNames, item)
					comparatorFuncs = append(comparatorFuncs, mlrval.NumericAscendingComparator)
				}
			}

		case "-nf":
			subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			for _, item := range subList {
				groupByFieldNames = append(groupByFieldNames, item)
				comparatorFuncs = append(comparatorFuncs, mlrval.NumericAscendingComparator)
			}

		case "-nr":
			subList, err := cli.VerbGetStringArrayArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			for _, item := range subList {
				groupByFieldNames = append(groupByFieldNames, item)
				comparatorFuncs = append(comparatorFuncs, mlrval.NumericDescendingComparator)
			}

		case "-b":
			doMoveToHead = true

		default:
			return nil, cli.VerbErrorf(verb, "option \"%s\" not recognized", opt)
		}
	}

	if len(groupByFieldNames) == 0 {
		return nil, cli.VerbErrorf(verb, "-f sort fields required")
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerSort(
		groupByFieldNames,
		comparatorFuncs,
		doMoveToHead,
	)
	if err != nil {
		return nil, err
	}

	return transformer, nil
}

// Example:
// * mlr sort -f a -nf i
// * group-by field-name list is "a,i"
// * input record 'a=pan,b=pan,i=1,x=0.3467,y=0.7268'
//   o values at a,i are "pan",1
//   o grouping key for the map from string to group is the string "pan,1"
//   o the group holds the array of Mlrvals ["pan", 1] and a count of 1
// * next input record 'a=eks,b=pan,i=2,x=0.7586,y=0.5221'
//   o values at a,i are "eks",2
//   o grouping key for the map from string to group is the string "eks,2"
//   o the group holds the array of Mlrvals ["eks", 2] and a count of 1
// * what gets sorted are the groups:
//   o the slice is [ ["pan", 1], ["eks", 2] ]
//   o sorting it gives [ ["eks", 2], ["pan", 1] ]
// * the sorted groups reserve output slots: slot 0 for "eks,2" and slot 1 for
//   "pan,1"
// * output is made by placing each record, in input order, into the next slot
//   for its group

type TransformerSort struct {
	// -- Input
	groupByFieldNames []string
	comparatorFuncs   []mlrval.CmpFuncInt
	doMoveToHead      bool

	// -- State
	// Map from grouping-key string to the latest group made for that string:
	byKey map[string]*GroupingKeysAndMlrvals
	// All groups, in order of first appearance until sorted:
	groups []*GroupingKeysAndMlrvals
	// All records having the sort keys, in input order:
	store      *types.RecordStore
	records    []sortRecord
	spillGroup []types.RecordRef // e.g. sort by field "a" -- this is for records lacking a field named "a"
}

func NewTransformerSort(
	groupByFieldNames []string,
	comparatorFuncs []mlrval.CmpFuncInt,
	doMoveToHead bool,
) (*TransformerSort, error) {

	tr := &TransformerSort{
		groupByFieldNames: groupByFieldNames,
		comparatorFuncs:   comparatorFuncs,
		doMoveToHead:      doMoveToHead,

		byKey: make(map[string]*GroupingKeysAndMlrvals),
		store: types.NewRecordStore(),
	}

	return tr, nil
}

type GroupingKeysAndMlrvals struct {
	mlrvals []*mlrval.Mlrval // sort-key values
	count   int              // number of records in this group
	next    *int             // next output slot, shared by a run of equal groups
}

type sortRecord struct {
	record types.RecordRef
	group  *GroupingKeysAndMlrvals
}

func (tr *TransformerSort) compare(a, b *GroupingKeysAndMlrvals) int {
	for k, comparator := range tr.comparatorFuncs {
		if result := comparator(a.mlrvals[k], b.mlrvals[k]); result != 0 {
			return result
		}
	}
	return 0
}

// Numeric comparison can report a tie without establishing an equivalence
// relation. NaN ties with any number, and distinct large integers can round
// to the same float. Don't let either bridge otherwise unequal groups.
func approximateSortTie(a, b *mlrval.Mlrval) bool {
	f, ok := a.GetFloatValue()
	if !ok || !b.IsNumeric() {
		return false
	}
	if math.IsNaN(f) {
		return true
	}
	i, ok := b.GetIntValue()
	return ok && f == float64(i) && (f >= 1<<63 || int64(f) != i)
}

func (tr *TransformerSort) canSharePosition(a, b *GroupingKeysAndMlrvals) bool {
	if tr.compare(a, b) != 0 {
		return false
	}
	for k, x := range a.mlrvals {
		y := b.mlrvals[k]
		if approximateSortTie(x, y) || approximateSortTie(y, x) {
			return false
		}
	}
	return true
}

func (tr *TransformerSort) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)
	inrec := inrecAndContext.Record

	if tr.doMoveToHead {
		n := len(tr.groupByFieldNames)
		for i := n - 1; i >= 0; i-- {
			inrec.MoveToHead(tr.groupByFieldNames[i])
		}
	}

	groupingKey, selectedValues, ok := inrec.GetSelectedValuesAndJoined(tr.groupByFieldNames)
	if !ok {
		tr.spillGroup = append(tr.spillGroup, tr.store.Add(inrecAndContext))
		return nil
	}

	group := tr.byKey[groupingKey]
	// JSON strings and numbers can have the same spelling but sort differently.
	if group == nil || tr.compare(group, &GroupingKeysAndMlrvals{mlrvals: selectedValues}) != 0 {
		for i, value := range selectedValues {
			selectedValues[i] = value.CopyDetached()
		}
		group = &GroupingKeysAndMlrvals{mlrvals: selectedValues}
		tr.byKey[groupingKey] = group
		tr.groups = append(tr.groups, group)
	}
	group.count++
	tr.records = append(tr.records, sortRecord{tr.store.Add(inrecAndContext), group})
	return nil
}

// EmitHeldRecords implements RecordHolder.
func (tr *TransformerSort) EmitHeldRecords(emit func(*types.RecordAndContext)) {
	defer tr.store.Clear()

	// End of record stream.
	//
	// In the above example, the groups slice is now
	//
	// [
	//   ["pan", 1],
	//   ["eks", 2]
	// ]
	//
	// and we sort it. The comparator returns negative, zero, or positive when
	// the first group sorts before, with, or after the second.
	slices.SortFunc(tr.groups, tr.compare)

	// Reserve a range for each run of equal groups.
	offset := 0
	for i, group := range tr.groups {
		if i > 0 && tr.canSharePosition(tr.groups[i-1], group) {
			group.next = tr.groups[i-1].next
		} else {
			group.next = new(offset)
		}
		offset += group.count
	}
	sorted := make([]types.RecordRef, len(tr.records))
	for _, entry := range tr.records {
		sorted[*entry.group.next] = entry.record
		(*entry.group.next)++
	}
	for _, ref := range sorted {
		emit(tr.store.Get(ref))
	}
	for _, ref := range tr.spillGroup {
		emit(tr.store.Get(ref))
	}
}
