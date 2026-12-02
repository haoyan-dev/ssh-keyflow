package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/textout"
)

// defaultMaxAge is --max-age in days (roster-format 3, decision B).
const defaultMaxAge = 30

// maxMaxAge (100 years) keeps --max-age far below time.Duration's limit.
const maxMaxAge = 36500

func fleetCommand(options Options) *cobra.Command {
	fleet := &cobra.Command{
		Use: "fleet", Short: "Create and sign the fleet roster", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error { return command.Help() },
	}
	fleet.AddCommand(fleetInitCommand(options), fleetSignCommand(options), fleetAddCommand(options), fleetShowCommand(options),
		exportCommand(options, "Write the accepted roster, its signature and the fleet root public key", app.ExportFleet),
		fleetAcceptCommand(options), fleetApplyCommand(options), fleetApproveCommand(options), fleetJoinCommand(options), fleetSyncCommand(options), fleetServeCommand(options),
		targetCommand(options, signingTerminal, "remove <node-name-or-id>", "Sign the next roster version without the node (admin node)", nil, app.RemoveNode),
		fleetRootCommand(options), fleetPublishURLCommand(options), fleetLeaveCommand(options))
	return fleet
}

func fleetPublishURLCommand(options Options) *cobra.Command {
	publish := &cobra.Command{
		Use: "publish-url", Short: "Set the https:// URL the fleet export is published at", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error { return command.Help() },
	}
	publish.AddCommand(targetCommand(options, signingTerminal, "set <https-url>",
		"Sign the next roster version with this publish URL; admin nodes fetch the export there before signing (admin node)", app.CheckPublishURL, app.SetPublishURL))
	return publish
}

func fleetLeaveCommand(options Options) *cobra.Command {
	request := &app.FleetOptions{}
	command := &cobra.Command{
		Use: "leave", Short: "Remove this node's fleet from state and move its root key files aside, to init or join another fleet", Args: cobra.NoArgs,
		RunE: fleetChange(options, request, confirmationTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
			return app.LeaveFleet(command.Context(), fleet)
		}),
	}
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Print the plan without asking or writing")
	command.Flags().BoolVar(&request.AbandonFleet, "abandon-fleet", false, "Leave even when no other node could sign the fleet again")
	return command
}

func fleetRootCommand(options Options) *cobra.Command {
	root := &cobra.Command{
		Use: "root", Short: "Add, retire or sign with fleet root keys", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error { return command.Help() },
	}
	root.AddCommand(
		targetCommand(options, signingTerminal, "add <public-key-file>", "Sign the next roster version listing one more root, such as an offline backup key (admin node)", nil, app.AddRoot),
		targetCommand(options, signingTerminal, "retire <fingerprint>", "Sign the next roster version without the root (admin node)", app.CheckFingerprint, app.RetireRoot),
		targetCommand(options, confirmationTerminal, "use <private-key-file>", "Sign with the private key of a pinned root on this node", nil, app.UseRoot))
	return root
}

// targetCommand is a fleet change with one argument, FleetOptions.Target;
// check, if set, rejects a malformed argument as a usage error.
func targetCommand(options Options, need terminalNeed, use, short string, check func(string) error, run func(context.Context, app.FleetOptions) error) *cobra.Command {
	request := &app.FleetOptions{}
	command := &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: fleetChange(options, request, need, func(command *cobra.Command, fleet app.FleetOptions) error {
			fleet.Target = command.Flags().Arg(0)
			return run(command.Context(), fleet)
		}),
	}
	if check != nil {
		command.PreRunE = func(_ *cobra.Command, arguments []string) error { return check(arguments[0]) }
	}
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Print the plan without asking or writing")
	if need == signingTerminal {
		offlineFlag(command, request)
	}
	return command
}

// offlineFlag adds --offline to a signing command.
func offlineFlag(command *cobra.Command, request *app.FleetOptions) {
	command.Flags().BoolVar(&request.Offline, "offline", false, "Sign without first fetching the version published at the roster's publish URL; risks a fork")
}

