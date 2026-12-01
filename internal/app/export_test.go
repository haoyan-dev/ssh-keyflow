package app

import (
	"testing"
	"time"

	"ssh-keyflow/internal/state"
)

// SetFetchTimeout shortens fleet sync's per-file time limit for one test.
func SetFetchTimeout(t *testing.T, timeout time.Duration) {
	previous := fetchTimeout
	fetchTimeout = timeout
	t.Cleanup(func() { fetchTimeout = previous })
}

// SetRename replaces the rename `fleet leave` moves root key files with, for
// one test.
func SetRename(t *testing.T, replacement func(from, to string) error) {
	previous := rename
	rename = replacement
	t.Cleanup(func() { rename = previous })
}

// FailLeaveSave makes `fleet leave` fail to save the state with err, for one
// test.
func FailLeaveSave(t *testing.T, err error) {
	previous := saveLeave
	saveLeave = func(*state.LockedStore, state.State) error { return err }
	t.Cleanup(func() { saveLeave = previous })
}
