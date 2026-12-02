package state

import (
	"errors"
	"os"
	"syscall"
	"time"
)

// Windows errors from MoveFileEx when another process (such as fleet serve
// reading state.json) holds the target open without FILE_SHARE_DELETE.
const (
	errorAccessDenied     syscall.Errno = 5
	errorSharingViolation syscall.Errno = 32
)

// renameAttempts and renameFirstDelay bound the retries of replaceFile: nine
// waits of 5, 10, 20, 40, 80, 160, 250, 250 and 250 ms, about 1.07 seconds
// in total, far longer than one read of state.json.
var (
	renameAttempts   = 10
	renameFirstDelay = 5 * time.Millisecond
)

// replaceFile renames from onto to, retrying with a growing delay while a
// reader holds to open.
func replaceFile(from, to string) error {
	delay := renameFirstDelay
	for attempt := 1; ; attempt++ {
		err := os.Rename(from, to)
		if err == nil || attempt == renameAttempts || !(errors.Is(err, errorAccessDenied) || errors.Is(err, errorSharingViolation)) {
			return err
		}
		time.Sleep(delay)
		delay = min(2*delay, 250*time.Millisecond)
	}
}
