//go:build !windows

package state

import "os"

// replaceFile renames from onto to; elsewhere than Windows an open reader
// never blocks the rename.
func replaceFile(from, to string) error {
	return os.Rename(from, to)
}
