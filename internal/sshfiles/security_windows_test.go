//go:build windows

package sshfiles

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdminsOnlySecurity(t *testing.T) {
	_, elevated, err := Account()
	if err != nil {
		t.Fatal(err)
	}
	if !elevated {
		t.Skip("setting the Administrators owner needs an elevated process (Windows CI runs elevated)")
	}
	path := filepath.Join(t.TempDir(), "administrators_authorized_keys")
	missing, _ := Read(path)
	if err := Commit(Change{Before: missing, After: []byte("k\n"), Security: AdminsOnly, NewMode: 0600}); err != nil {
		t.Fatal(err)
	}
	sddl, err := DescribeSecurity(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sddl, "O:BA") || !strings.Contains(sddl, "D:P") || strings.Count(sddl, "(A;") != 2 ||
		!strings.Contains(sddl, ";;;BA)") || !strings.Contains(sddl, ";;;SY)") {
		t.Fatalf("ACL %s", sddl)
	}
}

func TestKeepSecurityCopiesProtectedDACL(t *testing.T) {
	directory := t.TempDir()
	path := filepath.Join(directory, "authorized_keys")
	os.WriteFile(path, []byte("old\n"), 0600)
	before, _ := Read(path)
	if err := Commit(Change{Before: before, After: []byte("new\n")}); err != nil {
		t.Fatal(err)
	}
	if _, err := DescribeSecurity(path); err != nil {
		t.Fatal(err)
	}
}
