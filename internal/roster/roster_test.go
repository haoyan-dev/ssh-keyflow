package roster

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"
)

func key(seed byte) string {
	return "ssh-ed25519 " + wire([]byte("ssh-ed25519"), bytes.Repeat([]byte{seed}, 32))
}

func sample() Roster {
	return Roster{Format: Format, Schema: PlainSchema, FleetID: "fleet-" + strings.Repeat("cd", 16), Version: 3, CreatedAt: "2026-11-28T00:00:00Z", LoginAccount: "admin",
		Nodes: []Node{
			{ID: "node-" + strings.Repeat("aa", 16), Name: "server", Roles: []string{RoleClient, RoleRemote}, LoginAccount: "deploy",
				Addresses: []string{"192.0.2.10", "server.lan"}, Port: 2222, ClientKeys: []string{key(1)}, HostKeys: []string{key(2)}},
			{ID: "node-" + strings.Repeat("bb", 16), Name: "laptop", Roles: []string{RoleClient}, ClientKeys: []string{key(3)}},
		}}
}

func TestMarshalParseRoundTrip(t *testing.T) {
	data, err := sample().Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasSuffix(data, []byte("}\n")) || bytes.Contains(data, []byte("\r")) || !bytes.HasPrefix(data, []byte("{\n  \"format\": ")) {
		t.Fatalf("unexpected canonical bytes:\n%s", data)
	}
	parsed, err := Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := parsed.Marshal()
	if !bytes.Equal(again, data) {
		t.Fatal("round trip changed the bytes")
	}
}

func TestParseNeverNormalizes(t *testing.T) {
	data, err := sample().Marshal()
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"crlf":            strings.ReplaceAll(text, "\n", "\r\n"),
		"compact":         compact.String() + "\n",
		"no final lf":     strings.TrimSuffix(text, "\n"),
		"tab indent":      strings.Replace(text, "  ", "\t", 1),
		"duplicate field": strings.Replace(text, `"schema": 1,`, `"schema": 1, "schema": 1,`, 1),
		"uppercase field": strings.Replace(text, `"version"`, `"VERSION"`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(body)); !errors.Is(err, ErrNotCanonical) {
				t.Fatal("expected ErrNotCanonical, got", err)
			}
		})
	}
	for name, body := range map[string]string{
		"unknown field":  strings.Replace(text, `"schema": 1,`, `"schema": 1,`+"\n  \"extra\": 1,", 1),
		"trailing data":  text + "{}\n",
		"string schema":  strings.Replace(text, `"schema": 1`, `"schema": "1"`, 1),
		"other format":   strings.Replace(text, `"ssh-keyflow-roster"`, `"other"`, 1),
		"not an object":  "[]\n",
		"oversized":      text + strings.Repeat(" ", MaxBytes),
		"invalid roster": strings.Replace(text, `"version": 3`, `"version": 0`, 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := Parse([]byte(body)); err == nil {
				t.Fatal("invalid roster accepted")
			}
		})
	}
	if _, err := Parse([]byte(strings.Replace(text, `"schema": 1`, `"schema": 4`, 1))); !errors.Is(err, ErrNewerSchema) {
		t.Fatal("schema 4 should ask for an upgrade, got", err)
	}
}

const publishURL = "https://keys.example/fleet/"

var digest = strings.Repeat("0f", 32)

// chained is sample() as a schema 3 roster with roots.
func chained() Roster {
	roster := sample()
	roster.PublishURL, roster.PreviousSHA256 = publishURL, digest
	return roster.WithRoots([]string{key(9), key(8)}, key(8))
}

func TestSchema3RoundTripsCanonically(t *testing.T) {
	for name, roster := range map[string]Roster{"with roots": chained(), "without roots": chained().WithRoots([]string{key(8)}, key(8))} {
		t.Run(name, func(t *testing.T) {
			if roster.Schema != ChainSchema {
				t.Fatalf("a publish_url needs schema 3: %+v", roster)
			}
			data, err := roster.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"\"version\": 3,\n  \"previous_sha256\": \"" + digest + "\",\n  \"created_at\"",
				"\"login_account\": \"admin\",\n  \"publish_url\": \"" + publishURL + "\",\n  \""} {
				if !bytes.Contains(data, []byte(want)) {
					t.Fatalf("lacks %q:\n%s", want, data)
				}
			}
			parsed, err := Parse(data)
			if err != nil {
				t.Fatal(err)
			}
			again, _ := parsed.Marshal()
			if !bytes.Equal(again, data) || parsed.PublishURL != publishURL || parsed.PreviousSHA256 != digest {
				t.Fatal("round trip changed the roster")
			}
		})
	}
	first := chained()
	first.Version, first.PreviousSHA256 = 1, ""
	if _, err := first.Marshal(); err != nil {
		t.Fatal("version 1 without previous_sha256:", err)
	}
}

