package app

import (
	"testing"
	"time"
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
