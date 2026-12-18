package input

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/cli"
)

func TestEscapedSeparatorSplitterMarkdown(t *testing.T) {
	splitter := &tEscapedSeparatorSplitter{separator: "|"}

	assert.Equal(t, []string{}, splitter.Split(""))
	assert.Equal(t, []string{"", " a ", " b ", ""}, splitter.Split("| a | b |"))
	assert.Equal(t, []string{"", " x|y ", " q ", ""}, splitter.Split(`| x\|y | q |`))
	assert.Equal(t, []string{"", " a|b|c ", ""}, splitter.Split(`| a\|b\|c |`))
	// Only an escaped separator is unescaped; other backslashes are kept.
	assert.Equal(t, []string{"", ` \n `, ` \|x `, ""}, splitter.Split(`| \n | \\|x |`))
	assert.Equal(t, []string{"", ` a\ `, ""}, splitter.Split(`| a\ |`))
}

func TestEscapedSeparatorSplitterBox(t *testing.T) {
	splitter := &tEscapedSeparatorSplitter{separator: "│"}

	assert.Equal(t, []string{"", " a ", " b ", ""}, splitter.Split("│ a │ b │"))
	assert.Equal(t, []string{"", " x│y ", " q|r ", ""}, splitter.Split(`│ x\│y │ q|r │`))
	assert.Equal(t, []string{"", " é\\ ", " ü ", ""}, splitter.Split("│ é\\ │ ü │"))
}

func TestIFSRegexSplitterRepeatIFS(t *testing.T) {
	regex := regexp.MustCompile("([ \t])+")

	splitter := &tIFSRegexSplitter{ifsRegex: regex, allowRepeatIFS: true}
	assert.Equal(t, []string{"10", "foo"}, splitter.Split("   10 foo"))
	assert.Equal(t, []string{"a", "b"}, splitter.Split(" \ta \t b\t "))

	splitter = &tIFSRegexSplitter{ifsRegex: regex, allowRepeatIFS: false}
	assert.Equal(t, []string{"", "10", "foo"}, splitter.Split("   10 foo"))
}

func TestWhitespaceSplitterMatchesRegexSplitter(t *testing.T) {
	regexSplitter := &tIFSRegexSplitter{ifsRegex: regexp.MustCompile(cli.WHITESPACE_REGEX), allowRepeatIFS: true}
	inputs := []string{
		"", " ", "\t", " \t ", "a", "a b", "a\tb", "  10 foo", "a \t b\t ",
		"\tx  y\t\tz", "é ü\tß", "a\u00a0b c", "a\nb c", "\xff \xfe",
	}
	for _, input := range inputs {
		expected := regexSplitter.Split(input)
		actual := tWhitespaceSplitter{}.Split(input)
		assert.Equal(t, len(expected), len(actual), "%q", input)
		for i := range expected {
			assert.Equal(t, expected[i], actual[i], "%q", input)
		}
	}

	options := &cli.TReaderOptions{InputFileFormat: "nidx", IRS: "\n"}
	assert.Nil(t, cli.FinalizeReaderOptions(options))
	assert.IsType(t, tWhitespaceSplitter{}, newFieldSplitter(options))
}
