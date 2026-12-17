package input

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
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
