//go:build windows

package sshfiles

import (
	"fmt"
	"slices"
	"strings"

	"golang.org/x/sys/windows"
)

// fileAllAccess is FILE_ALL_ACCESS ("FA" in SDDL).
const fileAllAccess windows.ACCESS_MASK = 0x1F01FF

// applySecurity sets the DACL of path: the one of source (keeping whether it
// is protected), the Administrators/SYSTEM DACL for AdminsOnly, or nothing,
// so a new file inherits from its directory.
func applySecurity(path, source string, security Security) error {
	if security == AdminsOnly {
		admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
		if err != nil {
			return err
		}
		system, err := windows.CreateWellKnownSid(windows.WinLocalSystemSid)
		if err != nil {
			return err
		}
		var entries []windows.EXPLICIT_ACCESS
		for _, sid := range []*windows.SID{admins, system} {
			entries = append(entries, windows.EXPLICIT_ACCESS{
				AccessPermissions: fileAllAccess, AccessMode: windows.GRANT_ACCESS, Inheritance: windows.NO_INHERITANCE,
				Trustee: windows.TRUSTEE{TrusteeForm: windows.TRUSTEE_IS_SID, TrusteeType: windows.TRUSTEE_IS_WELL_KNOWN_GROUP, TrusteeValue: windows.TrusteeValueFromSID(sid)},
			})
		}
		acl, err := windows.ACLFromEntries(entries, nil)
		if err != nil {
			return err
		}
		if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
			windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, admins, nil, acl, nil); err != nil {
			return err
		}
		return verifyAdminsOnly(path)
	}
	if source == "" {
		return nil
	}
	descriptor, err := windows.GetNamedSecurityInfo(source, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	dacl, _, err := descriptor.DACL()
	if err != nil {
		return err
	}
	control, _, err := descriptor.Control()
	if err != nil {
		return err
	}
	information := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION | windows.UNPROTECTED_DACL_SECURITY_INFORMATION)
	if control&windows.SE_DACL_PROTECTED != 0 {
		information = windows.DACL_SECURITY_INFORMATION | windows.PROTECTED_DACL_SECURITY_INFORMATION
	}
	return windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, information, nil, nil, dacl, nil)
}

// verifyAdminsOnly reads the security of path back and fails unless its owner
// is Administrators and its protected DACL grants full control to
// Administrators and SYSTEM only.
func verifyAdminsOnly(path string) error {
	sddl, err := DescribeSecurity(path)
	if err != nil {
		return err
	}
	return checkAdminsOnly(sddl)
}

// checkAdminsOnly checks an SDDL owner and DACL against AdminsOnly.
func checkAdminsOnly(sddl string) error {
	// The DACL is "D:<flags>(ace)(ace)"; the flags include P (protected) and
	// may include AI (auto-inherited).
	owner, dacl, found := strings.Cut(sddl, "D:")
	flags, aces, _ := strings.Cut(dacl, "(")
	entries := strings.Split(strings.TrimSuffix(aces, ")"), ")(")
	slices.Sort(entries)
	if !found || owner != "O:BA" || !strings.Contains(flags, "P") || !slices.Equal(entries, []string{"A;;FA;;;BA", "A;;FA;;;SY"}) {
		return fmt.Errorf("the written ACL is %s, not owner Administrators with full control for Administrators and SYSTEM only", sddl)
	}
	return nil
}

// Account reports whether the current account is in the Administrators group,
// even as a deny-only group of a UAC-filtered token, and whether this process
// is elevated.
func Account() (admin, elevated bool, err error) {
	token := windows.GetCurrentProcessToken()
	admins, err := windows.CreateWellKnownSid(windows.WinBuiltinAdministratorsSid)
	if err != nil {
		return false, false, err
	}
	groups, err := token.GetTokenGroups()
	if err != nil {
		return false, false, err
	}
	for _, group := range groups.AllGroups() {
		if group.Sid.Equals(admins) {
			admin = true
		}
	}
	return admin, token.IsElevated(), nil
}

// DescribeSecurity is the owner and DACL of path in SDDL, for tests and review.
func DescribeSecurity(path string) (string, error) {
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return "", err
	}
	return descriptor.String(), nil
}
