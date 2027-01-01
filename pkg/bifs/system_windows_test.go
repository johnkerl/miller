package bifs

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/johnkerl/miller/v6/pkg/mlrval"
)

// Double quotes in a command must reach cmd.exe as they are.
func TestBIF_systemQuotes(t *testing.T) {
	t.Setenv("MSYSTEM", "")
	output := BIF_system(mlrval.FromString(`echo "a b"`))
	assert.Equal(t, `"a b"`, strings.TrimSpace(output.String()))
}