// maxAgeFlag adds --max-age and returns a check that converts it; a value
// outside 1 to maxMaxAge days is a usage error.
func maxAgeFlag(command *cobra.Command) func() (time.Duration, error) {
	days := defaultMaxAge
	command.Flags().IntVar(&days, "max-age", defaultMaxAge, "Warn when the roster is older than this many days")
	return func() (time.Duration, error) {
		if days < 1 || days > maxMaxAge {
			return 0, fmt.Errorf("%w: --max-age must be 1 to %d days", app.ErrInvalidInput, maxMaxAge)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}
}

// checkDirectory rejects a missing or unreadable `<dir>` as a usage error,
// before the terminal check.
func checkDirectory(options Options) func(*cobra.Command, []string) error {
	return func(_ *cobra.Command, arguments []string) error {
		home, err := userHome(options)
		if err != nil {
			return executionError{err}
		}
		return app.CheckInputDirectory(home, arguments[0])
	}
}

// exportCommand is `node export` or `fleet export`: no state change, so no
// confirmation; --out must be absent or empty.
func exportCommand(options Options, short string, export func(app.ExportOptions) error) *cobra.Command {
	out := ""
	command := &cobra.Command{
		Use: "export", Short: short, Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			home, err := userHome(options)
			if err != nil {
				return executionError{err}
			}
			return asExecutionError(export(app.ExportOptions{Home: home, Out: out, Output: options.Output, Error: options.Error}))
		},
	}
	command.Flags().StringVar(&out, "out", "", "Output directory, absent or empty (required)")
	command.MarkFlagRequired("out")
	return command
}

// directoryCommand is `fleet add <dir>` or `fleet accept <dir>`: `<dir>` is
// checked as a usage error before anything else runs.
func directoryCommand(options Options, request *app.FleetOptions, need terminalNeed, use, short string, run func(context.Context, app.FleetOptions) error) *cobra.Command {
	command := &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1), PreRunE: checkDirectory(options),
		RunE: fleetChange(options, request, need, func(command *cobra.Command, fleet app.FleetOptions) error {
			fleet.Dir = command.Flags().Arg(0)
			return run(command.Context(), fleet)
		}),
	}
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Print the plan without asking or writing")
	if need == signingTerminal {
		offlineFlag(command, request)
	}
	return command
}

func fleetAddCommand(options Options) *cobra.Command {
	return directoryCommand(options, &app.FleetOptions{}, signingTerminal, "add <dir>",
		"Add or replace the node in <dir>/node.json and sign the next roster version (admin node)", app.AddNode)
}

func fleetAcceptCommand(options Options) *cobra.Command {
	request := &app.FleetOptions{}
	command := directoryCommand(options, request, confirmationTerminal, "accept <dir>", "Verify and accept the roster exported to <dir>", app.AcceptFleet)
	command.Flags().BoolVar(&request.Repin, "repin", false, "Accept a roster signed by a root this node does not pin, after a yes, and pin its roots")
	command.Flags().BoolVar(&request.Supersede, "supersede", false, "Replace the accepted roster with one that forks from it, after a yes; an admin node lists the node changes it loses")
	readMaxAge, checkDir := maxAgeFlag(command), command.PreRunE
	command.PreRunE = func(command *cobra.Command, arguments []string) (err error) {
		if request.MaxAge, err = readMaxAge(); err != nil {
			return err
		}
		return checkDir(command, arguments)
	}
	return command
}

func fleetApplyCommand(options Options) *cobra.Command {
	request := &app.FleetOptions{}
	command := &cobra.Command{
		Use: "apply", Short: "Write the accepted roster to this node's authorized_keys, fleet_known_hosts, fleet_config and ~/.ssh/config Include", Args: cobra.NoArgs,
	}
	readMaxAge := maxAgeFlag(command)
	command.PreRunE = func(*cobra.Command, []string) (err error) {
		request.MaxAge, err = readMaxAge()
		return err
	}
	command.RunE = fleetChange(options, request, confirmationTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
		return app.ApplyFleet(command.Context(), fleet)
	})
	command.Flags().BoolVar(&request.Remove, "remove", false, "Remove every fleet entry fleet apply wrote")
	command.Flags().BoolVar(&request.OverwriteEdited, "overwrite-edited", false, "Replace or remove a managed block or file that was edited by hand")
	command.Flags().BoolVar(&request.NoBreakGlass, "no-break-glass", false, "Write the managed block even when no key is left outside it")
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Print the diff without asking or writing")
	return command
}

