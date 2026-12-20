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
	if options.AllowRepeatIFS && options.IFSRegex.String() == cli.WHITESPACE_REGEX {
		return tWhitespaceSplitter{}
	}
	return &tIFSRegexSplitter{ifsRegex: options.IFSRegex, allowRepeatIFS: options.AllowRepeatIFS}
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

// tEscapedSeparatorSplitter splits a Markdown or box table row on the column
// separator, except where the separator is escaped with a backslash, which is
// how the Markdown and box writers emit a literal separator inside a cell
// value. Escaped separators are unescaped in the returned fields; other
// backslashes are left as they are.
type tEscapedSeparatorSplitter struct {
	separator string
}

func (s *tEscapedSeparatorSplitter) Split(input string) []string {
	escaped := "\\" + s.separator
	if !strings.Contains(input, escaped) {
		return lib.SplitString(input, s.separator)
	}
	fields := make([]string, 0)
	var field strings.Builder
	for len(input) > 0 {
		if strings.HasPrefix(input, escaped) {
			field.WriteString(s.separator)
			input = input[len(escaped):]
		} else if strings.HasPrefix(input, s.separator) {
			fields = append(fields, field.String())
			field.Reset()
			input = input[len(s.separator):]
		} else {
			field.WriteByte(input[0])
			input = input[1:]
		}
	}
	fields = append(fields, field.String())
	return fields
}

// tWhitespaceSplitter splits on runs of spaces and tabs and drops the empty
// fields at either end. That is what tIFSRegexSplitter returns for
// cli.WHITESPACE_REGEX with allowRepeatIFS, the NIDX default, without running
// the regex on every line.
type tWhitespaceSplitter struct{}

func (s tWhitespaceSplitter) Split(input string) []string {
	return strings.FieldsFunc(input, func(r rune) bool { return r == ' ' || r == '\t' })
}

type tIFSRegexSplitter struct {
	ifsRegex       *regexp.Regexp
	allowRepeatIFS bool
}

func (s *tIFSRegexSplitter) Split(input string) []string {
	fields := lib.RegexCompiledSplitString(s.ifsRegex, input, -1)
	if s.allowRepeatIFS {
		fields = lib.StripEmpties(fields) // left/right trim
	}
	return fields
}
