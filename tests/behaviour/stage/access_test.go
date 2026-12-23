package behaviour_test

// How the fakes give each stage's read-only access, and how tests see whose access a stage was
// planned with (design.md, Decision 8). The fake gcloud gives a distinct token for each stage's
// read-only account, the job's own sign-in another token, and refuses every other account. A
// stage was planned with only S's access when its state read named S's account and no other,
// and every tofu call in its directory got S's token and no other token.

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// roStage is one stage as the fakes see it.
type roStage struct {
	n       int    // the stage's number
	tag     string // what tells its token, key and generation apart: 1, or pf
	name    string // 2-project-factory
	short   string // factory
	account string // tackler-project-factory-ro@example-seed.iam.gserviceaccount.com
	token   string // ya29.token-1
	key     string // the stage's key on the valid key ring (…/key-1)
}

func (s roStage) dir() string    { return "tofu/" + s.name }
func (s roStage) plan() string   { return s.dir() + "/plan.tfplan" }
func (s roStage) object() string { return "gs://" + bucket + "/" + s.name + "/default.tfstate" }

// roStages are the stages, in order. Each stage's token, key and state generation are its own
// (key-<i>, or key-pf for 2-project-factory, which came after the others).
var roStages = func() []roStage {
	var out []roStage
	for _, s := range []struct {
		n          int
		short, tag string
	}{{0, "org-setup", "0"}, {2, "project-factory", "pf"}, {2, "github", "2"}, {3, "weave", "weave"}} {
		out = append(out, roStage{
			n:       s.n,
			name:    fmt.Sprintf("%d-%s", s.n, s.short),
			short:   s.short,
			tag:     s.tag,
			account: "tackler-" + s.short + "-ro@" + seed + ".iam.gserviceaccount.com",
			token:   "ya29.token-" + s.tag,
			key:     "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-" + s.tag,
		})
	}
	return out
}()

// stageNamed is the roStage of a stage directory name.
func stageNamed(name string) roStage {
	for _, s := range roStages {
		if s.name == name {
			return s
		}
	}
	panic("no stage " + name)
}

const (
	// jobToken is what the job's own sign-in gives, without acting as any account.
	jobToken = "ya29.job-token"
	// jobIdentity is what gcloud says the job is signed in as: the plan environment, which may
	// act as each read-only account but is none of them.
	jobIdentity = "principal://iam.googleapis.com/projects/123456789/locations/global/workloadIdentityPools/github/subject/repo:tunnel49/tackler:environment:plan"
	refused     = "ERROR: (gcloud.auth.print-access-token) PERMISSION_DENIED: Permission 'iam.serviceAccounts.getAccessToken' denied\n"
)

// impersonate is the argv prefix that mints a token acting as account (design.md, Decision 9).
func impersonate(account string) []string {
	return []string{"auth", "print-access-token", "--impersonate-service-account=" + account}
}

// accessRules answer as the job's Google Cloud sign-in does: each read-only account's token
// when the command acts as it, the job's own token when it doesn't, and a refusal for any other
// account. Stage-specific answers (state reads, tofu) come before these.
func accessRules() []fakecli.Rule {
	var rules []fakecli.Rule
	for _, s := range roStages {
		rules = append(rules, fakecli.Prefix(fakecli.Answer{Stdout: s.token + "\n"}, "gcloud", impersonate(s.account)...))
	}
	return append(rules,
		fakecli.Exact(fakecli.Answer{Stdout: jobToken + "\n"}, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(fakecli.Answer{Stderr: refused, Exit: 1}, "gcloud", "auth", "print-access-token"),
		fakecli.Prefix(fakecli.Answer{Stdout: jobIdentity + "\n"}, "gcloud", "auth", "list"),
	)
}

// refuse makes acting as account fail; empty gives no credential (an empty token) instead.
func refuse(account string, empty bool) fakecli.Rule {
	if empty {
		return fakecli.Prefix(fakecli.Answer{Stdout: "\n"}, "gcloud", impersonate(account)...)
	}
	return fakecli.Prefix(fakecli.Answer{Stderr: refused, Exit: 1}, "gcloud", impersonate(account)...)
}

// allTokens are every token the fakes give.
func allTokens() []string {
	out := []string{jobToken}
	for _, s := range roStages {
		out = append(out, s.token)
	}
	return out
}

// names reports whether any argument of c contains s.
func names(c fakecli.Call, s string) bool {
	for _, a := range c.Args {
		if strings.Contains(a, s) {
			return true
		}
	}
	return false
}

// stateReads are the gcloud calls that read s's state object.
func stateReads(res inproc.Result, s roStage) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "gcloud", "storage") {
		if names(c, s.object()) {
			out = append(out, c)
		}
	}
	return out
}