// terminalNeed is when and why a fleet change needs a real terminal.
type terminalNeed int

const (
	// signingTerminal is checked before planning: native ssh-keygen asks for
	// the passphrase there.
	signingTerminal terminalNeed = iota
	// confirmationTerminal is checked only once the change needs a prompt, so
	// accepting the same roster again needs none (roster-format 2 rule 5).
	confirmationTerminal
	// sessionTerminal is checked before anything runs: fleet approve and
	// fleet join read the code, a yes and (approve) the passphrase there, and
	// have no --dry-run.
	sessionTerminal
	// noTerminal needs no terminal and wires no confirmation: fleet sync
	// runs from a schedule and never prompts.
	noTerminal
)

// fleetChange runs a fleet command that changes state; a terminal is
// required unless --dry-run.
func fleetChange(options Options, request *app.FleetOptions, need terminalNeed, run func(*cobra.Command, app.FleetOptions) error) func(*cobra.Command, []string) error {
	return func(command *cobra.Command, _ []string) error {
		if !request.DryRun && need == signingTerminal && !terminal(options.Input) {
			return executionError{textout.Refuse("this operation requires a real terminal for explicit confirmation and the passphrase",
				"rerun it in a real terminal",
				"or rerun it with --dry-run, which needs no terminal")}
		}
		if need == sessionTerminal && !terminal(options.Input) {
			return executionError{fmt.Errorf("this operation requires a real terminal for the one-time code and explicit confirmation")}
		}
		home, err := userHome(options)
		if err != nil {
			return executionError{err}
		}
		fleet := *request
		fleet.Home, fleet.Input, fleet.Output, fleet.Error, fleet.Runner = home, options.Input, options.Output, options.Error, options.Runner
		fleet.System = options.System
		if need != noTerminal {
			fleet.Confirm = func(string) (bool, error) { return app.ReadConfirmation(options.Input) }
		}
		if need == confirmationTerminal {
			fleet.RequireTerminal = requireConfirmationTerminal(options.Input)
		}
		return asExecutionError(run(command, fleet))
	}
}

func fleetInitCommand(options Options) *cobra.Command {
	request := &app.FleetOptions{}
	command := &cobra.Command{
		Use: "init", Short: "Create the fleet root key and sign roster version 1 (admin node)", Args: cobra.NoArgs,
		PreRunE: func(*cobra.Command, []string) error { return app.CheckLoginAccount(request.LoginAccount) },
		RunE: fleetChange(options, request, signingTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
			return app.InitFleet(command.Context(), fleet)
		}),
	}
	command.Flags().StringVar(&request.LoginAccount, "login-account", "", "The fleet's common login account (required)")
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Print the plan without asking or writing")
	command.MarkFlagRequired("login-account")
	return command
}

func fleetSignCommand(options Options) *cobra.Command {
	request := &app.FleetOptions{}
	command := &cobra.Command{
		Use: "sign", Short: "Sign the next roster version with this node's current description (admin node)", Args: cobra.NoArgs,
		RunE: fleetChange(options, request, signingTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
			return app.SignFleet(command.Context(), fleet)
		}),
	}
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Print the plan without asking or writing")
	offlineFlag(command, request)
	return command
}

func fleetShowCommand(options Options) *cobra.Command {
	asJSON := false
	command := &cobra.Command{
		Use: "show", Short: "Print the accepted roster and pinned root fingerprints", Args: cobra.NoArgs,
	}
	readMaxAge := maxAgeFlag(command)
	command.RunE = func(*cobra.Command, []string) error {
		maxAge, err := readMaxAge()
		if err != nil {
			return err
		}
		home, err := userHome(options)
		if err != nil {
			return executionError{err}
		}
		now := time.Now()
		view, warnings, err := app.ShowFleet(home, maxAge, now)
		if err != nil {
			return executionError{err}
		}
		for _, warning := range warnings {
			fmt.Fprintln(options.Error, warning)
		}
		if asJSON {
			return asExecutionError(json.NewEncoder(options.Output).Encode(view))
		}
		if view.Fleet == nil {
			_, err := fmt.Fprintln(options.Output, "No accepted roster yet; run fleet init on the admin node.")
			return asExecutionError(err)
		}
		_, err = fmt.Fprint(options.Output, app.DescribeRoster(*view.Fleet, now))
		return asExecutionError(err)
	}
	command.Flags().BoolVar(&asJSON, "json", false, "Write machine-readable JSON; diagnostics go to stderr")
	return command
}

