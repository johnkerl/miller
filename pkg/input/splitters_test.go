package input

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBackslashEscapedIFSSplitter(t *testing.T) {
	bar := &tBackslashEscapedIFSSplitter{ifs: "|"}
	box := &tBackslashEscapedIFSSplitter{ifs: "│"}

	assert.Equal(t, []string{}, bar.Split(""))
	assert.Equal(t, []string{"", " a ", " b ", ""}, bar.Split("| a | b |"))
	assert.Equal(t, []string{"", " x|y ", " q ", ""}, bar.Split(`| x\|y | q |`))
	assert.Equal(t, []string{"", " p||r ", ""}, bar.Split(`| p\|\|r |`))

	// Other backslashes are left alone, including one before an escaped bar.
	assert.Equal(t, []string{"", " a\\b ", ""}, bar.Split(`| a\b |`))
	assert.Equal(t, []string{"", ` x\|y `, ""}, bar.Split(`| x\\|y |`))
	assert.Equal(t, []string{"", " q\\ ", " z ", ""}, bar.Split(`| q\ | z |`))

	assert.Equal(t, []string{"", " x│y ", " q ", ""}, box.Split("│ x\\│y │ q │"))
	assert.Equal(t, []string{"", " héllo ", ""}, box.Split("│ héllo │"))
}
