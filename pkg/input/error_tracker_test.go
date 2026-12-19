package input

import (
	"bytes"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/johnkerl/miller/v6/pkg/cli"
	"github.com/johnkerl/miller/v6/pkg/types"
)

func TestInputErrorTrackerModes(t *testing.T) {
	t.Run("default single error mode", func(t *testing.T) {
		var buf bytes.Buffer
		tracker := &inputErrorTracker{maxErrors: 0, out: &buf}
		if tracker.multiErrorMode() {
			t.Fatal("expected multiErrorMode() to be false")
		}

		errCh := make(chan error, 2)
		wantErr := errors.New("boom")
		if !tracker.report(wantErr, errCh) {
			t.Fatal("expected report() to request stop in single-error mode")
		}
		if !tracker.shouldStop() {
			t.Fatal("expected shouldStop() to be true")
		}
		if buf.Len() != 0 {
			t.Fatalf("expected no stderr output in single-error mode, got %q", buf.String())
		}
		got := <-errCh
		if !errors.Is(got, wantErr) {
			t.Fatalf("got %v, want %v", got, wantErr)
		}
		tracker.finish(errCh)
		select {
		case extra := <-errCh:
			t.Fatalf("unexpected extra error from finish(): %v", extra)
		default:
		}
	})

	t.Run("bounded multi-error mode", func(t *testing.T) {
		var buf bytes.Buffer
		tracker := &inputErrorTracker{maxErrors: 2, out: &buf}
		if !tracker.multiErrorMode() {
			t.Fatal("expected multiErrorMode() to be true")
		}

		errCh := make(chan error, 2)
		if tracker.report(errors.New("first error"), errCh) {
			t.Fatal("should not stop after 1st error when maxErrors=2")
		}
		if tracker.shouldStop() {
			t.Fatal("shouldStop() should be false after 1st error")
		}
		if !tracker.report(errors.New("mlr: already prefixed"), errCh) {
			t.Fatal("expected stop after 2nd error when maxErrors=2")
		}
		if !tracker.shouldStop() {
			t.Fatal("expected shouldStop() to be true")
		}

		gotOut := buf.String()
		wantOut := "mlr: first error\nmlr: already prefixed\n"
		if gotOut != wantOut {
			t.Fatalf("got output %q, want %q", gotOut, wantOut)
		}

		gotErr := <-errCh
		if !errors.Is(gotErr, cli.ErrErrorsPrinted) {
			t.Fatalf("got %v, want cli.ErrErrorsPrinted", gotErr)
		}

		// finish() must not send a duplicate summary error.
		tracker.finish(errCh)
		select {
		case extra := <-errCh:
			t.Fatalf("unexpected duplicate summary error: %v", extra)
		default:
		}
	})

	t.Run("unlimited multi-error mode", func(t *testing.T) {
		var buf bytes.Buffer
		tracker := &inputErrorTracker{maxErrors: -1, out: &buf}
		errCh := make(chan error, 2)

		for i := 0; i < 5; i++ {
			if tracker.report(errors.New("bad row"), errCh) {
				t.Fatal("unlimited mode should never request stop")
			}
		}
		if tracker.shouldStop() {
			t.Fatal("shouldStop() should stay false in unlimited mode")
		}
		select {
		case unexpected := <-errCh:
			t.Fatalf("unexpected early error before finish(): %v", unexpected)
		default:
		}

		tracker.finish(errCh)
		gotErr := <-errCh
		if !errors.Is(gotErr, cli.ErrErrorsPrinted) {
			t.Fatalf("got %v, want cli.ErrErrorsPrinted", gotErr)
		}
	})
}

func runReaderWithCapturedStderr(
	t *testing.T,
	format string,
	maxErrors int64,
	filenames []string,
) (recordCount int, stderr string, errs []error) {
	t.Helper()

	options := cli.DefaultReaderOptions()
	options.InputFileFormat = format
	if err := cli.FinalizeReaderOptions(&options); err != nil {
		t.Fatal(err)
	}
	options.MaxInputErrors = maxErrors

	reader, err := Create(&options, 8)
	if err != nil {
		t.Fatal(err)
	}

	origStderr := os.Stderr
	rPipe, wPipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = wPipe
	defer func() {
		os.Stderr = origStderr
	}()

	var stderrBuf bytes.Buffer
	stderrDone := make(chan struct{})
	go func() {
		_, _ = io.Copy(&stderrBuf, rPipe)
		close(stderrDone)
	}()

	records := make(chan []*types.RecordAndContext, 8)
	errorChannel := make(chan error, 16)
	done := make(chan bool, 1)
	context := types.NewContext()

	go reader.Read(filenames, *context, records, errorChannel, done)

	timer := time.NewTimer(5 * time.Second)
	defer timer.Stop()

	sawEOS := false
	for !sawEOS {
		select {
		case batch := <-records:
			for _, rac := range batch {
				if rac.EndOfStream {
					sawEOS = true
					break
				}
				if rac.Record != nil {
					recordCount++
				}
			}
		case <-timer.C:
			_ = wPipe.Close()
			<-stderrDone
			t.Fatal("timed out waiting for reader end-of-stream marker")
		}
	}

	_ = wPipe.Close()
	<-stderrDone
	_ = rPipe.Close()

	for {
		select {
		case e := <-errorChannel:
			errs = append(errs, e)
		default:
			return recordCount, stderrBuf.String(), errs
		}
	}
}

