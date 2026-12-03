package sshfiles

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"ssh-keyflow/internal/textout"
)

// BackupSuffix names the copy of a file's previous content beside it.
const BackupSuffix = ".ssh-keyflow.bak"

// maxBytes bounds every file fleet apply reads.
const maxBytes = 4 << 20

// Security is the ACL a written file gets on Windows; it is ignored elsewhere.
type Security int

const (
	// KeepSecurity copies the replaced file's DACL, or inherits for a new file.
	KeepSecurity Security = iota
	// AdminsOnly is owner Administrators and a protected DACL of Administrators
	// and SYSTEM, which OpenSSH requires of administrators_authorized_keys.
	AdminsOnly
)

// File is a file as read for planning.
type File struct {
	Path   string
	Exists bool
	Data   []byte
	Mode   os.FileMode
}

// Read reads path for planning. A missing file is not an error; a link, a
// directory or anything but a regular file is.
func Read(path string) (File, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return File{Path: path}, nil
	}
	if err != nil {
		return File{}, err
	}
	if !info.Mode().IsRegular() {
		return File{}, fmt.Errorf("requires review: %s is a link or not a regular file; fleet apply never follows or replaces it", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return File{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return File{}, err
	}
	if len(data) > maxBytes {
		return File{}, fmt.Errorf("requires review: %s is larger than %d bytes", path, maxBytes)
	}
	return File{Path: path, Exists: true, Data: data, Mode: info.Mode().Perm()}, nil
}

// Change replaces Before with After; a nil After deletes the file.
type Change struct {
	Before   File
	After    []byte
	Security Security
	// NewMode is the mode of a file that does not exist yet.
	NewMode os.FileMode
}

// Delete reports whether the change removes the file.
func (change Change) Delete() bool { return change.After == nil }

// Commit writes the change. It stops when the file no longer has the planned
// content, keeps the previous content in path + BackupSuffix, and replaces the
// file atomically through a temporary file in the same directory.
func Commit(change Change) error {
	path := change.Before.Path
	current, err := Read(path)
	if err != nil {
		return err
	}
	if current.Exists != change.Before.Exists || !bytes.Equal(current.Data, change.Before.Data) {
		return textout.Refuse(fmt.Sprintf("requires review: %s changed after the plan was shown; nothing more was written", path), "to plan again, here: ssh-keyflow fleet apply")
	}
	directory := filepath.Dir(path)
	if change.Delete() && !current.Exists {
		return nil
	}
	if current.Exists {
		if err := writeAtomic(path+BackupSuffix, current.Data, path, current.Mode, change.Security); err != nil {
			return fmt.Errorf("backup of %s failed; it is unchanged: %w", path, err)
		}
	}
	if change.Delete() {
		return os.Remove(path)
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return err
	}
	source, mode := "", change.NewMode
	if current.Exists {
		source, mode = path, current.Mode
	}
	return writeAtomic(path, change.After, source, mode, change.Security)
}

// writeAtomic writes data to a temporary file next to path with mode and the
// security of source (a file, or "" to inherit), then renames it over path.
func writeAtomic(path string, data []byte, source string, mode os.FileMode, security Security) error {
	if info, err := os.Lstat(path); err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("requires review: %s is a link or not a regular file", path)
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".ssh-keyflow-*")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer os.Remove(temporary)
	_, writeErr := file.Write(data)
	syncErr := file.Sync()
	closeErr := file.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	if err := os.Chmod(temporary, mode); err != nil {
		return err
	}
	if err := applySecurity(temporary, source, security); err != nil {
		return fmt.Errorf("set the ACL of %s: %w", path, err)
	}
	return os.Rename(temporary, path)
}