// The default and range of fleet approve --timeout (fleet join spec).
const (
	defaultJoinTimeout = 10 * time.Minute
	minJoinTimeout     = time.Minute
	maxJoinTimeout     = time.Hour
)

func fleetApproveCommand(options Options) *cobra.Command {
	request := &app.JoinOptions{}
	command := &cobra.Command{
		Use: "approve", Short: "Serve one fleet join over TCP: show a one-time code, then add the joining node and sign the next roster version (admin node)", Args: cobra.NoArgs,
		PreRunE: func(*cobra.Command, []string) error {
			if request.Timeout < minJoinTimeout || request.Timeout > maxJoinTimeout {
				return fmt.Errorf("%w: --timeout must be 1m to 1h", app.ErrInvalidInput)
			}
			return nil
		},
		RunE: fleetChange(options, &request.FleetOptions, sessionTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
			approve := *request
			approve.FleetOptions = fleet
			return app.ApproveJoin(command.Context(), approve)
		}),
	}
	command.Flags().StringVar(&request.Listen, "listen", fmt.Sprintf(":%d", app.JoinPort), "TCP address to listen on")
	command.Flags().DurationVar(&request.Timeout, "timeout", defaultJoinTimeout, "How long to wait for the joining node (1m to 1h)")
	offlineFlag(command, &request.FleetOptions)
	return command
}

func fleetJoinCommand(options Options) *cobra.Command {
	request := &app.JoinOptions{}
	request.MaxAge = defaultMaxAge * 24 * time.Hour
	return &cobra.Command{
		Use: "join <host[:port]>", Short: "Join the fleet, or update this node's entry in the fleet it pins, through fleet approve on the admin node, with its one-time code", Args: cobra.ExactArgs(1),
		PreRunE: func(_ *cobra.Command, arguments []string) error { return app.CheckJoinAddress(arguments[0]) },
		RunE: fleetChange(options, &request.FleetOptions, sessionTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
			join := *request
			join.FleetOptions, join.Address = fleet, command.Flags().Arg(0)
			return app.JoinFleet(command.Context(), join)
		}),
	}
}

// fleetServeCommand is `fleet serve`: no state change, so no confirmation and
// no terminal; it runs until interrupted.
func fleetServeCommand(options Options) *cobra.Command {
	listen := fmt.Sprintf(":%d", app.ServePort)
	command := &cobra.Command{
		Use: "serve", Short: "Serve the accepted roster over plain HTTP for fleet sync http:// on other nodes, until interrupted", Args: cobra.NoArgs,
		RunE: func(command *cobra.Command, _ []string) error {
			home, err := userHome(options)
			if err != nil {
				return executionError{err}
			}
			return asExecutionError(app.ServeRoster(command.Context(), app.ServeOptions{Home: home, Listen: listen, Output: options.Output, Error: options.Error}))
		},
	}
	command.Flags().StringVar(&listen, "listen", listen, "TCP address to listen on")
	return command
}

func fleetSyncCommand(options Options) *cobra.Command {
	request := &app.SyncOptions{}
	command := &cobra.Command{
		Use: "sync <url>", Short: "Fetch the fleet export files from an https:// or http:// URL and accept a newer verified roster version without a prompt", Args: cobra.ExactArgs(1),
	}
	readMaxAge := maxAgeFlag(command)
	command.PreRunE = func(_ *cobra.Command, arguments []string) (err error) {
		if request.MaxAge, err = readMaxAge(); err != nil {
			return err
		}
		return app.CheckSyncURL(arguments[0])
	}
	command.RunE = fleetChange(options, &request.FleetOptions, noTerminal, func(command *cobra.Command, fleet app.FleetOptions) error {
		sync := *request
		sync.FleetOptions, sync.URL = fleet, command.Flags().Arg(0)
		return app.SyncFleet(command.Context(), sync)
	})
	command.Flags().BoolVar(&request.DryRun, "dry-run", false, "Fetch and verify without saving")
	return command
}