// tofuIn are the tofu calls made in s's directory.
func tofuIn(res inproc.Result, s roStage) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res, "tofu") {
		if res.Rel(c.Dir) == s.dir() {
			out = append(out, c)
		}
	}
	return out
}

// planned are the stages planned, in order: those OpenTofu planned in their directory, and,
// for a plan made elsewhere (change sealed-untaint: against an untainted copy), the stage whose
// key encrypts it.
func planned(res inproc.Result) []string {
	var out []string
	for _, c := range calls(res, "tofu", "plan") {
		name := strings.TrimPrefix(res.Rel(c.Dir), "tofu/")
		if !slices.ContainsFunc(roStages, func(s roStage) bool { return s.name == name }) {
			enc, _ := c.Getenv("TF_ENCRYPTION")
			for _, s := range roStages {
				if strings.Contains(enc, `"`+s.key+`"`) {
					name = s.name
				}
			}
		}
		out = append(out, name)
	}
	return out
}

func wantPlanned(t *testing.T, res inproc.Result, want ...string) {
	t.Helper()
	got := planned(res)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("stages planned = %q, want %q\ncalls:\n%s\nstderr:\n%s", got, want, callList(res), res.Stderr)
	}
}

// plannedWithOnly checks that s's state was read and its plan made with only s's read-only
// access.
func plannedWithOnly(t *testing.T, res inproc.Result, s roStage) {
	t.Helper()
	reads := stateReads(res, s)
	if len(reads) == 0 {
		t.Errorf("stage %s: its state %s was not read; calls:\n%s", s.name, s.object(), callList(res))
	}
	for _, c := range reads {
		if !names(c, s.account) {
			t.Errorf("stage %s: the state read does not act as %s: %s", s.name, s.account, c.Line())
		}
		for _, o := range roStages {
			if o.name != s.name && names(c, o.account) {
				t.Errorf("stage %s: the state read acts as %s: %s", s.name, o.account, c.Line())
			}
		}
	}
	tofus := tofuIn(res, s)
	if len(tofus) == 0 {
		t.Errorf("stage %s: no tofu call in %s; calls:\n%s", s.name, s.dir(), callList(res))
	}
	for _, c := range tofus {
		if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != s.token {
			t.Errorf("stage %s: %s got access token(s) %q, want only %s's (%q)", s.name, c.Line(), got, s.account, s.token)
		}
		for _, tok := range allTokens() {
			if tok == s.token {
				continue
			}
			for _, kv := range c.Env {
				if strings.Contains(kv, tok) {
					name, _, _ := strings.Cut(kv, "=")
					t.Errorf("stage %s: %s sees another access (%s in %s)", s.name, c.Line(), tok, name)
				}
			}
			if names(c, tok) {
				t.Errorf("stage %s: %s has another access in its arguments", s.name, c.Line())
			}
		}
	}
}

// obtainedAt is the index of the first call that acts as s's read-only account (names it), or -1.
func obtainedAt(res inproc.Result, s roStage) int {
	for i, c := range res.Calls {
		if names(c, s.account) {
			return i
		}
	}
	return -1
}

// notUsed checks that nothing was done for s: no call names its account, its state object, its
// directory or its key (key is its key's full name, "" not to check it), runs in its directory
// or gets its key in its environment.
func notUsed(t *testing.T, res inproc.Result, s roStage, key string) {
	t.Helper()
	for _, c := range res.Calls {
		for _, what := range []string{s.account, s.object(), s.name, s.dir()} {
			if names(c, what) {
				t.Errorf("stage %s is used: %s names %s", s.name, c.Line(), what)
			}
		}
		if rel := res.Rel(c.Dir); rel == s.dir() || strings.HasPrefix(rel, s.dir()+"/") {
			t.Errorf("stage %s is used: %s runs in %s", s.name, c.Line(), rel)
		}
		if key == "" {
			continue
		}
		if names(c, key) {
			t.Errorf("stage %s is used: %s names its key", s.name, c.Line())
		}
		for _, kv := range c.Env {
			if _, v, _ := strings.Cut(kv, "="); strings.Contains(v, key) {
				name, _, _ := strings.Cut(kv, "=")
				t.Errorf("stage %s is used: %s gets its key (in %s)", s.name, c.Line(), name)
			}
		}
	}
}

