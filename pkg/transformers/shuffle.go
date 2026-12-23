package transformers

import (
	"fmt"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameShuffle = "shuffle"

var shuffleOptions = []OptionSpec{}

var ShuffleSetup = TransformerSetup{
	Verb:         verbNameShuffle,
	UsageFunc:    transformerShuffleUsage,
	ParseCLIFunc: transformerShuffleParseCLI,
	IgnoresInput: false,
	Options:      shuffleOptions,
}

func transformerShuffleUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options]\n", "mlr", verbNameShuffle)
	fmt.Fprintf(o, "Outputs records randomly permuted. No output records are produced until\n")
	fmt.Fprintf(o, "all input records are read. See also %s bootstrap and %s sample.\n",
		"mlr", "mlr",
	)
	WriteVerbOptions(o, shuffleOptions)
}

func transformerShuffleParseCLI(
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
			transformerShuffleUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		} else {
			return nil, cli.VerbErrorf(verbNameShuffle, "option \"%s\" not recognized", opt)
		}
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerShuffle()
	if err != nil {
		return nil, err
	}

	return transformer, nil
}

type TransformerShuffle struct {
	store *types.RecordStore
	refs  []types.RecordRef
}

func NewTransformerShuffle() (*TransformerShuffle, error) {

	tr := &TransformerShuffle{
		store: types.NewRecordStore(),
	}

	return tr, nil
}

func (tr *TransformerShuffle) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)
	tr.refs = append(tr.refs, tr.store.Add(inrecAndContext))
	return nil
}

// EmitHeldRecords implements RecordHolder.
func (tr *TransformerShuffle) EmitHeldRecords(emit func(*types.RecordAndContext)) {
	defer tr.store.Clear()

	// Knuth shuffle:
	// * Initial permutation is identity.
	// * Make a pseudorandom permutation using pseudorandom swaps in the image map.
	n := int64(len(tr.refs))
	images := make([]int64, n)
	for i := range n {
		images[i] = i
	}
	unusedStart := int64(0)
	numUnused := n
	for i := range n {
		// Select a pseudorandom element from the pool of unused images.
		u := lib.RandRange(unusedStart, unusedStart+numUnused)
		temp := images[u]
		images[u] = images[i]
		images[i] = temp
		// Decrease the size of the pool by 1.  (Yes, unusedStart and k always have the same value.
		// Using two variables wastes negligible memory and makes the code easier to understand.)
		unusedStart++
		numUnused--
	}

	// Because permutations are one-to-one maps, each record is emitted exactly once.
	for i := range n {
		emit(tr.store.Get(tr.refs[images[i]]))
	}
}
