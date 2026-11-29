package app

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/user"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"ssh-keyflow/internal/roster"
	"ssh-keyflow/internal/sshd"
	"ssh-keyflow/internal/sshfiles"
	"ssh-keyflow/internal/state"
)

// ApplySystem is what `fleet apply` reads about the platform and account.
// A nil FleetOptions.System uses the running system; tests replace it.
type ApplySystem struct {
	Windows bool
	// SSHDDirectory is sshd's configuration directory, which holds
	// administrators_authorized_keys on Windows.
	SSHDDirectory string
	CurrentUser   func() (string, error)
	// Account reports Administrators membership and elevation (Windows only).
	Account func() (admin, elevated bool, err error)
}

func runningSystem() ApplySystem {
	return ApplySystem{
		Windows: runtime.GOOS == "windows", SSHDDirectory: sshd.Directory(), Account: sshfiles.Account,
		CurrentUser: func() (string, error) {
			current, err := user.Current()
			if err != nil {
				return "", err
			}
			return current.Username, nil
		},
	}
}

// Client file names in ~/.ssh/ssh-keyflow/; v0.10.0's known_hosts and config
// there are never read or reused (spec, ADR 0008).
const (
	knownHostsName = "fleet_known_hosts"
	configName     = "fleet_config"
)

// plannedFile is one file change of an apply plan.
type plannedFile struct {
	change sshfiles.Change
}

type applyPlan struct {
	remove  bool
	fleetID string
	version int64
	roles   []string
	files   []plannedFile
	notes   []string
}

func (plan applyPlan) settled() bool { return len(plan.files) == 0 }

func (plan applyPlan) label() string {
	return fmt.Sprintf("Type yes to write %d SSH file(s):", len(plan.files))
}

func (plan applyPlan) describe(output io.Writer) error {
	var text strings.Builder
	switch {
	case plan.remove && plan.settled():
		text.WriteString("No fleet entries in SSH files; nothing to remove.\n")
	case plan.remove:
		text.WriteString("Remove every fleet entry fleet apply wrote to SSH files\n")
	case plan.settled():
		fmt.Fprintf(&text, "SSH files already match roster version %d of fleet %s; nothing to do.\n", plan.version, plan.fleetID)
	default:
		fmt.Fprintf(&text, "Apply roster version %d of fleet %s to this node (roles %s)\n", plan.version, plan.fleetID, strings.Join(plan.roles, ","))
	}
	for _, note := range plan.notes {
		text.WriteString("Note: " + note + "\n")
	}
	for _, file := range plan.files {
		change := file.change
		text.WriteString(sshfiles.Diff(change.Before.Path, change.Before.Data, change.Before.Exists, change.After, change.Delete()))
	}
	if !plan.settled() {
		text.WriteString("Each replaced file's previous content is kept beside it in <file>" + sshfiles.BackupSuffix + ".\n")
	}
	_, err := io.WriteString(output, text.String())
	return err
}

func (plan applyPlan) apply(_ context.Context, options FleetOptions, _ *state.LockedStore, _ *state.State) error {
	var written []string
	for _, file := range plan.files {
		if err := sshfiles.Commit(file.change); err != nil {
			done := "none"
			if len(written) > 0 {
				done = strings.Join(written, ", ")
			}
			return fmt.Errorf("%w (already written: %s)", err, done)
		}
		written = append(written, file.change.Before.Path)
	}
	_, err := fmt.Fprintf(options.Output, "Wrote %d SSH file(s).\n", len(written))
	return err
}

// applyTarget is the remote authorized_keys file and how it is written.
type applyTarget struct {
	path     string
	security sshfiles.Security
	// skip is set when the file cannot be checked without elevation.
	skip bool
}

func (options FleetOptions) system() ApplySystem {
	if options.System != nil {
		return *options.System
	}
	return runningSystem()
}

