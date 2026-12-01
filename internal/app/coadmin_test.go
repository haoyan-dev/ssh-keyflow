package app_test

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"ssh-keyflow/internal/app"
	"ssh-keyflow/internal/roster"
)

func digestOf(text string) string {
	digest := sha256.Sum256([]byte(text))
	return hex.EncodeToString(digest[:])
}

// fleet publish-url set signs schema 3 with previous_sha256; until then the
// admin keeps the lowest schema, as in v0.14.0.
func TestFleetPublishURLSetWritesSchema3(t *testing.T) {
	admin, runner := joinAdmin(t)
	if signed := accepted(t, admin); signed.Schema != roster.PlainSchema || signed.PublishURL != "" || signed.PreviousSHA256 != "" {
		t.Fatalf("version 1 should be schema 1: %+v", signed)
	}
	backup := generateKey(t, "ed25519", "backup-pass-2")
	if out, err := edit(t, app.AddRoot, admin, runner, backup+".pub", true, false); err != nil {
		t.Fatal(err, out)
	}
	if signed := accepted(t, admin); signed.Schema != roster.RootsSchema || signed.PreviousSHA256 != "" {
		t.Fatalf("roots without a publish URL should be schema 2: %+v", signed)
	}

	before := read(t, statePath(admin))
	out, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet", true, true)
	if err != nil || !strings.Contains(out, "Sets the publish URL to https://keys.example/fleet/") || !strings.Contains(out, "upgrade every node first") ||
		!strings.Contains(out, "Dry run: no changes made.") {
		t.Fatal(err, out)
	}
	unchanged(t, admin, before, "a dry run")
	if _, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet/", false, false); err == nil {
		t.Fatal("a declined publish-url set succeeded")
	}
	unchanged(t, admin, before, "a declined publish-url set")

	version2 := digestOf(load(t, admin).Fleet.Accepted.Roster)
	if out, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet", true, false); err != nil || !strings.Contains(out, "Signed and accepted roster version 3") {
		t.Fatal(err, out)
	}
	signed := accepted(t, admin)
	if signed.Schema != roster.ChainSchema || signed.PublishURL != "https://keys.example/fleet/" || signed.PreviousSHA256 != version2 || len(signed.Roots) != 2 {
		t.Fatalf("publish-url set should sign schema 3 chained to version 2: %+v", signed)
	}

	// The same URL again is refused before signing.
	before = read(t, statePath(admin))
	if _, err := edit(t, app.SetPublishURL, admin, runner, "https://keys.example/fleet/", true, false); err == nil || !strings.Contains(err.Error(), "already the publish URL") {
		t.Fatal(err)
	}
	unchanged(t, admin, before, "the same publish URL")

	// A member accepts the schema 3 roster.
	member := tempHome(t)
	if out, err := acceptExport(t, member, exportFleet(t, admin), false); err != nil {
		t.Fatal(err, out)
	}
	if accepted(t, member).PublishURL != "https://keys.example/fleet/" {
		t.Fatal("member did not accept schema 3")
	}

	for _, bad := range []string{"http://keys.example/", "https://keys.example/?a", "https://u@keys.example/", "keys.example/fleet", "https://keys.example/#a"} {
		if err := app.CheckPublishURL(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
