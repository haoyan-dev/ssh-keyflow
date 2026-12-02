package app

import (
	"strings"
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

// SetBeforeServe runs hook at the start of each fleet serve request, for one
// test.
func SetBeforeServe(t *testing.T, hook func()) {
	previous := beforeServe
	beforeServe = hook
	t.Cleanup(func() { beforeServe = previous })
}

// SetServeCheckInterval shortens how often fleet serve checks for a roster
// without a request, for one test.
func SetServeCheckInterval(t *testing.T, interval time.Duration) {
	previous := serveCheckInterval
	serveCheckInterval = interval
	t.Cleanup(func() { serveCheckInterval = previous })
}

// LogServeMessage passes message to fleet serve's request log as net/http
// would, and returns what was written.
func LogServeMessage(message string) string {
	var out strings.Builder
	_, _ = (&serveLog{writer: &out}).Write([]byte(message))
	return out.String()
}

// FailLeaveSave makes `fleet leave` fail to save the state with err, for one
// test.
func FailLeaveSave(t *testing.T, err error) {
	previous := saveLeave
	saveLeave = func(*state.LockedStore, state.State) error { return err }
	t.Cleanup(func() { saveLeave = previous })
}
