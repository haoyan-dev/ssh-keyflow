package state

import (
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
		t.Fatal("expected a plain rename onto an open state.json to fail on Windows")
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
