package state

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A reader holding state.json open (fleet serve on each request) must not
// make a save fail: the rename is retried until the reader closes it.
func TestSaveWhileStateIsOpenForReading(t *testing.T) {
	home := t.TempDir()
	if err := CheckWritable(home); err != nil {
		t.Fatal(err)
	}
	save := func() error {
		return WithLock(home, func(store *LockedStore) error { return store.Save(empty()) })
	}
	if err := save(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(Directory(home), "state.json")
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	// Without the retry the rename fails while the reader is open.
	other := filepath.Join(Directory(home), "other")
	if err := os.WriteFile(other, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(other, path); err == nil {
		// os.Open no longer omits FILE_SHARE_DELETE, so readers cannot block
		// a save and the retry has nothing to cover here.
		t.Skip("a plain rename onto an open state.json succeeded; os.Open now allows it")
	}

	closed := make(chan struct{})
	go func() {
		time.Sleep(100 * time.Millisecond)
		reader.Close()
		close(closed)
	}()
	if err := save(); err != nil {
		t.Fatal("save while state.json was open for reading:", err)
	}
	<-closed
	if _, err := Load(home); err != nil {
		t.Fatal(err)
	}
}

// When the reader keeps state.json open past every retry, the save fails
// with the access-denied error, leaves no temporary file and keeps
// state.json as it was.
func TestSaveGivesUpWhileStateStaysOpen(t *testing.T) {
	previousAttempts, previousDelay := renameAttempts, renameFirstDelay
	renameAttempts, renameFirstDelay = 3, time.Millisecond
	t.Cleanup(func() { renameAttempts, renameFirstDelay = previousAttempts, previousDelay })
	home := t.TempDir()
	if err := CheckWritable(home); err != nil {
		t.Fatal(err)
	}
	save := func() error {
		return WithLock(home, func(store *LockedStore) error { return store.Save(empty()) })
	}
	if err := save(); err != nil {
		t.Fatal(err)
	}
	// Extra trailing whitespace: still valid, but not what Save writes, so an
	// unchanged file shows the save did not replace it.
	path := filepath.Join(Directory(home), "state.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	before := append(data, '\n')
	if err := os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(home); err != nil {
		t.Fatal(err)
	}
	reader, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()

	if err := save(); !errors.Is(err, errorAccessDenied) {
		t.Fatal("expected access denied while state.json stays open, got", err)
	}
	reader.Close()
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(after, before) {
		t.Fatal("a failed save changed state.json", err)
	}
	if leftovers, err := filepath.Glob(filepath.Join(Directory(home), ".state-*")); err != nil || len(leftovers) != 0 {
		t.Fatal("temporary files left behind:", leftovers, err)
	}
}