func TestSchema3Rules(t *testing.T) {
	for name, change := range map[string]func(*Roster){
		"schema 3 without publish_url":  func(r *Roster) { r.PublishURL = "" },
		"publish_url in schema 2":       func(r *Roster) { r.Schema = RootsSchema },
		"publish_url in schema 1":       func(r *Roster) { *r = r.WithRoots([]string{key(8)}, key(8)); r.Schema = PlainSchema },
		"previous_sha256 in schema 2":   func(r *Roster) { r.PublishURL, r.Schema = "", RootsSchema },
		"previous_sha256 in version 1":  func(r *Roster) { r.Version = 1 },
		"no previous_sha256":            func(r *Roster) { r.PreviousSHA256 = "" },
		"uppercase previous_sha256":     func(r *Roster) { r.PreviousSHA256 = strings.ToUpper(digest) },
		"short previous_sha256":         func(r *Roster) { r.PreviousSHA256 = digest[2:] },
		"http publish_url":              func(r *Roster) { r.PublishURL = "http://keys.example/fleet/" },
		"publish_url without slash":     func(r *Roster) { r.PublishURL = "https://keys.example/fleet" },
		"publish_url without host":      func(r *Roster) { r.PublishURL = "https:///fleet/" },
		"publish_url with user":         func(r *Roster) { r.PublishURL = "https://u@keys.example/fleet/" },
		"publish_url with query":        func(r *Roster) { r.PublishURL = "https://keys.example/fleet/?a" },
		"publish_url with empty query":  func(r *Roster) { r.PublishURL = "https://keys.example/fleet/?" },
		"publish_url with fragment":     func(r *Roster) { r.PublishURL = "https://keys.example/fleet/#a" },
		"publish_url not in URL form":   func(r *Roster) { r.PublishURL = "https://keys.example/a b/" },
		"publish_url with control byte": func(r *Roster) { r.PublishURL = "https://keys.example/\n/" },
		"oversized publish_url":         func(r *Roster) { r.PublishURL = "https://keys.example/" + strings.Repeat("a/", MaxPublishURLBytes) },
		"schema 3 empty roots":          func(r *Roster) { r.Roots = []string{} },
		"schema 3 unsorted roots":       func(r *Roster) { r.Roots = []string{key(9), key(8)} },
	} {
		t.Run(name, func(t *testing.T) {
			broken := chained()
			change(&broken)
			if _, err := broken.Marshal(); err == nil {
				t.Fatal("invalid roster marshalled")
			}
		})
	}
	for _, good := range []string{"https://keys.example/", "https://keys.example:8443/a/b/", "https://keys.example/a%20b/"} {
		if !ValidPublishURL(good) {
			t.Errorf("%q rejected", good)
		}
	}
}

func TestLowestSchema(t *testing.T) {
	plain := sample()
	for name, test := range map[string]struct {
		roster Roster
		want   int
	}{
		"plain":           {plain.WithRoots([]string{key(8)}, key(8)), PlainSchema},
		"roots":           {plain.WithRoots([]string{key(8), key(9)}, key(8)), RootsSchema},
		"publish_url":     {chained().WithRoots([]string{key(8)}, key(8)), ChainSchema},
		"publish + roots": {chained(), ChainSchema},
	} {
		if test.roster.Schema != test.want || test.roster.LowestSchema() != test.want {
			t.Errorf("%s: schema %d, want %d", name, test.roster.Schema, test.want)
		}
	}
}

// A reader of schema 2 at most (v0.14.0) refuses schema 3 with the upgrade
// message, before decoding the new fields.
func TestSchema2ReaderRefusesSchema3(t *testing.T) {
	data, err := chained().Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseCanonical(data, "roster", Format, RootsSchema, ErrNotCanonical, Roster.Marshal); !errors.Is(err, ErrNewerSchema) ||
		err.Error() != "this roster uses a newer schema; upgrade SSH KeyFlow" {
		t.Fatal("expected the upgrade message, got", err)
	}
}

