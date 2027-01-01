package lib

import (
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestOpenFileForReadPrepipexCmd checks that --prepipex works with cmd.exe,
// where the filename is always wrapped in double quotes.
func TestOpenFileForReadPrepipexCmd(t *testing.T) {
	t.Setenv("MSYSTEM", "")
	dir := t.TempDir()
	for _, filename := range []string{"plain.csv", "with space.csv", "file (1).csv"} {
		path := filepath.Join(dir, filename)
		contents := "contents of " + filename + "\r\n"
		assert.NoError(t, os.WriteFile(path, []byte(contents), 0644), "filename %q", filename)

		for _, prepipe := range []string{"type", `findstr /r "."`} {
			handle, err := OpenFileForRead(path, prepipe, true, FileInputEncodingDefault)
			assert.NoError(t, err, "filename %q", filename)
			if err != nil {
				continue
			}
			output, err := io.ReadAll(handle)
			assert.NoError(t, err, "filename %q", filename)
			assert.Equal(t, contents, string(output), "filename %q prepipe %q", filename, prepipe)
			_ = handle.Close()
		}
	}
}

// TestOpenOutboundHalfPipeCmd checks that piped redirects can use double
// quotes with cmd.exe.
func TestOpenOutboundHalfPipeCmd(t *testing.T) {
	t.Setenv("MSYSTEM", "")
	path := filepath.Join(t.TempDir(), "with space.txt")

	handle, err := OpenOutboundHalfPipe(`findstr "hello" > "` + path + `"`)
	assert.NoError(t, err)
	if err != nil {
		return
	}
	_, err = handle.WriteString("hello\r\n")
	assert.NoError(t, err)
	assert.NoError(t, handle.Close())

	// The process is not waited for, so give it time to write the file.
	assert.Eventually(t, func() bool {
		output, err := os.ReadFile(path)
		return err == nil && string(output) == "hello\r\n"
	}, 10*time.Second, 50*time.Millisecond)
}
