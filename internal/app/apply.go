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
	"ssh-keyflow/internal/textout"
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

type applyPlan struct {
	remove  bool
	fleetID string
	version int64
	roles   []string
	files   []sshfiles.Change
	notes   []string
	// warning is the roster age warning, printed to stderr before the plan.
	warning string
	stderr  io.Writer
}

func (plan applyPlan) settled() bool { return len(plan.files) == 0 }

func (plan applyPlan) label() string {
	return fmt.Sprintf("Type yes to write %d SSH file(s):", len(plan.files))
}

func (plan applyPlan) describe(output io.Writer) error {
	if plan.warning != "" {
		if _, err := fmt.Fprintln(plan.stderr, plan.warning); err != nil {
			return err
		}
	}
	text := planText{}
	switch {
	case plan.remove && plan.settled():
		text.summary = "No fleet entries in SSH files; nothing to remove."
	case plan.remove:
		text.summary = fmt.Sprintf("Remove every fleet entry fleet apply wrote to SSH files (%d file(s))", len(plan.files))
	case plan.settled():
		text.summary = fmt.Sprintf("SSH files already match roster version %d of fleet %s; nothing to do.", plan.version, plan.fleetID)
	default:
		text.summary = fmt.Sprintf("Apply roster version %d of fleet %s to this node (roles %s, %d file(s))", plan.version, plan.fleetID, strings.Join(plan.roles, ","), len(plan.files))
	}
	if len(plan.notes) > 0 {
		text.sections = append(text.sections, textout.Section{Title: "Notes", Lines: plan.notes})
	}
	if len(plan.files) > 0 {
		rows := make([][]string, 0, len(plan.files))
		for _, change := range plan.files {
			rows = append(rows, []string{fileAction(change), change.Before.Path})
		}
		text.sections = append(text.sections, textout.Section{Title: "Files", Lines: textout.Table([]string{"Action", "File"}, rows...)})
	}
	for _, change := range plan.files {
		text.sections = append(text.sections, textout.Section{Title: fileAction(change) + " " + change.Before.Path, Lines: diffLines(change)})
	}
	if !plan.settled() {
		text.closing = append(text.closing, "Each replaced file's previous content is kept beside it in <file>"+sshfiles.BackupSuffix+".")
	}
	return text.write(output)
}

// fileAction names what fleet apply does to a file.
func fileAction(change sshfiles.Change) string {
	switch {
	case change.Delete():
		return "Delete"
	case !change.Before.Exists:
		return "Create"
	}
	return "Update"
}

// diffLines are the lines of a file's diff without its ---/+++ header, which
// the section title replaces; the content, its line markers and the
// no-line-ending indication are kept.
func diffLines(change sshfiles.Change) []string {
	lines := strings.Split(strings.TrimSuffix(sshfiles.Diff(change), "\n"), "\n")
	if len(lines) >= 2 && strings.HasPrefix(lines[0], "--- ") && strings.HasPrefix(lines[1], "+++ ") {
		lines = lines[2:]
	}
	return lines
}

func (plan applyPlan) apply(_ context.Context, options FleetOptions, _ *state.LockedStore, _ *state.State) error {
	var written []string
	for _, change := range plan.files {
		if err := sshfiles.Commit(change); err != nil {
			done := "none"
			if len(written) > 0 {
				done = strings.Join(written, ", ")
			}
			return fmt.Errorf("%w (already written: %s)", err, done)
		}
		written = append(written, change.Before.Path)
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
		return applyTarget{}, nil, textout.Refuse(fmt.Sprintf("this account is an administrator, so sshd reads %s, which only an elevated process may change; nothing was changed", target.path),
			"in an elevated terminal (Run as administrator): ssh-keyflow fleet apply")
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
	return textout.Refuse(fmt.Sprintf("fleet apply writes the authorized_keys of login account %s, but it runs as %s", account, name),
		fmt.Sprintf("as %s: ssh-keyflow fleet apply", account))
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
		port := node.Port
		if port == 0 {
			port = roster.DefaultPort
		}
		// roster.Parse requires at least one address for the remote role.
		config = append(config, "Host "+node.Name, "  HostName "+node.Addresses[0], fmt.Sprintf("  Port %d", port), "  User "+loginAccount(current, node),
			"  HostKeyAlias "+node.ID, "  UserKnownHostsFile "+sshfiles.QuotePath(home, knownHosts), "  StrictHostKeyChecking yes")
		for _, identity := range identities {
			config = append(config, "  IdentityFile "+sshfiles.QuotePath(home, identity))
		}
		config = append(config, "  IdentitiesOnly yes")
	}
	return known, config
}

