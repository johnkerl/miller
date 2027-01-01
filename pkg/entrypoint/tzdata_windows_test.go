package entrypoint

import (
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestTimezoneNamesWithoutGo checks that timezone names work on a machine
// which doesn't have Go installed. The test runs itself again with GOROOT
// pointing at an empty directory, since otherwise the database of the Go
// installation which runs the test would be found.
func TestTimezoneNamesWithoutGo(t *testing.T) {
	if os.Getenv("MLR_TEST_TIMEZONE_CHILD") != "" {
		_, err := time.LoadLocation("America/Sao_Paulo")
		assert.NoError(t, err)
		return
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestTimezoneNamesWithoutGo$")
	cmd.Env = append(os.Environ(), "MLR_TEST_TIMEZONE_CHILD=true", "GOROOT="+t.TempDir(), "ZONEINFO=")
	output, err := cmd.CombinedOutput()
	assert.NoError(t, err, string(output))
}
