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
