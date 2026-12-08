package transformers

import (
	"fmt"
	"os"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

const verbNameCheck = "check"

var checkOptions = []OptionSpec{
	{
		Flag: "-n",
		Arg:  "{n}",
		Type: "int",
		Desc: "Maximum number of input parse errors to report before stopping. " +
			"Default 1 (stop on first error). Use 0 to report all errors.",
	},
}

var CheckSetup = TransformerSetup{
	Verb:         verbNameCheck,
	UsageFunc:    transformerCheckUsage,
	ParseCLIFunc: transformerCheckParseCLI,
	IgnoresInput: false,
	Options:      checkOptions,
}

func transformerCheckUsage(
	o *os.File,
) {
	fmt.Fprintf(o, "Usage: %s %s [options]\n", "mlr", verbNameCheck)
	fmt.Fprintf(o, "Consumes records without printing any output,\n")
	fmt.Fprintf(o, "with the exception that warnings are printed to stderr.\n")
	fmt.Fprintf(o, "Useful for doing a well-formatted check on input data.\n")
	fmt.Fprintf(o, "Current checks are:\n")
	fmt.Fprintf(o, "* Data are parseable\n")
	fmt.Fprintf(o, "* If any key is the empty string\n")
	WriteVerbOptions(o, checkOptions)
}

func transformerCheckParseCLI(
	pargi *int,
	argc int,
	args []string,
	options *cli.TOptions,
	doConstruct bool, // false for first pass of CLI-parse, true for second pass
) (RecordTransformer, error) {

	// Skip the verb name from the current spot in the mlr command line
	argi := *pargi
	verb := args[argi]
	argi++

	maxErrors := int64(1)
	haveMaxErrors := false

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
			transformerCheckUsage(os.Stdout)
			return nil, cli.ErrHelpRequested

		case "-n":
			if err := cli.VerbCheckArgCount(verb, opt, args, argi, argc, 1); err != nil {
				return nil, err
			}
			n, err := cli.VerbGetIntArg(verb, opt, args, &argi, argc)
			if err != nil {
				return nil, err
			}
			if n < 0 {
				return nil, cli.VerbErrorf(verbNameCheck, "-n argument must be non-negative; got %d", n)
			}
			maxErrors = n
			haveMaxErrors = true

		default:
			return nil, cli.VerbErrorf(verbNameCheck, "option \"%s\" not recognized", opt)
		}
	}

	if haveMaxErrors && options != nil {
		if maxErrors == 0 {
			options.ReaderOptions.MaxInputErrors = -1
		} else if maxErrors == 1 {
			options.ReaderOptions.MaxInputErrors = 0
		} else {
			options.ReaderOptions.MaxInputErrors = maxErrors
		}
	}

	*pargi = argi
	if !doConstruct { // All transformers must do this for main command-line parsing
		return nil, nil
	}

	transformer, err := NewTransformerCheck()
	if err != nil {
		return nil, err
	}

	return transformer, nil
}

type TransformerCheck struct {
	// stateless
	messagedReEmptyKey map[string]bool
}

func NewTransformerCheck() (*TransformerCheck, error) {
	return &TransformerCheck{
		messagedReEmptyKey: make(map[string]bool),
	}, nil
}

func (tr *TransformerCheck) Transform(
	inrecAndContext *types.RecordAndContext,
	outputRecordsAndContexts *[]*types.RecordAndContext, // list of *types.RecordAndContext
	inputDownstreamDoneChannel <-chan bool,
	outputDownstreamDoneChannel chan<- bool,
) error {
	HandleDefaultDownstreamDone(inputDownstreamDoneChannel, outputDownstreamDoneChannel)
	if !inrecAndContext.EndOfStream {
		inrec := inrecAndContext.Record
		for pe := inrec.Head; pe != nil; pe = pe.Next {
			if pe.Key == "" {
				context := inrecAndContext.Context

				// Most Miller users are CSV users. And for CSV this will be an error on
				// *every* record, or none -- so let's not print this multiple times.
				if tr.messagedReEmptyKey[context.FILENAME] {
					continue
				}

				message := fmt.Sprintf(
					"mlr: warning: empty-string key at filename %s record number %d",
					context.FILENAME, context.NR,
				)
				fmt.Fprintln(os.Stderr, message)
				tr.messagedReEmptyKey[context.FILENAME] = true
			}
		}
	} else {
		*outputRecordsAndContexts = append(*outputRecordsAndContexts, inrecAndContext)
	}
	return nil
}
