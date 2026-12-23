package behaviour_test

// How the fakes give the key ring's listing (openspec/changes/archive/2026-12-12-plan-finds-keys-by-label,
// design.md Decisions 1 and 4). In a valid run, plan-run or apply, KEYRING names
// projects/example-seed/locations/europe-north1/keyRings/example-ring and the fake gcloud answers
// any `gcloud kms keys list` that has no --filter (Apply's App key lookups of stage 2 have one,
// credentials_test.go) with the ring's keys as a JSON array of {name, labels}: key-0, key-1,
// key-2, key-pf, key-weave labelled tackler-role=state-<stage>, and app-readonly, app-repos, app-labels,
// app-planning labelled tackler-role=app-<role>, each also labelled managed-by=tackler. A test
// gives another ring, or a refusal, as an answer tried before the defaults.

import (
	"encoding/json"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// ringKey is one key on the fake key ring: its short name and its tackler-role label ("" for
// none).
type ringKey struct{ name, role string }

// validRing is the key ring of a valid run (design.md, Decision 1).
func validRing() []ringKey {
	return []ringKey{
		{"key-0", "state-0-org-setup"},
		{"key-1", "state-1-resman"},
		{"key-2", "state-2-github"},
		{"key-pf", "state-2-project-factory"},
		{"key-weave", "state-3-weave"},
		{"app-readonly", "app-readonly"},
		{"app-repos", "app-repos"},
		{"app-labels", "app-labels"},
		{"app-planning", "app-planning"},
	}
}

// ringWithout is the valid ring without the keys labelled tackler-role=<role>.
func ringWithout(role string) []ringKey {
	var out []ringKey
	for _, k := range validRing() {
		if k.role != role {
			out = append(out, k)
		}
	}
	return out
}

// ringJSON is the listing's output: a JSON array of the keys' full names and labels.
func ringJSON(keys []ringKey) string {
	type entry struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	}
	out := []entry{}
	for _, k := range keys {
		labels := map[string]string{"managed-by": "tackler"}
		if k.role != "" {
			labels["tackler-role"] = k.role
		}
		out = append(out, entry{Name: keyPath(k.name), Labels: labels})
	}
	data, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		panic(err)
	}
	return string(data) + "\n"
}

// listing answers the listing of the key ring's keys with keys.
func listing(keys []ringKey) fakecli.Rule {
	return fakecli.Prefix(fakecli.Answer{Stdout: ringJSON(keys)}, "gcloud", "kms", "keys", "list")
}

// listRefused is a listing that fails: the job's sign-in may not list the ring.
var listRefused = fakecli.Prefix(fakecli.Answer{
	Stderr: "ERROR: (gcloud.kms.keys.list) PERMISSION_DENIED: Permission 'cloudkms.cryptoKeys.list' denied on resource '" + keyring + "'\n",
	Exit:   1,
}, "gcloud", "kms", "keys", "list")

// listNotJSON is a listing that prints something other than the expected JSON.
var listNotJSON = fakecli.Prefix(fakecli.Answer{Stdout: "key-1  state-1-resman\n"}, "gcloud", "kms", "keys", "list")

const cantList = "can't list the keys of " + keyring

// ringListings are the calls that list the key ring's keys (not Apply's App key lookups, which
// filter by label).
func ringListings(res inproc.Result) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "gcloud", "kms", "keys", "list") {
		filtered := false
		for _, a := range c.Args {
			filtered = filtered || strings.HasPrefix(a, "--filter")
		}
		if !filtered {
			out = append(out, c)
		}
	}
	return out
}

// isRingListing reports whether c lists the key ring's keys.
func isRingListing(c fakecli.Call) bool {
	if !c.Is("gcloud", "kms", "keys", "list") {
		return false
	}
	for _, a := range c.Args {
		if strings.HasPrefix(a, "--filter") {
			return false
		}
	}
	return true
}

// isBucketListing reports whether c lists the seed project's buckets with their labels, which
// finds a bucket by its tackler-role label (a state place's, iac-outputs').
func isBucketListing(c fakecli.Call) bool {
	return c.Is("gcloud", "storage", "buckets", "list") && slices.Contains(c.Args, "--format=json(name,labels)")
}

