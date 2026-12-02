package cli_test

import (
	"strings"
	"testing"
)

// Refusals print the reason, then the next steps under Next:, on stderr, and
// keep exit 1 without usage text (output-readability ticket 05).
func TestRefusalsPrintNextStepsAndExitOne(test *testing.T) {
	terminal := "\nNext:\n  1. here: rerun it in a real terminal (or with --dry-run, which needs no terminal)\n"
	only := "\nNext:\n  1. here: rerun it in a real terminal\n"
	for _, example := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"node", "set", "--name", "laptop", "--roles", "client", "--key", "known"},
			"this operation requires a real terminal for explicit confirmation" + terminal},
		{[]string{"fleet", "init", "--login-account", "admin"},
			"this operation requires a real terminal for explicit confirmation and the passphrase" + terminal},
		{[]string{"keys", "create", "--name", "direct"}, "this operation requires a real terminal for explicit confirmation" + only},
		{[]string{"keys", "import", "--name", "existing", "--public", "source.pub", "--private", "source"}, "this operation requires a real terminal for explicit confirmation" + only},
		{[]string{"keys", "remove", "--key", "known"}, "this operation requires a real terminal for explicit confirmation" + only},
		{[]string{"resume", "--id", "creation-123"}, "this operation requires a real terminal for explicit confirmation" + only},
		{[]string{"fleet", "join", "admin.lan"}, "this operation requires a real terminal for the one-time code and explicit confirmation" + only},
		{[]string{"fleet", "approve"}, "this operation requires a real terminal for the one-time code and explicit confirmation" + only},
		{[]string{"fleet", "apply"},
			"no accepted roster\nNext:\n  1. to start a fleet, here: ssh-keyflow fleet init --login-account <name>\n  2. or, to join a fleet, on its admin node: ssh-keyflow fleet approve\n  3. then, here: ssh-keyflow fleet join <host[:port]>\n  4. or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>\n  5. then, once this node has accepted a roster, here: ssh-keyflow fleet apply\n"},
		{[]string{"fleet", "serve", "--listen", "127.0.0.1:0"},
			"no accepted roster to serve\nNext:\n  1. to start a fleet, here: ssh-keyflow fleet init --login-account <name>\n  2. or, to join a fleet, on its admin node: ssh-keyflow fleet approve\n  3. then, here: ssh-keyflow fleet join <host[:port]>\n  4. or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>\n"},
		{[]string{"fleet", "sync", "https://keys.invalid/fleet/"},
			"this node pins no fleet\nNext:\n  1. to join a fleet, on its admin node: ssh-keyflow fleet approve\n  2. then, here: ssh-keyflow fleet join <host[:port]>\n  3. or, with a copy of the admin node's ssh-keyflow fleet export --out <dir>, here: ssh-keyflow fleet accept <dir>\n  4. then, once this node has accepted a roster, here: ssh-keyflow fleet sync <url>\n"},
	} {
		test.Run(strings.Join(example.arguments, " "), func(test *testing.T) {
			home := test.TempDir()
			code, output, diagnostics := run(test, home, example.arguments...)
			if code != 1 || output != "" || diagnostics != example.want {
				test.Fatalf("exit=%d stdout=%q stderr=%q\nwant stderr %q", code, output, diagnostics, example.want)
			}
			assertEmptyHome(test, home)
		})
	}
}
