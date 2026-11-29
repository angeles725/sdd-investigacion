//go:build unix

package srcregistry

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/angeles725/sdd-investigacion/research-sdd/rsdd/internal/core/kitmaint"
)

// hold takes the registry lock the way a concurrent writer does and returns what releases it.
func hold(t *testing.T, sdir string) (release func()) {
	t.Helper()
	d, err := os.Open(sdir)
	if err != nil {
		t.Fatal(err)
	}
	if err := kitmaint.FlockWait(d, 0, nil); err != nil {
		t.Fatalf("the test could not take the lock: %v", err)
	}
	return func() { _ = d.Close() }
}

func rowFor(i int) string { return fmt.Sprintf("| d/f%03d.pdf | k | o | d | s%03d | |", i, i) }

func rowFiles(t *testing.T, sdir string) map[string]int {
	t.Helper()
	md, err := os.ReadFile(sdir + "/" + SourcesFile)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, r := range ParseRows(md) {
		got[r.File]++
	}
	return got
}

// Two writers that read the same document and both write it back lose one row; with the lock none is lost.
func TestConcurrentAppendsLoseNoRow(t *testing.T) {
	sdir := t.TempDir()
	const writers, each = 16, 8
	var wg sync.WaitGroup
	errs := make(chan error, writers*each)
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < each; j++ {
				if err := Append(sdir, rowFor(w*each+j)); err != nil {
					errs <- err
				}
			}
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("append: %v", err)
	}
	got := rowFiles(t, sdir)
	for i := 0; i < writers*each; i++ {
		if got[fmt.Sprintf("d/f%03d.pdf", i)] != 1 {
			t.Errorf("row %d: found %d times, want once (%d distinct files of %d)", i, got[fmt.Sprintf("d/f%03d.pdf", i)], len(got)-2, writers*each)
			break
		}
	}
	if ents, _ := os.ReadDir(sdir); len(ents) != 1 {
		t.Errorf("only SOURCES.md may be left in the directory (no temp, no lock file): %v", ents)
	}
}

// A writer that cannot take the lock in time fails with the typed busy state and changes nothing; once the holder
// is gone the same call succeeds.
func TestAppendAndRetargetReportBusyAndChangeNothing(t *testing.T) {
	sdir := t.TempDir()
	if err := Append(sdir, "| d/a.pdf | k | o | d | s | |"); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(sdir + "/" + SourcesFile)
	release := hold(t, sdir)
	err := AppendWait(sdir, rowFor(1), 0)
	if !errors.Is(err, ErrBusy) {
		t.Errorf("append under a held lock: %v, want ErrBusy", err)
	}
	if _, err := RetargetWait(sdir, "d/a.pdf", "d/b.pdf", "s", 0); !errors.Is(err, ErrBusy) {
		t.Errorf("retarget under a held lock: %v, want ErrBusy", err)
	}
	if after, _ := os.ReadFile(sdir + "/" + SourcesFile); string(after) != string(before) {
		t.Errorf("a busy writer changed the document:\n%s", after)
	}
	release()
	if err := AppendWait(sdir, rowFor(1), 0); err != nil {
		t.Errorf("after the release: %v", err)
	}
}

// The wait is real: a lock released while the writer waits is taken and the row is written.
func TestAppendWaitsForTheLockWithinItsBound(t *testing.T) {
	sdir := t.TempDir()
	release := hold(t, sdir)
	go func() { time.Sleep(200 * time.Millisecond); release() }()
	start := time.Now()
	if err := AppendWait(sdir, rowFor(7), 10); err != nil {
		t.Fatalf("append: %v", err)
	}
	if time.Since(start) < 150*time.Millisecond || rowFiles(t, sdir)["d/f007.pdf"] != 1 {
		t.Errorf("the writer must have waited for the holder (%v) and written its row once", time.Since(start))
	}
}

// A directory that cannot be locked is an error, not a silent unlocked write.
func TestAppendOnAMissingDirectoryFails(t *testing.T) {
	if err := AppendWait(t.TempDir()+"/missing", rowFor(1), 0); err == nil || errors.Is(err, ErrBusy) {
		t.Errorf("a missing sources directory is an error that is not the busy state: %v", err)
	}
}
