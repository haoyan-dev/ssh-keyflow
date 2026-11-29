//go:build !windows

package sshfiles

// applySecurity is a no-op outside Windows: the mode carries the permissions.
func applySecurity(string, string, Security) error { return nil }

// Account reports whether the current account is in the Administrators group
// and whether this process is elevated; both are false outside Windows.
func Account() (admin, elevated bool, err error) { return false, false, nil }

// DescribeSecurity is "" outside Windows.
func DescribeSecurity(string) (string, error) { return "", nil }