// readOnlyGcloud are the gcloud commands that only read (none signs in, changes configuration
// or writes in Google Cloud).
var readOnlyGcloud = [][]string{
	{"auth", "print-access-token"},
	{"auth", "list"},
	{"kms", "keys", "list"},
	{"kms", "keys", "versions", "list"},
	{"storage", "objects", "describe"},
	{"storage", "objects", "list"},
	{"storage", "buckets", "list"}, // the seed project's buckets by label (spec stage-plan)
	{"storage", "ls"},
	{"storage", "cat"},
	{"config", "list"},
	{"config", "get"},
	{"config", "get-value"},
}

// onlyReads checks that every gcloud call only reads and that tofu is only initialised, asked
// for a plan or asked to show one.
func onlyReads(t *testing.T, res inproc.Result) {
	t.Helper()
	allowed := map[string][][]string{
		"gcloud": readOnlyGcloud,
		// The stage's state is read with `tofu state pull` for an import block, and the
		// providers' schema for a description (design.md Decisions 2 and 3 of
		// import-declared-state, spec stage-plan "No writing command is called").
		"tofu": {{"init"}, {"plan"}, {"show"}, {"state", "pull"}, {"providers", "schema"}},
		// The checkout's git tree, for the seal (change bind-plan-to-tree).
		"git": {{"rev-parse"}},
	}
	for _, c := range res.Calls {
		// The seeded copy is written only to the scratch copy's own state, never in a stage's
		// directory (stateLeftAsItWas checks its backend is local).
		if c.Is("tofu", "state", "push") && !slices.ContainsFunc(roStages, func(s roStage) bool { return res.Rel(c.Dir) == s.dir() }) {
			continue
		}
		ok := false
		for _, prefix := range allowed[c.Program] {
			ok = ok || c.Is(c.Program, prefix...)
		}
		if !ok {
			t.Errorf("call that may write or change the sign-in: %s", c.Line())
		}
	}
}

// files lists the regular files under dir, relative and slash-separated, sorted.
func files(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("listing %s: %v", dir, err)
	}
	sort.Strings(out)
	return out
}

// scratch are a home and a temporary directory for a run, so that files the command writes
// outside its working directory can be seen.
type scratch struct{ home, tmp string }

func newScratch(t *testing.T) scratch {
	t.Helper()
	return scratch{home: t.TempDir(), tmp: t.TempDir()}
}

func (s scratch) env(env map[string]string) map[string]string {
	out := map[string]string{"HOME": s.home, "TMPDIR": s.tmp}
	for k, v := range env {
		out[k] = v
	}
	return out
}

// noFileWritten checks that the run wrote no file but the saved plans (and the results, which
// live outside the working directory): nothing in its home or temporary directory and nothing
// new in its working directory but tofu/<stage>/plan.tfplan and, from change seal-the-plan on,
// what a run with a stage to apply seals under sealed-plan/ (whose contents seal_test.go
// checks), and, from change manual-steps-issue on, manual-steps.json.
func (s scratch) noFileWritten(t *testing.T, res inproc.Result, before []string) {
	t.Helper()
	for what, dir := range map[string]string{"home": s.home, "temporary directory": s.tmp} {
		if got := files(t, dir); len(got) != 0 {
			t.Errorf("files written in the %s: %q", what, got)
		}
	}
	had := map[string]bool{}
	for _, f := range before {
		had[f] = true
	}
	for _, f := range files(t, res.Dir) {
		if had[f] {
			continue
		}
		if strings.HasPrefix(f, "config/github/apps/") { // the valid run's App files (apps_test.go)
			continue
		}
		if strings.HasSuffix(f, "/state-place.json") { // the valid run's state places (move_test.go)
			continue
		}
		if strings.HasPrefix(f, "tofu/") && strings.HasSuffix(f, "/plan.tfplan") && strings.Count(f, "/") == 2 {
			continue
		}
		if strings.HasPrefix(f, "sealed-plan/") {
			continue
		}
		if f == manualSteps { // the steps the Plan run hands on (manualsteps_test.go)
			continue
		}
		t.Errorf("file written in the working directory: %s", f)
	}
}