// listedAsJob checks that c lists the keys of the valid run's key ring with the job's own
// sign-in: it names the ring, its location and project, and neither acts as an account nor gets
// any access token.
func listedAsJob(t *testing.T, c fakecli.Call) {
	t.Helper()
	for _, part := range []string{"example-ring", "europe-north1", "example-seed"} {
		if !names(c, part) {
			t.Errorf("%s does not name %s of the key ring %s", c.Line(), part, keyring)
		}
	}
	for _, a := range c.Args {
		if strings.Contains(a, "impersonate") || strings.Contains(a, "@") {
			t.Errorf("%s acts as another account (%s)", c.Line(), a)
		}
	}
	for _, kv := range c.Env {
		name, value, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(name, "CLOUDSDK_AUTH_") {
			t.Errorf("%s: its sign-in is changed (%s)", c.Line(), name)
		}
		if strings.Contains(value, ".iam.gserviceaccount.com") {
			t.Errorf("%s: %s names an account", c.Line(), name)
		}
		for _, tok := range append(allTokens(), rwToken) {
			if strings.Contains(value, tok) {
				t.Errorf("%s: %s holds an access token", c.Line(), name)
			}
		}
	}
}

// onlyListedAsJob checks that the key ring was listed exactly once, with the job's own
// sign-in, and returns the index of that call in res.Calls (-1 when not listed once).
func onlyListedAsJob(t *testing.T, res inproc.Result) int {
	t.Helper()
	ls := ringListings(res)
	if len(ls) != 1 {
		t.Errorf("the key ring is listed %d times, want once; calls:\n%s", len(ls), callList(res))
		return -1
	}
	listedAsJob(t, ls[0])
	for i, c := range res.Calls {
		if isRingListing(c) {
			return i
		}
	}
	return -1
}

// entry matches one "key" = "value" (or "key": "value") of an HCL object literal.
var entry = regexp.MustCompile(`"([^"]*)"\s*[=:]\s*"([^"]*)"`)

// hclMap reads an HCL object literal of strings, such as {"a" = "b", "c" = "d"}; ok is false
// when v is not one.
func hclMap(v string) (map[string]string, bool) {
	v = strings.TrimSpace(v)
	if !strings.HasPrefix(v, "{") || !strings.HasSuffix(v, "}") {
		return nil, false
	}
	body := v[1 : len(v)-1]
	out := map[string]string{}
	for _, m := range entry.FindAllStringSubmatch(body, -1) {
		out[m[1]] = m[2]
	}
	rest := strings.NewReplacer(",", "", "\n", "", " ", "", "\t", "").Replace(entry.ReplaceAllString(body, ""))
	return out, rest == ""
}

// Stage 0's key inputs as found on the valid ring (stage-plan, "Stage 0 is given the names of
// its keys").
var (
	wantStateKeys = map[string]string{"0-org-setup": "key-0", "1-resman": "key-1", "2-project-factory": "key-pf", "2-github": "key-2", "3-weave": "key-weave"}
	wantAppKeys   = map[string]string{"readonly": "app-readonly", "repos": "app-repos", "labels": "app-labels", "planning": "app-planning"}
)

// keyInput checks that c gets the input name (TF_VAR_<name>) exactly once, as the map want.
func keyInput(t *testing.T, c fakecli.Call, name string, want map[string]string) {
	t.Helper()
	values := c.Lookup("TF_VAR_" + name)
	if len(values) != 1 {
		t.Errorf("[%s] %s gets TF_VAR_%s %d times (%q), want once", c.Dir, c.Line(), name, len(values), values)
		return
	}
	got, ok := hclMap(values[0])
	if !ok || !sameMap(got, want) {
		t.Errorf("%s gets %s = %s, want %s", c.Line(), name, values[0], showMap(want))
	}
}

// noKeyInputs checks that c gets neither of stage 0's key inputs.
func noKeyInputs(t *testing.T, c fakecli.Call) {
	t.Helper()
	for _, name := range []string{"TF_VAR_state_keys", "TF_VAR_app_keys"} {
		if v := c.Lookup(name); len(v) != 0 {
			t.Errorf("%s gets %s = %q", c.Line(), name, v)
		}
	}
}

func showMap(m map[string]string) string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	var parts []string
	for _, k := range ks {
		parts = append(parts, `"`+k+`" = "`+m[k]+`"`)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// encryptionWith is TF_ENCRYPTION as design.md gives it, with the key named key (a short name).
func encryptionWith(key string) string {
	return strings.Replace(encryption, stateKey, keyPath(key), 1)
}