func TestCSVMultiErrorOrderingAndEarlyStop(t *testing.T) {
	t.Run("mixed mismatch and bare-quote preserve line order", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "mixed.csv")
		data := "a,b,c\n1,2\n3\"4,5,6\n7,8\n9,10,11\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}

		records, stderr, errs := runReaderWithCapturedStderr(t, "csv", -1, []string{path})
		if records != 1 {
			t.Fatalf("got %d valid records, want 1", records)
		}
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		if len(lines) != 3 {
			t.Fatalf("got %d error lines (%q), want 3", len(lines), stderr)
		}
		if !strings.Contains(lines[0], "row 2") {
			t.Fatalf("expected 1st error on row 2, got %q", lines[0])
		}
		if !strings.Contains(lines[1], "line 3") || !strings.Contains(lines[1], "bare \"") {
			t.Fatalf("expected 2nd error to be bare quote on line 3, got %q", lines[1])
		}
		if !strings.Contains(lines[2], "row 4") {
			t.Fatalf("expected 3rd error on row 4, got %q", lines[2])
		}
	})

	t.Run("early stop on large bad CSV without deadlock", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "huge_bad.csv")
		data := "a,b,c\n" + strings.Repeat("1,2\n", 5000)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}

		_, stderr, errs := runReaderWithCapturedStderr(t, "csv", 2, []string{path})
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		if len(lines) != 2 {
			t.Fatalf("got %d error lines, want 2: %q", len(lines), stderr)
		}
	})

	t.Run("multi-file error limit", func(t *testing.T) {
		dir := t.TempDir()
		f1 := filepath.Join(dir, "one.csv")
		f2 := filepath.Join(dir, "two.csv")
		if err := os.WriteFile(f1, []byte("a,b\n1\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f2, []byte("a,b\n2\n3\n"), 0600); err != nil {
			t.Fatal(err)
		}

		_, stderr, errs := runReaderWithCapturedStderr(t, "csv", 2, []string{f1, f2})
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		if len(lines) != 2 {
			t.Fatalf("got %d lines, want 2: %q", len(lines), stderr)
		}
		if !strings.Contains(lines[0], "one.csv") || !strings.Contains(lines[1], "two.csv") {
			t.Fatalf("expected errors from one.csv and two.csv, got %q", stderr)
		}
	})

	t.Run("default mode reports earlier mismatch before later bare-quote", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "order_default.csv")
		data := "a,b,c\n1,2\n" + strings.Repeat("1,2,3\n", 22) + "3\"4,5,6\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}

		_, stderr, errs := runReaderWithCapturedStderr(t, "csv", 0, []string{path})
		if stderr != "" {
			t.Fatalf("expected empty stderr in default mode, got %q", stderr)
		}
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), "row 2") {
			t.Fatalf("got errs=%v, want single error at row 2", errs)
		}
	})

	t.Run("default mode multi-file bare-quote stops before second file", func(t *testing.T) {
		dir := t.TempDir()
		bad := filepath.Join(dir, "badq1.csv")
		good := filepath.Join(dir, "good.csv")
		if err := os.WriteFile(bad, []byte("a,b,c\n1\"2,3,4\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(good, []byte("a,b,c\n5,6,7\n"), 0600); err != nil {
			t.Fatal(err)
		}

		records, stderr, errs := runReaderWithCapturedStderr(t, "csv", 0, []string{bad, good})
		if records != 0 {
			t.Fatalf("expected 0 records from second file after bare-quote error, got %d", records)
		}
		if stderr != "" {
			t.Fatalf("expected empty stderr in default mode, got %q", stderr)
		}
		if len(errs) != 1 || !strings.Contains(errs[0].Error(), "bare \"") {
			t.Fatalf("got errs=%v, want single bare-quote error", errs)
		}
	})

	t.Run("multi-file missing file and bad csv under limit", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "missing.csv")
		bad := filepath.Join(dir, "bad.csv")
		if err := os.WriteFile(bad, []byte("a,b\n1\n2\n"), 0600); err != nil {
			t.Fatal(err)
		}

		_, stderr, errs := runReaderWithCapturedStderr(t, "csv", 2, []string{missing, bad})
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		lines := strings.Split(strings.TrimSpace(stderr), "\n")
		if len(lines) != 2 {
			t.Fatalf("got %d lines, want 2: %q", len(lines), stderr)
		}
		if !strings.Contains(lines[0], "missing.csv") || !strings.Contains(lines[1], "bad.csv") {
			t.Fatalf("expected missing.csv then bad.csv in stderr, got %q", stderr)
		}
	})
}