func TestRootsNeedSchema2(t *testing.T) {
	with := sample().WithRoots([]string{key(9), key(8)}, key(8))
	if with.Schema != RootsSchema || with.Roots[0] != key(8) {
		t.Fatalf("WithRoots: %+v", with)
	}
	data, err := with.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("\"login_account\": \"admin\",\n  \"roots\": [\n    \""+key(8))) {
		t.Fatalf("roots are not between login_account and nodes:\n%s", data)
	}
	parsed, err := Parse(data)
	if err != nil || len(parsed.RootSet(key(9))) != 2 {
		t.Fatal(err, parsed.Roots)
	}
	if plain := with.WithRoots([]string{key(8)}, key(8)); plain.Schema != PlainSchema || plain.Roots != nil {
		t.Fatalf("a single signing root should be schema 1: %+v", plain)
	}
	if set := sample().RootSet(key(7)); len(set) != 1 || set[0] != key(7) {
		t.Fatal("schema 1 root set is the signing root", set)
	}
	rsa := "ssh-rsa " + wire([]byte("ssh-rsa"), []byte{1, 0, 1}, bytes.Repeat([]byte{1}, 256))
	many := make([]string, MaxRoots+1)
	for index := range many {
		many[index] = key(byte(index + 20))
	}
	for name, change := range map[string]func(*Roster){
		"schema 1 with roots":    func(r *Roster) { r.Roots = []string{key(8)} },
		"schema 2 without roots": func(r *Roster) { r.Schema = RootsSchema },
		"schema 2 empty roots":   func(r *Roster) { r.Schema, r.Roots = RootsSchema, []string{} },
		"unsorted roots":         func(r *Roster) { r.Schema, r.Roots = RootsSchema, []string{key(9), key(8)} },
		"duplicate roots":        func(r *Roster) { r.Schema, r.Roots = RootsSchema, []string{key(8), key(8)} },
		"root with comment":      func(r *Roster) { r.Schema, r.Roots = RootsSchema, []string{key(8) + " c"} },
		"non-ed25519 root":       func(r *Roster) { r.Schema, r.Roots = RootsSchema, []string{rsa} },
		"too many roots":         func(r *Roster) { r.Schema, r.Roots = RootsSchema, many },
		"schema 0":               func(r *Roster) { r.Schema = 0 },
	} {
		t.Run(name, func(t *testing.T) {
			broken := sample()
			change(&broken)
			if _, err := broken.Marshal(); err == nil {
				t.Fatal("invalid roster marshalled")
			}
		})
	}
}

func TestValidateRules(t *testing.T) {
	for name, change := range map[string]func(*Roster){
		"no nodes":              func(r *Roster) { r.Nodes = nil },
		"version zero":          func(r *Roster) { r.Version = 0 },
		"version too large":     func(r *Roster) { r.Version = MaxVersion + 1 },
		"fractional created_at": func(r *Roster) { r.CreatedAt = "2026-11-28T00:00:00.5Z" },
		"offset created_at":     func(r *Roster) { r.CreatedAt = "2026-11-28T09:00:00+09:00" },
		"bad fleet id":          func(r *Roster) { r.FleetID = "fleet-1" },
		"bad common account":    func(r *Roster) { r.LoginAccount = "a b" },
		"unsorted nodes":        func(r *Roster) { r.Nodes[0], r.Nodes[1] = r.Nodes[1], r.Nodes[0] },
		"duplicate name":        func(r *Roster) { r.Nodes[1].Name = "server" },
		"key on two nodes":      func(r *Roster) { r.Nodes[1].ClientKeys = []string{key(1)} },
		"client and host key":   func(r *Roster) { r.Nodes[0].HostKeys = []string{key(1)} },
		"port 22":               func(r *Roster) { r.Nodes[0].Port = 22 },
		"port too large":        func(r *Roster) { r.Nodes[0].Port = 65536 },
		"login equals common":   func(r *Roster) { r.Nodes[0].LoginAccount = "admin" },
		"roles out of order":    func(r *Roster) { r.Nodes[0].Roles = []string{RoleRemote, RoleClient} },
		"client keys on remote": func(r *Roster) { r.Nodes[0].Roles = []string{RoleRemote} },
		"remote fields on client": func(r *Roster) {
			r.Nodes[1].Addresses = []string{"laptop.lan"}
		},
		"client without keys":  func(r *Roster) { r.Nodes[1].ClientKeys = nil },
		"remote without hosts": func(r *Roster) { r.Nodes[0].HostKeys = nil },
		"unsorted addresses":   func(r *Roster) { r.Nodes[0].Addresses = []string{"server.lan", "192.0.2.10"} },
		"key with comment":     func(r *Roster) { r.Nodes[1].ClientKeys = []string{key(3) + " c"} },
	} {
		t.Run(name, func(t *testing.T) {
			broken := sample()
			change(&broken)
			if _, err := broken.Marshal(); err == nil {
				t.Fatal("invalid roster marshalled")
			}
		})
	}
}