// loginAccount is the account a remote node accepts logins for: its override
// or the roster's common account.
func loginAccount(current roster.Roster, node roster.Node) string {
	if node.LoginAccount != "" {
		return node.LoginAccount
	}
	return current.LoginAccount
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
	if len(paths) == 0 {
		return nil, textout.Refuse("none of this node's client keys in the roster is a managed key here",
			"here: ssh-keyflow node set --key <name>",
			"here: ssh-keyflow node export --out <dir>",
			"on the admin node: ssh-keyflow fleet add <dir>")
	}
	return paths, nil
}

// ownedChange plans writing want (nil deletes) to an app-owned file of fleet
// fleetID. A file of that name without our header, or of another fleet
// (except with --remove), is never touched.
func (options FleetOptions) ownedChange(path, fleetID string, want []byte) (*sshfiles.Change, []string, error) {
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
		return nil, nil, textout.Refuse(fmt.Sprintf("requires review: %s exists without an ssh-keyflow header", path),
			"move it away so fleet apply can own it")
	}
	if !options.Remove && owned.FleetID != fleetID {
		if want == nil {
			return nil, []string{fmt.Sprintf("%s belongs to fleet %s, so it is left alone; fleet apply --remove deletes it", path, owned.FleetID)}, nil
		}
		return nil, nil, textout.Refuse(fmt.Sprintf("requires review: %s belongs to fleet %s", path, owned.FleetID),
			"ssh-keyflow fleet apply --remove (or remove it by hand)")
	}
	if owned.Edited && !options.OverwriteEdited {
		return nil, nil, textout.Refuse(fmt.Sprintf("requires review: %s was edited by hand", path),
			"to replace it: ssh-keyflow fleet apply --overwrite-edited")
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
		plan.files = append(plan.files, *change)
	}
	return nil
}

func (options FleetOptions) planApply(document state.State) (applyPlan, error) {
	system := options.system()
	plan := applyPlan{remove: options.Remove, stderr: options.Error}
	var current roster.Roster
	var self roster.Node
	if !options.Remove {
		fleet := document.Fleet
		if fleet == nil || fleet.Accepted == nil {
			return applyPlan{}, textout.Refuse("no accepted roster",
				"here: ssh-keyflow fleet accept <dir>",
				"or, on the admin node: ssh-keyflow fleet init --login-account <name>")
		}
		if document.Node == nil {
			return applyPlan{}, errNoNode
		}
		var err error
		if current, err = roster.Parse([]byte(fleet.Accepted.Roster)); err != nil {
			return applyPlan{}, fmt.Errorf("accepted roster: %w", err)
		}
		index := slices.IndexFunc(current.Nodes, func(node roster.Node) bool { return node.ID == document.Node.ID })
		if index < 0 {
			return applyPlan{}, textout.Refuse(fmt.Sprintf("this node (%s %s) is not in roster version %d", document.Node.Name, document.Node.ID, current.Version),
				"here: ssh-keyflow node export --out <dir>",
				"on the admin node: ssh-keyflow fleet add <dir>",
				"here, with the new roster: ssh-keyflow fleet accept <dir>")
		}
		self = current.Nodes[index]
		plan.fleetID, plan.version, plan.roles = current.FleetID, current.Version, self.Roles
		if options.MaxAge > 0 {
			plan.warning = roster.AgeWarning(current, options.MaxAge, time.Now())
		}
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
		if err := plan.add(options.ownedChange(knownHosts, plan.fleetID, sshfiles.RenderOwned(plan.fleetID, plan.version, known))); err != nil {
			return applyPlan{}, err
		}
		if err := plan.add(options.ownedChange(config, plan.fleetID, sshfiles.RenderOwned(plan.fleetID, plan.version, hosts))); err != nil {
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
			if err := plan.add(options.ownedChange(path, plan.fleetID, nil)); err != nil {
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
		if err := checkLoginAccount(system, loginAccount(current, self)); err != nil {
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
		return applyPlan{}, textout.Refuse(fmt.Sprintf("refused: %s has no key outside the managed block, so a broken block could lock this account out", target.path),
			"add a break-glass key there first (for example the output of ssh-keyflow keys public on another machine)",
			"or, to write the block anyway: ssh-keyflow fleet apply --no-break-glass")
	}
	if options.Remove && keys.Outside == 0 && len(keys.Blocks) > 0 {
		plan.notes = append(plan.notes, fmt.Sprintf("%s keeps no key after removal; this account then accepts no SSH key login", target.path))
	}
	plan.files = append(plan.files, sshfiles.Change{Before: file, After: after, Security: target.security, NewMode: 0600})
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
	return runFleetChange(options, func(document state.State) (fleetChange, error) {
		plan, err := options.planApply(document)
		return plan, err
	})(ctx)
}