func TestOtherReadersMultiErrorMode(t *testing.T) {
	t.Run("csvlite unlimited", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "bad.csv")
		if err := os.WriteFile(path, []byte("a,b\n1\n2\n3\n"), 0600); err != nil {
			t.Fatal(err)
		}
		_, stderr, errs := runReaderWithCapturedStderr(t, "csvlite", -1, []string{path})
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		if got := len(strings.Split(strings.TrimSpace(stderr), "\n")); got != 3 {
			t.Fatalf("got %d errors, want 3: %q", got, stderr)
		}
	})

	t.Run("tsv limited", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "bad.tsv")
		if err := os.WriteFile(path, []byte("a\tb\n1\n2\n3\n"), 0600); err != nil {
			t.Fatal(err)
		}
		_, stderr, errs := runReaderWithCapturedStderr(t, "tsv", 2, []string{path})
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		if got := len(strings.Split(strings.TrimSpace(stderr), "\n")); got != 2 {
			t.Fatalf("got %d errors, want 2: %q", got, stderr)
		}
	})

	t.Run("markdown unlimited", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "bad.md")
		data := "| a | b |\n|---|---|\n| 1 |\n| 2 |\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		_, stderr, errs := runReaderWithCapturedStderr(t, "markdown", -1, []string{path})
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		if got := len(strings.Split(strings.TrimSpace(stderr), "\n")); got != 2 {
			t.Fatalf("got %d errors, want 2: %q", got, stderr)
		}
	})

	t.Run("recutils unlimited", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "bad.rec")
		data := "badline1\n\na: 1\n\nbadline2\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		records, stderr, errs := runReaderWithCapturedStderr(t, "recutils", -1, []string{path})
		if records != 1 {
			t.Fatalf("got %d valid records, want 1", records)
		}
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		if got := len(strings.Split(strings.TrimSpace(stderr), "\n")); got != 2 {
			t.Fatalf("got %d errors, want 2: %q", got, stderr)
		}
	})

	t.Run("json unmillerable and multi-file syntax errors", func(t *testing.T) {
		dir := t.TempDir()
		f1 := filepath.Join(dir, "one.json")
		f2 := filepath.Join(dir, "two.json")
		if err := os.WriteFile(f1, []byte("[1, {\"a\": 1}, \"bad\"]\n{bad"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f2, []byte("{also_bad"), 0600); err != nil {
			t.Fatal(err)
		}
		records, stderr, errs := runReaderWithCapturedStderr(t, "json", -1, []string{f1, f2})
		if records != 1 {
			t.Fatalf("got %d valid records, want 1", records)
		}
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		if got := len(strings.Split(strings.TrimSpace(stderr), "\n")); got != 4 {
			t.Fatalf("got %d errors, want 4: %q", got, stderr)
		}
	})

	t.Run("yaml unmillerable scalars", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "bad.yaml")
		data := "- 1\n- a: 1\n- \"bad\"\n"
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		records, stderr, errs := runReaderWithCapturedStderr(t, "yaml", -1, []string{path})
		if records != 1 {
			t.Fatalf("got %d valid records, want 1", records)
		}
		if len(errs) != 1 || !errors.Is(errs[0], cli.ErrErrorsPrinted) {
			t.Fatalf("got errs=%v, want [ErrErrorsPrinted]", errs)
		}
		if got := len(strings.Split(strings.TrimSpace(stderr), "\n")); got != 2 {
			t.Fatalf("got %d errors, want 2: %q", got, stderr)
		}
	})
}

func TestTSVReportsTruncatedGzip(t *testing.T) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := io.WriteString(w, "a\n1\n2\n"); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	// Leave complete lines in the last batch, but truncate the gzip trailer.
	buf.Truncate(buf.Len() - 1)
	r, err := gzip.NewReader(&buf)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()

	options := cli.DefaultReaderOptions()
	options.InputFileFormat = "tsv"
	if err := cli.FinalizeReaderOptions(&options); err != nil {
		t.Fatal(err)
	}
	reader, err := NewRecordReaderTSV(&options, 8)
	if err != nil {
		t.Fatal(err)
	}
	records := make(chan []*types.RecordAndContext, 2)
	errs := make(chan error, 2)
	reader.processHandle(r, "short.gz", types.NewContext(), records, errs, nil)
	close(records)
	count := 0
	for batch := range records {
		count += len(batch)
	}
	if count != 2 || len(errs) != 1 {
		t.Fatalf("got %d records and %d errors, want 2 records and 1 error", count, len(errs))
	}
	if err := <-errs; !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("got %v, want unexpected EOF", err)
	}
}
