// This file contains the interface for file-format-specific record-readers, as
// well as a collection of utility functions.

package input

import (
	"regexp"
	"strings"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/lib"
)

// IPairSplitter splits a string into left and right, e.g. for IPS.
// This helps us reuse code for splitting by IPS string, or IPS regex.
type iPairSplitter interface {
	Split(input string) []string
}

func newPairSplitter(options *cli.TReaderOptions) iPairSplitter {
	if options.IPSRegex == nil {
		return &tIPSSplitter{ips: options.IPS}
	}
	return &tIPSRegexSplitter{ipsRegex: options.IPSRegex}
}

type tIPSSplitter struct {
	ips string
}

func (s *tIPSSplitter) Split(input string) []string {
	return strings.SplitN(input, s.ips, 2)
}

type tIPSRegexSplitter struct {
	ipsRegex *regexp.Regexp
}

func (s *tIPSRegexSplitter) Split(input string) []string {
	return lib.RegexCompiledSplitString(s.ipsRegex, input, 2)
}

// IFieldSplitter splits a string into pieces, e.g. for IFS.
// This helps us reuse code for splitting by IFS string, or IFS regex.
type iFieldSplitter interface {
	Split(input string) []string
}

func newFieldSplitter(options *cli.TReaderOptions) iFieldSplitter {
	if options.IFSRegex == nil {
		return &tIFSSplitter{ifs: options.IFS, allowRepeatIFS: options.AllowRepeatIFS}
	}
	return &tIFSRegexSplitter{ifsRegex: options.IFSRegex}
}

type tIFSSplitter struct {
	ifs            string
	allowRepeatIFS bool
}

func (s *tIFSSplitter) Split(input string) []string {
	fields := lib.SplitString(input, s.ifs)
	if s.allowRepeatIFS {
		fields = lib.StripEmpties(fields) // left/right trim
	}
	return fields
}

// newBackslashEscapedFieldSplitter is for formats whose writers escape a literal
// IFS in a value as backslash-then-IFS (Markdown and box), so that it isn't
// mistaken for a column boundary. The splitter undoes this: a backslash-IFS
// sequence is kept in its field as a literal IFS (without the backslash), and
// is not a split point. Other backslashes are left as they are.
func newBackslashEscapedFieldSplitter(options *cli.TReaderOptions) iFieldSplitter {
	if options.IFSRegex != nil {
		return newFieldSplitter(options)
	}
	return &tBackslashEscapedIFSSplitter{ifs: options.IFS}
}

type tBackslashEscapedIFSSplitter struct {
	ifs string
}

func (s *tBackslashEscapedIFSSplitter) Split(input string) []string {
	escaped := "\\" + s.ifs
	if !strings.Contains(input, escaped) {
		return lib.SplitString(input, s.ifs)
	}

	fields := make([]string, 0, 8)
	var field strings.Builder
	for i := 0; i < len(input); {
		rest := input[i:]
		if strings.HasPrefix(rest, escaped) {
			field.WriteString(s.ifs)
			i += len(escaped)
		} else if strings.HasPrefix(rest, s.ifs) {
			fields = append(fields, field.String())
			field.Reset()
			i += len(s.ifs)
		} else {
			field.WriteByte(input[i])
			i++
		}
	}
	return append(fields, field.String())
}

type tIFSRegexSplitter struct {
	ifsRegex *regexp.Regexp
}

func (s *tIFSRegexSplitter) Split(input string) []string {
	return lib.RegexCompiledSplitString(s.ifsRegex, input, -1)
}