func TestValidSignature(t *testing.T) {
	body := base64.StdEncoding.EncodeToString([]byte("SSHSIG\x00\x00\x00\x01"))
	good := "-----BEGIN SSH SIGNATURE-----\n" + body + "\n-----END SSH SIGNATURE-----\n"
	if !ValidSignature(good) {
		t.Fatal("valid signature rejected")
	}
	for name, text := range map[string]string{
		"crlf":          strings.ReplaceAll(good, "\n", "\r\n"),
		"no final lf":   strings.TrimSuffix(good, "\n"),
		"empty body":    "-----BEGIN SSH SIGNATURE-----\n-----END SSH SIGNATURE-----\n",
		"wrong magic":   strings.Replace(good, body, base64.StdEncoding.EncodeToString([]byte("NOTSIG")), 1),
		"not base64":    strings.Replace(good, body, "!!!!", 1),
		"other armor":   strings.ReplaceAll(good, "SSH SIGNATURE", "PGP SIGNATURE"),
		"trailing text": good + "x\n",
	} {
		if ValidSignature(text) {
			t.Error(name, "accepted")
		}
	}
}

func TestAgeWarning(t *testing.T) {
	roster := sample()
	created, _ := time.Parse(TimeLayout, roster.CreatedAt)
	maxAge := 30 * 24 * time.Hour
	if warning := AgeWarning(roster, maxAge, created.Add(maxAge)); warning != "" {
		t.Fatal("warned at exactly --max-age:", warning)
	}
	if warning := AgeWarning(roster, maxAge, created.Add(31*24*time.Hour)); !strings.Contains(warning, "31 days ago") || !strings.Contains(warning, "--max-age 30 days") || !strings.Contains(warning, "fleet sign") {
		t.Fatal("unexpected stale warning:", warning)
	}
	if warning := AgeWarning(roster, maxAge, created.Add(-FutureSkew)); warning != "" {
		t.Fatal("warned within the clock skew:", warning)
	}
	if warning := AgeWarning(roster, maxAge, created.Add(-FutureSkew-time.Second)); !strings.Contains(warning, "future") {
		t.Fatal("unexpected future warning:", warning)
	}
}

func TestNodeFileRoundTripAndStrictParse(t *testing.T) {
	node := sample().Nodes[0]
	node.LoginAccount = "admin" // may equal the common account; fleet add drops it
	file := NodeFile{Format: NodeFormat, Schema: NodeSchema, Node: node}
	data, err := file.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(data, []byte("{\n  \"format\": \"ssh-keyflow-node\",\n  \"schema\": 1,\n  \"node\": {\n    \"id\": ")) || !bytes.HasSuffix(data, []byte("}\n")) {
		t.Fatalf("unexpected node.json bytes:\n%s", data)
	}
	parsed, err := ParseNodeFile(data)
	if err != nil || parsed.Node.Name != "server" || parsed.Node.LoginAccount != "admin" {
		t.Fatal(parsed, err)
	}
	for name, test := range map[string]struct {
		data []byte
		want error
	}{
		"crlf":          {bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n")), ErrNodeNotCanonical},
		"newer schema":  {bytes.Replace(data, []byte(`"schema": 1`), []byte(`"schema": 2`), 1), ErrNewerSchema},
		"roster format": {bytes.Replace(data, []byte(NodeFormat), []byte(Format), 1), nil},
		"unknown field": {bytes.Replace(data, []byte(`"schema": 1,`), []byte(`"schema": 1, "extra": 1,`), 1), nil},
	} {
		if _, err := ParseNodeFile(test.data); err == nil || test.want != nil && !errors.Is(err, test.want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	shared := node
	shared.HostKeys = shared.ClientKeys
	if _, err := (NodeFile{Format: NodeFormat, Schema: NodeSchema, Node: shared}).Marshal(); err == nil || !strings.Contains(err.Error(), "more than one list") {
		t.Fatal("a key in both lists:", err)
	}
	if _, err := (NodeFile{Format: NodeFormat, Schema: NodeSchema, Node: Node{ID: "node-x", Name: "x", Roles: []string{RoleClient}}}).Marshal(); err == nil {
		t.Fatal("an invalid node marshalled")
	}
}