// remoteTarget picks the authorized_keys file sshd reads for this account.
func (options FleetOptions) remoteTarget(system ApplySystem, writing bool) (applyTarget, []string, error) {
	target := applyTarget{path: filepath.Join(options.Home, ".ssh", "authorized_keys")}
	if !system.Windows {
		return target, nil, nil
	}
	admin, elevated, err := system.Account()
	if err != nil {
		return applyTarget{}, nil, fmt.Errorf("cannot read this account's groups: %w", err)
	}
	if !admin {
		return target, nil, nil
	}
	target = applyTarget{path: filepath.Join(system.SSHDDirectory, "administrators_authorized_keys"), security: sshfiles.AdminsOnly}
	if elevated {
		return target, nil, nil
	}
	if writing {
		return applyTarget{}, nil, fmt.Errorf("this account is an administrator, so sshd reads %s, which only an elevated process may change; open an elevated terminal (Run as administrator) and rerun fleet apply; nothing was changed", target.path)
	}
	target.skip = true
	return target, []string{fmt.Sprintf("%s was not checked: this administrator account needs an elevated terminal to change it", target.path)}, nil
}

// checkLoginAccount stops a remote apply run by another account than the
// node's login account, whose authorized_keys sshd reads.
func checkLoginAccount(system ApplySystem, account string) error {
	name, err := system.CurrentUser()
	if err != nil {
		return fmt.Errorf("cannot read the current account: %w", err)
	}
	if system.Windows {
		name = name[strings.LastIndex(name, `\`)+1:]
		if strings.EqualFold(name, account) {
			return nil
		}
	} else if name == account {
		return nil
	}
	return fmt.Errorf("fleet apply writes the authorized_keys of login account %s, but it runs as %s; run it as %s", account, name, account)
}

// remoteBody is one line per client key of every other client node.
func remoteBody(current roster.Roster, self string) []string {
	body := []string{}
	for _, node := range current.Nodes {
		if node.ID == self || !slices.Contains(node.Roles, roster.RoleClient) {
			continue
		}
		for _, key := range node.ClientKeys {
			body = append(body, key+" ssh-keyflow:"+node.Name)
		}
	}
	return body
}

// clientBodies are the lines of fleet_known_hosts and fleet_config for every
// other remote node.
func clientBodies(current roster.Roster, self string, home, knownHosts string, identities []string) (known, config []string) {
	known, config = []string{}, []string{}
	for _, node := range current.Nodes {
		if node.ID == self || !slices.Contains(node.Roles, roster.RoleRemote) {
			continue
		}
		for _, key := range node.HostKeys {
			known = append(known, node.ID+" "+key)
		}
		port, account := node.Port, node.LoginAccount
		if port == 0 {
			port = roster.DefaultPort
		}
		if account == "" {
			account = current.LoginAccount
		}
		config = append(config, "Host "+node.Name, "  HostName "+node.Addresses[0], fmt.Sprintf("  Port %d", port), "  User "+account,
			"  HostKeyAlias "+node.ID, "  UserKnownHostsFile "+sshfiles.QuotePath(home, knownHosts), "  StrictHostKeyChecking yes")
		for _, identity := range identities {
			config = append(config, "  IdentityFile "+sshfiles.QuotePath(home, identity))
		}
		if len(identities) > 0 {
			config = append(config, "  IdentitiesOnly yes")
		}
	}
	return known, config
}

// identities are the private key paths of this node's managed client keys
// that the roster lists for it.
func identities(document state.State, self roster.Node) ([]string, error) {
	var paths []string
	if document.Node == nil {
		return nil, nil
	}
	for _, id := range document.Node.ClientKeyIDs {
		text, err := publicKeyText(document, id)
		if err != nil {
			return nil, fmt.Errorf("client key %s: %w", id, err)
		}
		if !slices.Contains(self.ClientKeys, text) {
			continue
		}
		key, err := usableKey(document, id)
		if err != nil {
			return nil, err
		}
		paths = append(paths, key.PrivatePath)
	}
	return paths, nil
}

// ownedChange plans writing want (nil deletes) to an app-owned file. A file
// of that name without our header is never touched.
func (options FleetOptions) ownedChange(path string, want []byte) (*sshfiles.Change, []string, error) {
	file, err := sshfiles.Read(path)
	if err != nil {
		return nil, nil, err
	}
	if !file.Exists {
		if want == nil {
			return nil, nil, nil
		}
		return &sshfiles.Change{Before: file, After: want, NewMode: 0600}, nil, nil
	}
	owned, err := sshfiles.ParseOwned(file.Data)
	if err != nil {
		if want == nil {
			return nil, []string{fmt.Sprintf("%s has no ssh-keyflow header, so it is not fleet apply's and is left alone", path)}, nil
		}
		return nil, nil, fmt.Errorf("requires review: %s exists without an ssh-keyflow header; move it away so fleet apply can own it", path)
	}
	if owned.Edited && !options.OverwriteEdited {
		return nil, nil, fmt.Errorf("requires review: %s was edited by hand; rerun with --overwrite-edited to replace it", path)
	}
	if want != nil && bytes.Equal(file.Data, want) {
		return nil, nil, nil
	}
	return &sshfiles.Change{Before: file, After: want}, nil, nil
}

// includeChange plans adding (or removing) the marked Include in ~/.ssh/config.
func includeChange(path string, add bool) (*sshfiles.Change, []string, error) {
	file, err := sshfiles.Read(path)
	if err != nil {
		return nil, nil, err
	}
	switch found := sshfiles.FindInclude(file.Data); {
	case add && found == sshfiles.IncludeAbsent:
		return &sshfiles.Change{Before: file, After: sshfiles.AddInclude(file.Data), NewMode: 0600}, nil, nil
	case add && found == sshfiles.IncludeByHand:
		return nil, []string{fmt.Sprintf("%s already includes fleet_config without the ssh-keyflow marker; it is kept as written", path)}, nil
	case !add && found == sshfiles.IncludeMarked:
		return &sshfiles.Change{Before: file, After: sshfiles.RemoveInclude(file.Data)}, nil, nil
	case !add && found == sshfiles.IncludeByHand:
		return nil, []string{fmt.Sprintf("%s includes fleet_config without the ssh-keyflow marker; remove that line by hand", path)}, nil
	}
	return nil, nil, nil
}

func (plan *applyPlan) add(change *sshfiles.Change, notes []string, err error) error {
	if err != nil {
		return err
	}
	plan.notes = append(plan.notes, notes...)
	if change != nil {
		plan.files = append(plan.files, plannedFile{change: *change})
	}
	return nil
}

func (options FleetOptions) planApply(document state.State) (applyPlan, error) {
	system := options.system()
	plan := applyPlan{remove: options.Remove}
	var current roster.Roster
	var self roster.Node
	if !options.Remove {
		fleet := document.Fleet
		if fleet == nil || fleet.Accepted == nil {
			return applyPlan{}, fmt.Errorf("no accepted roster; run fleet accept (or fleet init on the admin node) first")
		}
		if document.Node == nil {
			return applyPlan{}, fmt.Errorf("no node description; run node set first")
		}
		var err error
		if current, err = roster.Parse([]byte(fleet.Accepted.Roster)); err != nil {
			return applyPlan{}, fmt.Errorf("accepted roster: %w", err)
		}
		index := slices.IndexFunc(current.Nodes, func(node roster.Node) bool { return node.ID == document.Node.ID })
		if index < 0 {
			return applyPlan{}, fmt.Errorf("this node (%s %s) is not in roster version %d; run node export here and fleet add on the admin node, then fleet accept the new roster", document.Node.Name, document.Node.ID, current.Version)
		}
		self = current.Nodes[index]
		plan.fleetID, plan.version, plan.roles = current.FleetID, current.Version, self.Roles
	}
	isRemote := !options.Remove && slices.Contains(self.Roles, roster.RoleRemote)
	isClient := !options.Remove && slices.Contains(self.Roles, roster.RoleClient)

	ownDirectory := state.Directory(options.Home)
	knownHosts, config := filepath.Join(ownDirectory, knownHostsName), filepath.Join(ownDirectory, configName)
	sshConfig := filepath.Join(options.Home, ".ssh", "config")
	if isClient {
		paths, err := identities(document, self)
		if err != nil {
			return applyPlan{}, err
		}
		known, hosts := clientBodies(current, self.ID, options.Home, knownHosts, paths)
		if err := plan.add(options.ownedChange(knownHosts, sshfiles.RenderOwned(plan.fleetID, plan.version, known))); err != nil {
			return applyPlan{}, err
		}
		if err := plan.add(options.ownedChange(config, sshfiles.RenderOwned(plan.fleetID, plan.version, hosts))); err != nil {
			return applyPlan{}, err
		}
		if err := plan.add(includeChange(sshConfig, true)); err != nil {
			return applyPlan{}, err
		}
	} else {
		// The Include goes first, so ssh never includes a missing file.
		if err := plan.add(includeChange(sshConfig, false)); err != nil {
			return applyPlan{}, err
		}
		for _, path := range []string{config, knownHosts} {
			if err := plan.add(options.ownedChange(path, nil)); err != nil {
				return applyPlan{}, err
			}
		}
	}

	target, notes, err := options.remoteTarget(system, isRemote)
	if err != nil {
		return applyPlan{}, err
	}
	plan.notes = append(plan.notes, notes...)
	if target.skip {
		return plan, nil
	}
	file, err := sshfiles.Read(target.path)
	if err != nil {
		return applyPlan{}, err
	}
	keys, err := sshfiles.ParseKeys(file.Data)
	if err != nil {
		return applyPlan{}, fmt.Errorf("requires review: %s: %w", target.path, err)
	}
	edit := sshfiles.BlockEdit{FleetID: plan.fleetID, Version: plan.version, AnyFleet: options.Remove, OverwriteEdited: options.OverwriteEdited}
	if isRemote {
		account := self.LoginAccount
		if account == "" {
			account = current.LoginAccount
		}
		if err := checkLoginAccount(system, account); err != nil {
			return applyPlan{}, err
		}
		edit.Body = remoteBody(current, self.ID)
	}
	after, err := sshfiles.EditKeys(keys, edit)
	if err != nil {
		return applyPlan{}, fmt.Errorf("%s: %w", target.path, err)
	}
	if bytes.Equal(after, file.Data) {
		return plan, nil
	}
	if isRemote && keys.Outside == 0 && !options.NoBreakGlass {
		return applyPlan{}, fmt.Errorf("refused: %s has no key outside the managed block, so a broken block could lock this account out; add a break-glass key there first (for example with keys public on another machine), or rerun with --no-break-glass", target.path)
	}
	if options.Remove && keys.Outside == 0 && len(keys.Blocks) > 0 {
		plan.notes = append(plan.notes, fmt.Sprintf("%s keeps no key after removal; this account then accepts no SSH key login", target.path))
	}
	plan.files = append(plan.files, plannedFile{change: sshfiles.Change{Before: file, After: after, Security: target.security, NewMode: 0600}})
	return plan, nil
}

// ApplyFleet writes the accepted roster to this node's SSH files after one
// terminal yes: the managed block in authorized_keys (remote role) and
// fleet_known_hosts, fleet_config and the marked Include (client role).
// With Remove it deletes everything apply wrote. A dry run only prints.
func ApplyFleet(ctx context.Context, options FleetOptions) error {
	if err := options.defaults(); err != nil {
		return err
	}
	if !options.Remove && options.MaxAge > 0 {
		if document, err := state.Load(options.Home); err == nil && document.Fleet != nil && document.Fleet.Accepted != nil {
			if parsed, err := roster.Parse([]byte(document.Fleet.Accepted.Roster)); err == nil {
				if warning := roster.AgeWarning(parsed, options.MaxAge, time.Now()); warning != "" {
					if _, err := fmt.Fprintln(options.Error, warning); err != nil {
						return err
					}
				}
			}
		}
	}
	return runFleetChange(options, func(document state.State) (fleetChange, error) {
		plan, err := options.planApply(document)
		return plan, err
	})(ctx)
}
