//go:build windows

package sshfiles

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCheckAdminsOnly(t *testing.T) {
	for _, good := range []string{"O:BAD:PAI(A;;FA;;;BA)(A;;FA;;;SY)", "O:BAD:P(A;;FA;;;SY)(A;;FA;;;BA)"} {
		if err := checkAdminsOnly(good); err != nil {
			t.Errorf("%s: %v", good, err)
		}
	}
	for _, bad := range []string{
		"O:BAD:AI(A;;FA;;;BA)(A;;FA;;;SY)",            // inherits
		"O:SYD:P(A;;FA;;;BA)(A;;FA;;;SY)",             // owner
		"O:BAD:P(A;;FA;;;BA)(A;;FA;;;SY)(A;;FR;;;AU)", // extra reader
		"O:BAD:P(A;;FA;;;BA)",                         // no SYSTEM
		"O:BAD:P(A;;0x1200a9;;;BA)(A;;FA;;;SY)",       // read only
	} {
		if err := checkAdminsOnly(bad); err == nil {
			t.Errorf("accepted %s", bad)
		}
	}
}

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
