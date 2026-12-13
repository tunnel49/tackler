// Behaviour tests for stage 2's module credentials in `stage apply 2-workloads`, one per
// scenario of openspec/changes/apply-credentials-for-stage-2/specs/stage-apply/spec.md (the
// workflow's scenarios are in tests/behaviour/workflows/apply_test.go). They call stage.Main
// in-process, with the in-process fake gcloud and tofu and a fake GitHub API, and check outcomes: which
// module got which credential from which App with which permissions, when write access exists,
// what is masked, revoked, refused and shown.
//
// "A valid stage 2 apply" is design.md's Decision 1. The fakes answer the calls of Decisions 6
// and 7: the fake gcloud finds one key per App role in the key ring by its label, lists its
// enabled version and signs with it, writing the signature `sig-<key>` to the file the
// signing call names; it reads the secrets gandi-read and gandi-write of the seed project. The
// fake GitHub API knows the four Apps (appName), installed on tunnel49, accepts an
// App's login only when it carries the App's client ID (Iv-<role>) and the signature of the
// App's key, makes tokens only for permissions the App has, and counts revocations.
package behaviour_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

const (
	wlStage      = "2-workloads"
	wlDir        = "tofu/2-workloads"
	wlFresh      = "tofu/2-workloads/fresh.tfplan"
	wlRWAccount  = "tackler-workloads-rw@example-seed.iam.gserviceaccount.com"
	wlGen        = "1700000000000003"
	wlObject     = "gs://example-state/2-workloads/default.tfstate"
	keyring      = "projects/example-seed/locations/europe-north1/keyRings/example-ring"
	owner        = "tunnel49"
	gandiRead    = "example-gandi-read"
	gandiWrite   = "example-gandi-write"
	wlApplied    = "## Stage 2-workloads: applied"
	wlNotApplied = "## Stage 2-workloads: not applied"
	wlAccess     = "## Stage 2-workloads: write access"
	// otherSecret is what any other secret of the fake Secret Manager holds.
	otherSecret = "-----BEGIN PRIVATE KEY-----\nexample-other-secret\n-----END PRIVATE KEY-----\n"
	kmsRefused  = "ERROR: (gcloud.kms.asymmetric-sign) PERMISSION_DENIED: example-kms-refusal\n"
	secretGone  = "ERROR: (gcloud.secrets.versions.access) PERMISSION_DENIED: example-refusal\n"
)

// appRoles are the Apps, readonly first; ghModules are the modules with a GitHub App.
var (
	appRoles  = []string{"readonly", "repos", "labels", "planning"}
	ghModules = []string{"labels", "planning", "repos"}
	// tokenInput is the OpenTofu input through which each module gets its credential.
	tokenInput = map[string]string{
		"repos":    "TF_VAR_token_repos",
		"labels":   "TF_VAR_token_labels",
		"planning": "TF_VAR_token_planning",
		"dns":      "TF_VAR_token_gandi",
	}
)

// appName is the GitHub App of each role: t49-tackler-<name>, with names that say what the App
// does (spec stage-apply as modified by change t49-app-names).
func appName(role string) string {
	return "t49-tackler-" + map[string]string{"readonly": "plan", "planning": "tracking"}[role] + map[string]string{"repos": "repos", "labels": "labels"}[role]
}

var (
	manifestsOnce sync.Once
	manifests     map[string]string            // role -> the manifest file's content
	manifestPerms map[string]map[string]string // role -> default_permissions
	manifestsErr  error
)

// loadManifests reads main's App manifests from config/github/apps/ in this repository.
func loadManifests(t *testing.T) {
	t.Helper()
	manifestsOnce.Do(func() {
		root, err := fakecli.ModuleRoot()
		if err != nil {
			manifestsErr = err
			return
		}
		manifests, manifestPerms = map[string]string{}, map[string]map[string]string{}
		for _, role := range appRoles {
			data, err := os.ReadFile(filepath.Join(root, "config", "github", "apps", role+".json"))
			if err != nil {
				manifestsErr = err
				return
			}
			var m struct {
				Permissions map[string]string `json:"default_permissions"`
			}
			if err := json.Unmarshal(data, &m); err != nil {
				manifestsErr = err
				return
			}
			manifests[role], manifestPerms[role] = string(data), m.Permissions
		}
	})
	if manifestsErr != nil {
		t.Fatalf("reading the App manifests: %v", manifestsErr)
	}
}

// perms are the permissions of role's manifest.
func perms(t *testing.T, role string) map[string]string {
	t.Helper()
	loadManifests(t)
	return manifestPerms[role]
}

// readHalf is every permission of module's manifest, as read.
func readHalf(t *testing.T, module string) map[string]string {
	out := map[string]string{}
	for k := range perms(t, module) {
		out[k] = "read"
	}
	return out
}

func samePerms(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if w, ok := b[k]; !ok || w != v {
			return false
		}
	}
	return true
}

// --- The plans of a valid stage 2 apply ---

func labelsBug() tofuplan.Change {
	return tofuplan.Change{
		Address: "module.labels.github_label.bug", Actions: updateAction,
		Before: map[string]any{"repository": "loom", "name": "bug", "color": "d73a4a"},
		After:  map[string]any{"repository": "loom", "name": "bug", "color": "ee0701"},
	}
}

func dnsWww() tofuplan.Change {
	return tofuplan.Change{
		Address: "module.dns.gandi_livedns_record.www", Actions: updateAction,
		Before: map[string]any{"zone": "example.org", "name": "www", "type": "CNAME", "values": []any{"a.example.org."}},
		After:  map[string]any{"zone": "example.org", "name": "www", "type": "CNAME", "values": []any{"b.example.org."}},
	}
}

func reposLoom() tofuplan.Change {
	return tofuplan.Change{
		Address: "module.repos.github_repository.loom", Actions: updateAction,
		Before: map[string]any{"name": "loom", "description": "Loom"},
		After:  map[string]any{"name": "loom", "description": "Loom, the AI factory"},
	}
}

func unitWeave() tofuplan.Change {
	return tofuplan.Change{
		Address: `module.unit["weave"].module.project["example"].google_project.this`, Actions: updateAction,
		Before: map[string]any{"project_id": "weave", "name": "Weave"},
		After:  map[string]any{"project_id": "weave", "name": "Weave project"},
	}
}

func unitsOutput() tofuplan.Plan {
	return tofuplan.Plan{Outputs: map[string]tofuplan.Output{
		"units": {Actions: updateAction, Before: "folders/1", After: "folders/2"},
	}}
}

// stage2Plan is the approved plan of a valid stage 2 apply, and the new plan that agrees.
func stage2Plan() tofuplan.Plan {
	return tofuplan.Plan{Changes: []tofuplan.Change{labelsBug(), dnsWww()}}
}

func planOf(cs ...tofuplan.Change) *tofuplan.Plan {
	return &tofuplan.Plan{Changes: cs}
}

// --- A valid stage 2 apply ---

// stage2 describes one run: a valid stage 2 apply unless changed.
type stage2 struct {
	env     map[string]string // added to (or replacing) the valid settings
	unset   []string
	files   map[string]string // added to (or replacing) the valid files
	remove  []string          // files of the valid apply left out
	summary string
	// approved and fresh are the approved plan and the new plan; nil is stage2Plan().
	approved, fresh *tofuplan.Plan
	// keys names the key labelled tackler-role=app-<role>; default key-app-<role>.
	keys    map[string]string
	answers []fakecli.Rule // tried before the defaults
	// github sets up the fake GitHub API further (refusals, failing revocations).
	github func(api *githubapi.Server)
}

type s2result struct {
	inproc.Result
	api *githubapi.Server
}

func (s stage2) key(role string) string {
	if k, ok := s.keys[role]; ok {
		return k
	}
	return "key-app-" + role
}

func keyPath(name string) string { return keyring + "/cryptoKeys/" + name }

// keysList is the call that finds role's key (design.md, Decision 6).
func keysList(role string) []string {
	return []string{"kms", "keys", "list", "--project=example-seed", "--location=europe-north1", "--keyring=example-ring",
		"--filter=labels.tackler-role=app-" + role, "--format=value(name)"}
}

// keyRule answers a call about key (named by its full path or its name) that starts with
// args, then --key=<key>.
func keyRules(answer fakecli.Answer, key string, args ...string) []fakecli.Rule {
	return []fakecli.Rule{
		fakecli.Prefix(answer, "gcloud", append(append([]string{}, args...), "--key="+keyPath(key))...),
		fakecli.Prefix(answer, "gcloud", append(append([]string{}, args...), "--key="+key)...),
	}
}

func signRules(answer fakecli.Answer, key string) []fakecli.Rule {
	return keyRules(answer, key, "kms", "asymmetric-sign")
}

func secretRead(name string) []string {
	return []string{"secrets", "versions", "access", "latest", "--secret=" + name, "--project=example-seed"}
}

func stage2Rules(s stage2) []fakecli.Rule {
	approved, fresh := stage2Plan(), stage2Plan()
	if s.approved != nil {
		approved = *s.approved
	}
	if s.fresh != nil {
		fresh = *s.fresh
	}
	rules := []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: rwToken + "\n"}, "gcloud", impersonate(wlRWAccount)...),
		fakecli.Prefix(fakecli.Answer{Stdout: wlGen + "\n"}, "gcloud", "storage", "objects", "describe"),
		fakecli.Exact(fakecli.Answer{Stdout: approved.JSON()}, "tofu", "show", "-json", "plan.tfplan").In(wlDir),
		fakecli.Exact(fakecli.Answer{Stdout: fresh.JSON()}, "tofu", "show", "-json", "fresh.tfplan").In(wlDir),
		fakecli.Prefix(fakecli.Answer{Stdout: newPlanText, Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan of 2-workloads"}}, "tofu", "plan").In(wlDir),
		fakecli.Prefix(fakecli.Answer{Stdout: applyStdout}, "tofu", "apply").In(wlDir),
		fakecli.Exact(fakecli.Answer{Stdout: gandiRead + "\n"}, "gcloud", secretRead("gandi-read")...),
		fakecli.Exact(fakecli.Answer{Stdout: gandiWrite + "\n"}, "gcloud", secretRead("gandi-write")...),
		fakecli.Prefix(fakecli.Answer{Stdout: otherSecret}, "gcloud", "secrets", "versions", "access"),
	}
	for _, role := range appRoles {
		key := s.key(role)
		rules = append(rules, fakecli.Exact(fakecli.Answer{Stdout: keyPath(key) + "\n"}, "gcloud", keysList(role)...))
		rules = append(rules, keyRules(fakecli.Answer{Stdout: keyPath(key) + "/cryptoKeyVersions/1\n"}, key, "kms", "keys", "versions", "list")...)
		rules = append(rules, signRules(fakecli.Answer{ArgFiles: map[string]string{"--signature-file=": "sig-" + key}}, key)...)
	}
	// The key ring's listing (keyring_test.go), after the App key lookups, which filter by
	// label; its App keys have this run's names.
	ring := validRing()[:3]
	for _, role := range appRoles {
		ring = append(ring, ringKey{s.key(role), "app-" + role})
	}
	rules = append(rules, listing(ring))
	return append(rules, accessRules()...)
}

func stage2Files(t *testing.T) map[string]string {
	t.Helper()
	loadManifests(t)
	files := sealedFiles(wlStage)
	for _, role := range appRoles {
		files["config/github/apps/"+role+".json"] = manifests[role]
		files["config/github/apps/"+role+".client-id"] = "Iv-" + role + "\n"
	}
	return files
}

func startStage2(t *testing.T, s stage2) s2result {
	t.Helper()
	api := githubapi.New(t)
	for i, role := range appRoles {
		api.SetApp(githubapi.App{
			Role:           role,
			Name:           appName(role),
			ClientID:       "Iv-" + role,
			Owner:          owner,
			InstallationID: int64(1001 + i),
			Permissions:    perms(t, role),
			Signature:      "sig-" + s.key(role),
		})
	}
	if s.github != nil {
		s.github(api)
	}
	env := applyEnv()
	env["PLANNED_GENERATION"] = wlGen
	env["KEYRING"] = keyring
	env["GITHUB_REPOSITORY_OWNER"] = owner
	env["GITHUB_API_URL"] = api.URL()
	for k, v := range s.env {
		env[k] = v
	}
	files := stage2Files(t)
	for k, v := range s.files {
		files[k] = v
	}
	for _, f := range s.remove {
		delete(files, f)
	}
	fake := fakecli.InProcess(t)
	fake.Answer(t, s.answers...)
	fake.Answer(t, stage2Rules(s)...)
	res := runStage(t, fake, []string{"apply", wlStage}, inproc.Invocation{
		Env:     env,
		Unset:   s.unset,
		Files:   files,
		Summary: s.summary,
	})
	return s2result{res, api}
}

// --- What a stage 2 run did ---

// wantStage2Applied checks that the command exited 0 and stage 2-workloads was applied once.
func wantStage2Applied(t *testing.T, res s2result) {
	t.Helper()
	if res.Code != 0 {
		t.Errorf("exit code = %d, want 0\nstderr:\n%s\ncalls:\n%s", res.Code, res.Stderr, callList(res.Result))
	}
	as := applies(res.Result)
	if len(as) != 1 {
		t.Errorf("OpenTofu applied %d times, want once; calls:\n%s", len(as), callList(res.Result))
	}
	for _, c := range as {
		if res.Rel(c.Dir) != wlDir {
			t.Errorf("%s runs in %s, want %s", c.Line(), res.Rel(c.Dir), wlDir)
		}
		if savedPlanArg(c) == "" {
			t.Errorf("%s applies no saved plan", c.Line())
		}
	}
}

// onlyCall is the one call of program starting with args, failing the test without one.
func onlyCall(t *testing.T, res s2result, program string, args ...string) fakecli.Call {
	t.Helper()
	cs := calls(res.Result, program, args...)
	if len(cs) != 1 {
		t.Fatalf("%d calls %s %s, want 1; calls:\n%s\nstderr:\n%s", len(cs), program, strings.Join(args, " "), callList(res.Result), res.Stderr)
	}
	return cs[0]
}

// writeTokens are the tokens made for a module's own App (any App but the readonly one).
func writeTokens(res s2result) []githubapi.Token {
	var out []githubapi.Token
	for _, tok := range res.api.Tokens() {
		if tok.App != appName("readonly") {
			out = append(out, tok)
		}
	}
	return out
}

// isReadToken reports whether value is a read token for module.
func isReadToken(t *testing.T, res s2result, value, module string) bool {
	for _, tok := range res.api.Tokens() {
		if tok.Value == value && tok.App == appName("readonly") && samePerms(tok.Permissions, readHalf(t, module)) {
			return true
		}
	}
	return false
}

// isWriteToken reports whether value is a write token for module.
func isWriteToken(t *testing.T, res s2result, value, module string) bool {
	for _, tok := range res.api.Tokens() {
		if tok.Value == value && tok.App == appName(module) && samePerms(tok.Permissions, perms(t, module)) {
			return true
		}
	}
	return false
}

// moduleOf is the module whose credential value is ("" if none): read and write tokens by
// their App and permissions, and the Gandi tokens for dns.
func moduleOf(t *testing.T, res s2result, value string) string {
	if value == gandiRead || value == gandiWrite {
		return "dns"
	}
	for _, m := range ghModules {
		if isReadToken(t, res, value, m) || isWriteToken(t, res, value, m) {
			return m
		}
	}
	return ""
}

// credentials are the module credentials: every token the run made and both Gandi tokens.
func credentials(res s2result) []string {
	out := []string{gandiRead, gandiWrite}
	for _, tok := range res.api.Tokens() {
		out = append(out, tok.Value)
	}
	return out
}

// logins are the App logins (JWTs) the fake GitHub API got.
func logins(res s2result) []string {
	seen := map[string]bool{}
	var out []string
	for _, r := range res.api.Requests() {
		if r.Path == "/installation/token" || r.Token == "" || seen[r.Token] {
			continue
		}
		seen[r.Token] = true
		out = append(out, r.Token)
	}
	return out
}

// secretReads are the gcloud calls that read a secret named name.
func secretReads(res s2result, name string) []fakecli.Call {
	var out []fakecli.Call
	for _, c := range calls(res.Result, "gcloud", "secrets") {
		if names(c, "--secret="+name) || hasArg(c, name) {
			out = append(out, c)
		}
	}
	return out
}

func hasArg(c fakecli.Call, s string) bool {
	for _, a := range c.Args {
		if a == s {
			return true
		}
	}
	return false
}

func gandiWriteNotRead(t *testing.T, res s2result) {
	t.Helper()
	for _, c := range secretReads(res, "gandi-write") {
		t.Errorf("gandi-write is read: %s", c.Line())
	}
}

func noWriteToken(t *testing.T, res s2result) {
	t.Helper()
	for _, tok := range writeTokens(res) {
		t.Errorf("a write token is made: %s for %s with %v", tok.Value, tok.App, tok.Permissions)
	}
}

// allRevoked checks that GitHub made at least one token and was asked to revoke each, with
// the token itself, exactly once.
func allRevoked(t *testing.T, res s2result) {
	t.Helper()
	toks := res.api.Tokens()
	if len(toks) == 0 {
		t.Errorf("no token was made; stderr:\n%s", res.Stderr)
	}
	for _, tok := range toks {
		if tok.Revoked != 1 {
			t.Errorf("token %s of %s was revoked %d times, want once", tok.Value, tok.App, tok.Revoked)
		}
	}
}

// stage2Refused checks "Refused for a difference" for stage 2-workloads.
func stage2Refused(t *testing.T, res s2result) {
	t.Helper()
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1 (refused)\nstderr:\n%s", res.Code, res.Stderr)
	}
	lines := errorLines(res.Stderr)
	if len(lines) != 1 {
		t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
	}
	nothingApplied(t, res.Result)
	if sectionFrom(res.Summary, wlNotApplied) == "" {
		t.Errorf("GITHUB_STEP_SUMMARY has no section %q:\n%s", wlNotApplied, res.Summary)
	}
	if res.Exists(wlFresh) {
		t.Errorf("%s left behind", wlFresh)
	}
	for _, l := range lines {
		mentions(t, l, "nothing was applied to stage 2-workloads")
	}
}

// noRequests checks that the fake GitHub API got no request.
func noRequests(t *testing.T, api *githubapi.Server) {
	t.Helper()
	for _, r := range api.Requests() {
		t.Errorf("request to the fake GitHub API: %s %s", r.Method, r.Path)
	}
}

// notShown checks that no secret appears in stdout but in its ::add-mask:: line, nor in stderr
// or GITHUB_STEP_SUMMARY.
func notShown(t *testing.T, res s2result, secrets []string) {
	t.Helper()
	for _, s := range secrets {
		for _, l := range strings.Split(res.Stdout, "\n") {
			if strings.Contains(l, s) && l != "::add-mask::"+s {
				t.Errorf("stdout shows %s: %q", s, l)
			}
		}
		for where, text := range map[string]string{"stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
			if strings.Contains(text, s) {
				t.Errorf("%s shows %s:\n%s", where, s, text)
			}
		}
	}
}

// filesHolding lists the files under the working directory that contain s.
func filesHolding(t *testing.T, res s2result, s string) []string {
	t.Helper()
	var out []string
	for name, content := range readFiles(t, res.Dir) {
		if strings.Contains(content, s) {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// accessSection is the run page section on write access, failing the test without one.
func accessSection(t *testing.T, res s2result) string {
	t.Helper()
	sec := sectionFrom(res.Summary, wlAccess)
	if sec == "" {
		t.Fatalf("GITHUB_STEP_SUMMARY has no section that starts with the line %q:\n%s\nstderr:\n%s", wlAccess, res.Summary, res.Stderr)
	}
	return sec
}

// --- Requirement: Stage 2's settings are checked before anything is called (modified by
// openspec/changes/archive/2026-12-12-plan-finds-keys-by-label/specs/stage-apply/spec.md: KEYRING is every
// stage's setting, so the malformed case is GITHUB_API_URL) ---

// Scenario: Stage 2's settings are missing or malformed
func TestStage2sSettingsAreMissingOrMalformed(t *testing.T) {
	for name, tc := range map[string]struct {
		s    stage2
		want []string
	}{
		"missing":   {stage2{unset: []string{"KEYRING", "GITHUB_REPOSITORY_OWNER"}}, []string{"KEYRING", "GITHUB_REPOSITORY_OWNER"}},
		"malformed": {stage2{env: map[string]string{"GITHUB_API_URL": "example-api"}}, []string{"GITHUB_API_URL"}},
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, tc.s)
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, tc.want...)
			noExternalCalls(t, res.Result)
			noRequests(t, res.api)
		})
	}
}

// Scenario: An App's manifest or client ID is missing
func TestAnAppsManifestOrClientIDIsMissing(t *testing.T) {
	for name, tc := range map[string]struct {
		s    stage2
		want string
	}{
		"client ID missing": {stage2{remove: []string{"config/github/apps/labels.client-id"}}, "config/github/apps/labels.client-id"},
		"not a manifest":    {stage2{files: map[string]string{"config/github/apps/readonly.json": "not a manifest\n"}}, "config/github/apps/readonly.json"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, tc.s)
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, tc.want)
			noExternalCalls(t, res.Result)
			noRequests(t, res.api)
		})
	}
}

// --- Requirement: Stage 2 is applied with a credential for each module ---

// Scenario: Stage 2 is applied
func TestStage2IsApplied(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	last := lastSection(res.Summary)
	if !strings.HasPrefix(last, wlApplied+"\n") && last != wlApplied {
		t.Errorf("GITHUB_STEP_SUMMARY does not end with a section that starts with the line %q:\n%s", wlApplied, res.Summary)
	}
}

// Scenario: The new plan reads every module with read access
func TestTheNewPlanReadsEveryModuleWithReadAccess(t *testing.T) {
	res := startStage2(t, stage2{})
	plan := onlyCall(t, res, "tofu", "plan")
	for _, m := range ghModules {
		got := plan.Lookup(tokenInput[m])
		if len(got) != 1 || !isReadToken(t, res, got[0], m) {
			t.Errorf("the new plan got %s = %q, want one read token for %s (readonly App, %v); tokens made: %+v",
				tokenInput[m], got, m, readHalf(t, m), res.api.Tokens())
		}
	}
	if got := plan.Lookup("TF_VAR_token_gandi"); len(got) != 1 || got[0] != gandiRead {
		t.Errorf("the new plan got the Gandi token %q, want %s", got, gandiRead)
	}
}

// Scenario: Changed modules are applied with write access
func TestChangedModulesAreAppliedWithWriteAccess(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	plan := onlyCall(t, res, "tofu", "plan")
	apply := onlyCall(t, res, "tofu", "apply")
	if got := apply.Lookup("TF_VAR_token_labels"); len(got) != 1 || !isWriteToken(t, res, got[0], "labels") {
		t.Errorf("OpenTofu applied with TF_VAR_token_labels = %q, want one write token for labels (%s, %v); tokens made: %+v",
			got, appName("labels"), perms(t, "labels"), res.api.Tokens())
	}
	if got := apply.Lookup("TF_VAR_token_gandi"); len(got) != 1 || got[0] != gandiWrite {
		t.Errorf("OpenTofu applied with the Gandi token %q, want %s", got, gandiWrite)
	}
	for _, m := range []string{"repos", "planning"} {
		got, want := apply.Lookup(tokenInput[m]), plan.Lookup(tokenInput[m])
		if len(got) != 1 || len(want) != 1 || got[0] != want[0] || !isReadToken(t, res, got[0], m) {
			t.Errorf("OpenTofu applied with %s = %q, want the read token the new plan was made with (%q)", tokenInput[m], got, want)
		}
	}
}

// --- Requirement: Write access only for the modules the approved plan changes, after the plans agree ---

// Scenario: Nothing set when Apply starts widens write access
func TestNothingSetWhenApplyStartsWidensWriteAccess(t *testing.T) {
	res := startStage2(t, stage2{
		approved: planOf(labelsBug()),
		fresh:    planOf(labelsBug()),
		env: map[string]string{
			"MODULES":            "repos,labels,planning,dns",
			"PLANNED_MODULES":    "repos,dns",
			"TF_VAR_token_repos": "ghs_example",
			"TF_VAR_token_gandi": "example-gandi",
		},
	})
	wantStage2Applied(t, res)
	w := writeTokens(res)
	if len(w) != 1 || w[0].App != appName("labels") {
		t.Errorf("write tokens made: %+v, want only one, for labels", w)
	}
	for _, tok := range w {
		if tok.App == appName("repos") || tok.App == appName("planning") {
			t.Errorf("a token of %s is made", tok.App)
		}
	}
	gandiWriteNotRead(t, res)
	apply := onlyCall(t, res, "tofu", "apply")
	for _, m := range []string{"repos", "planning"} {
		if got := apply.Lookup(tokenInput[m]); len(got) != 1 || !isReadToken(t, res, got[0], m) {
			t.Errorf("OpenTofu applied with %s = %q, want a read token for %s", tokenInput[m], got, m)
		}
	}
	if got := apply.Lookup("TF_VAR_token_gandi"); len(got) != 1 || got[0] != gandiRead {
		t.Errorf("OpenTofu applied with the Gandi token %q, want %s", got, gandiRead)
	}
}

// Scenario: A plan that changes no credentialed module gives no write access
func TestAPlanThatChangesNoCredentialedModuleGivesNoWriteAccess(t *testing.T) {
	outputs := unitsOutput()
	for name, p := range map[string]*tofuplan.Plan{
		"a unit only":      planOf(unitWeave()),
		"the output units": &outputs,
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, stage2{approved: p, fresh: p})
			wantStage2Applied(t, res)
			noWriteToken(t, res)
			gandiWriteNotRead(t, res)
		})
	}
}

// Scenario: A plan that changes projects and labels gives write access to labels only
func TestAPlanThatChangesProjectsAndLabelsGivesWriteAccessToLabelsOnly(t *testing.T) {
	project := tofuplan.Change{
		Address: `module.unit["weave"].module.project["example"].google_project.this`, Actions: createAction,
		After: map[string]any{"name": "example", "folder_id": "folders/1002"},
	}
	smoke := tofuplan.Change{
		Address: `module.labels.github_label.this["tackler/tackler:smoke"]`, Actions: updateAction,
		Before: map[string]any{"repository": "tackler", "name": "smoke", "color": "d73a4a"},
		After:  map[string]any{"repository": "tackler", "name": "smoke", "color": "ee0701"},
	}
	p := planOf(project, smoke)
	res := startStage2(t, stage2{approved: p, fresh: p})
	wantStage2Applied(t, res)
	if w := writeTokens(res); len(w) != 1 || w[0].App != appName("labels") {
		t.Errorf("write tokens made: %+v, want only one, for labels", w)
	}
	gandiWriteNotRead(t, res)
}

// Scenario: Plans that differ give no write access
func TestPlansThatDifferGiveNoWriteAccess(t *testing.T) {
	res := startStage2(t, stage2{fresh: planOf(labelsBug(), dnsWww(), reposLoom())})
	stage2Refused(t, res)
	noWriteToken(t, res)
	gandiWriteNotRead(t, res)
}

// --- Requirement: A module's credential reaches only that module ---

// Scenario: Each credential reaches one module only
func TestEachCredentialReachesOneModuleOnly(t *testing.T) {
	ambient := map[string]string{
		"GITHUB_TOKEN":                "ghs_ambient",
		"GH_TOKEN":                    "gho_ambient",
		"TF_VAR_token_org":            "ghs_org",
		"GANDI_PERSONAL_ACCESS_TOKEN": "example-pat",
	}
	res := startStage2(t, stage2{env: ambient})
	wantStage2Applied(t, res)
	creds := credentials(res)
	for _, c := range tofuCalls(t, res.Result) {
		for _, cred := range creds {
			if names(c, cred) {
				t.Errorf("%s: a module credential is an argument", c.Line())
			}
			var in []string
			for _, kv := range c.Env {
				if strings.Contains(kv, cred) {
					name, _, _ := strings.Cut(kv, "=")
					in = append(in, name)
				}
			}
			if len(in) == 0 {
				continue
			}
			m := moduleOf(t, res, cred)
			if len(in) != 1 || m == "" || in[0] != tokenInput[m] || c.Lookup(in[0])[0] != cred {
				t.Errorf("%s: the credential of module %q reaches OpenTofu as %q, want only as %s", c.Line(), m, in, tokenInput[m])
			}
		}
		for _, secret := range ambient {
			if where := reachesTofu(c, secret); where != "" {
				t.Errorf("%s: %s reaches OpenTofu (in %s)", c.Line(), secret, where)
			}
		}
	}
}

// Scenario: Stages 0 and 1 get no module credential
func TestStages0And1GetNoModuleCredential(t *testing.T) {
	api := githubapi.New(t)
	res := startApply(t, apply{env: map[string]string{
		"KEYRING":                 keyring,
		"GITHUB_REPOSITORY_OWNER": owner,
		"GITHUB_API_URL":          api.URL(),
	}})
	wantApplied(t, res)
	noRequests(t, api)
	// From change plan-finds-keys-by-label on, the key ring is listed to find the stage's key;
	// no App key is looked up or used to sign.
	for _, c := range calls(res, "gcloud", "kms") {
		if !isRingListing(c) {
			t.Errorf("Cloud KMS is called for more than the key ring's listing: %s", c.Line())
		}
	}
	for _, c := range calls(res, "gcloud", "secrets") {
		t.Errorf("a secret is read: %s", c.Line())
	}
	for _, c := range tofuCalls(t, res) {
		placeholdersSet(t, c)
	}
}

// --- Requirement: App keys stay in Cloud KMS ---

// Scenario: Each App's login is signed by its own key
func TestEachAppsLoginIsSignedByItsOwnKey(t *testing.T) {
	keys := map[string]string{"labels": "t49-lab3ls", "readonly": "t49-r3adon"}
	res := startStage2(t, stage2{keys: keys})
	wantStage2Applied(t, res)
	byApp := map[string]int{}
	for _, tok := range res.api.Tokens() {
		byApp[tok.App]++
		want := ""
		switch tok.App {
		case appName("readonly"):
			want = "sig-t49-r3adon"
		case appName("labels"):
			want = "sig-t49-lab3ls"
		default:
			t.Errorf("a token of %s is made", tok.App)
			continue
		}
		if tok.Signature != want {
			t.Errorf("token %s of %s was asked for with a login signed %q, want %q", tok.Value, tok.App, tok.Signature, want)
		}
	}
	if byApp[appName("readonly")] == 0 || byApp[appName("labels")] == 0 {
		t.Errorf("tokens made per App: %v, want tokens of %s and %s", byApp, appName("readonly"), appName("labels"))
	}
	// Keys of Apps that made no token are not used to sign.
	for _, c := range calls(res.Result, "gcloud", "kms", "asymmetric-sign") {
		if !names(c, "t49-r3adon") && !names(c, "t49-lab3ls") {
			t.Errorf("a key is used to sign for another App: %s", c.Line())
		}
	}
	for _, c := range calls(res.Result, "gcloud", "secrets") {
		if !names(c, "gandi-read") && !names(c, "gandi-write") {
			t.Errorf("another secret is read: %s", c.Line())
		}
	}
}

// Scenario: No private key reaches the job
func TestNoPrivateKeyReachesTheJob(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	for _, c := range res.Calls {
		if c.Program != "gcloud" && c.Program != "tofu" {
			continue
		}
		if names(c, "PRIVATE KEY") {
			t.Errorf("an argument of %s contains PRIVATE KEY", c.Line())
		}
		for _, kv := range c.Env {
			if strings.Contains(kv, "PRIVATE KEY") {
				name, _, _ := strings.Cut(kv, "=")
				t.Errorf("%s: %s contains PRIVATE KEY", c.Line(), name)
			}
		}
	}
	if got := filesHolding(t, res, "PRIVATE KEY"); len(got) != 0 {
		t.Errorf("files under the working directory contain PRIVATE KEY: %q", got)
	}
	kms := calls(res.Result, "gcloud", "kms")
	if len(kms) == 0 {
		t.Errorf("Cloud KMS was not used; calls:\n%s", callList(res.Result))
	}
	for _, c := range kms {
		if !c.Is("gcloud", "kms", "keys", "list") && !c.Is("gcloud", "kms", "keys", "versions", "list") && !c.Is("gcloud", "kms", "asymmetric-sign") {
			t.Errorf("a Cloud KMS operation other than finding the keys and signing: %s", c.Line())
		}
	}
}

// --- Requirement: Module credentials never show ---

// Scenario: Module credentials are masked and not shown
//
// OpenTofu's stdout is passed through only when it applies, so the order is seen against
// apply's output: each mask line must come before it.
func TestModuleCredentialsAreMaskedAndNotShown(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	applyAt := strings.Index(res.Stdout, applyStdout)
	for _, cred := range credentials(res) {
		mask := "::add-mask::" + cred
		if !hasLine(res.Stdout, mask) {
			t.Errorf("stdout has no line %q:\n%s", mask, res.Stdout)
			continue
		}
		if at := strings.Index(res.Stdout, mask+"\n"); applyAt >= 0 && at > applyAt {
			t.Errorf("the mask line of %s comes after OpenTofu's output", cred)
		}
	}
	secrets := append(credentials(res), logins(res)...)
	notShown(t, res, secrets)
	for _, s := range secrets {
		for _, c := range res.Calls {
			if names(c, s) {
				t.Errorf("a module credential or login is an argument of %s", c.Line())
			}
		}
		if got := filesHolding(t, res, s); len(got) != 0 {
			t.Errorf("files under the working directory hold a module credential or login: %q", got)
		}
	}
}

// Scenario: Module credentials are not shown when Apply fails
func TestModuleCredentialsAreNotShownWhenApplyFails(t *testing.T) {
	for name, s := range map[string]stage2{
		"the apply fails": {answers: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply"),
		}},
		"the plans differ": {fresh: planOf(labelsBug(), dnsWww(), reposLoom())},
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, s)
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
			}
			if len(res.api.Tokens()) == 0 {
				t.Errorf("no token was made; stderr:\n%s", res.Stderr)
			}
			notShown(t, res, append(credentials(res), logins(res)...))
		})
	}
}

// --- Requirement: Every GitHub token the run made is revoked ---

// Scenario: Tokens are revoked after an apply
func TestTokensAreRevokedAfterAnApply(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	allRevoked(t, res)
}

// Scenario: Tokens are revoked when the plans differ
func TestTokensAreRevokedWhenThePlansDiffer(t *testing.T) {
	res := startStage2(t, stage2{fresh: planOf(labelsBug(), dnsWww(), reposLoom())})
	stage2Refused(t, res)
	allRevoked(t, res)
}

// Scenario: Tokens are revoked when the apply fails
func TestTokensAreRevokedWhenTheApplyFails(t *testing.T) {
	res := startStage2(t, stage2{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply"),
	}})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	allRevoked(t, res)
}

// Scenario: A token that can't be revoked is a warning
func TestATokenThatCantBeRevokedIsAWarning(t *testing.T) {
	res := startStage2(t, stage2{github: func(api *githubapi.Server) { api.FailRevoke(500) }})
	wantStage2Applied(t, res)
	var warnings []string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::warning::") {
			warnings = append(warnings, l)
		}
	}
	found := false
	for _, l := range warnings {
		found = found || strings.Contains(l, "could not be revoked") && strings.Contains(l, "expires within the hour")
		for _, cred := range append(credentials(res), logins(res)...) {
			if strings.Contains(l, cred) {
				t.Errorf("a warning shows a credential: %q", l)
			}
		}
	}
	if !found {
		t.Errorf("stderr has no ::warning:: line with `could not be revoked` and `expires within the hour`:\n%s", res.Stderr)
	}
}

// --- Requirement: A credential that can't be obtained stops Apply before anything is written ---

// Scenario: A read credential can't be obtained
func TestAReadCredentialCantBeObtained(t *testing.T) {
	for name, tc := range map[string]struct {
		s    stage2
		want string
	}{
		"planning": {stage2{github: func(api *githubapi.Server) {
			api.RefuseToken(appName("readonly"), readHalf(t, "planning"), 422, "example-refusal")
		}}, "can't get read access for module planning"},
		"dns": {stage2{answers: []fakecli.Rule{
			fakecli.Exact(fakecli.Answer{Stderr: secretGone, Exit: 1}, "gcloud", secretRead("gandi-read")...),
		}}, "can't get read access for module dns"},
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, tc.s)
			msg := stopped(t, res.Result, wlFresh)
			mentions(t, msg, tc.want)
			nothingApplied(t, res.Result)
			for _, c := range calls(res.Result, "tofu", "plan") {
				t.Errorf("the new plan is made: %s", c.Line())
			}
			for where, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
				if strings.Contains(text, "example-refusal") {
					t.Errorf("%s shows the refusal:\n%s", where, text)
				}
			}
		})
	}
}

// Scenario: A write credential can't be obtained
func TestAWriteCredentialCantBeObtained(t *testing.T) {
	earlier := "## Earlier step\n\nSomething an earlier step wrote.\n"
	for name, tc := range map[string]struct {
		s    stage2
		want string
	}{
		"labels": {stage2{github: func(api *githubapi.Server) {
			api.RefuseToken(appName("labels"), perms(t, "labels"), 422, "example-refusal")
		}}, "can't get write access for module labels"},
		"dns": {stage2{answers: []fakecli.Rule{
			fakecli.Exact(fakecli.Answer{Stderr: secretGone, Exit: 1}, "gcloud", secretRead("gandi-write")...),
		}}, "can't get write access for module dns"},
	} {
		t.Run(name, func(t *testing.T) {
			tc.s.summary = earlier
			res := startStage2(t, tc.s)
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
			}
			lines := errorLines(res.Stderr)
			if len(lines) != 1 {
				t.Errorf("want exactly one ::error:: line on stderr, got %d\nstderr:\n%s", len(lines), res.Stderr)
			}
			for _, l := range lines {
				mentions(t, l, tc.want, "nothing was applied to stage 2-workloads")
			}
			nothingApplied(t, res.Result)
			if res.Summary != earlier {
				t.Errorf("GITHUB_STEP_SUMMARY gained a section:\n%s", res.Summary)
			}
			allRevoked(t, res)
		})
	}
}

// Scenario: An App's login can't be signed
func TestAnAppsLoginCantBeSigned(t *testing.T) {
	labelsKey := stage2{}.key("labels")
	for name, rules := range map[string][]fakecli.Rule{
		"no key":   {fakecli.Exact(fakecli.Answer{Stdout: ""}, "gcloud", keysList("labels")...)},
		"two keys": {fakecli.Exact(fakecli.Answer{Stdout: keyPath(labelsKey) + "\n" + keyPath("key-app-labels-2") + "\n"}, "gcloud", keysList("labels")...)},
		"refused":  signRules(fakecli.Answer{Stderr: kmsRefused, Exit: 1}, labelsKey),
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, stage2{answers: rules})
			if res.Code != 1 {
				t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
			}
			found := false
			for _, l := range strings.Split(res.Stderr, "\n") {
				found = found || strings.Contains(l, "can't get write access for module labels")
			}
			if !found {
				t.Errorf("no message contains `can't get write access for module labels`:\n%s", res.Stderr)
			}
			nothingApplied(t, res.Result)
		})
	}
}

// --- Requirement: The run page names the modules given write access ---

// Scenario: The run page lists write access
func TestTheRunPageListsWriteAccess(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	sec := accessSection(t, res)
	for _, l := range []string{"Write access: dns, labels", "Read access only: planning, repos"} {
		if !hasLine(sec, l) {
			t.Errorf("the section has no line %q:\n%s", l, sec)
		}
	}
	at, applied := strings.Index(res.Summary, wlAccess+"\n"), strings.Index(res.Summary, wlApplied)
	if applied < 0 || at > applied {
		t.Errorf("the section %q does not come before %q:\n%s", wlAccess, wlApplied, res.Summary)
	}
}

// Scenario: The write access section stays when the apply fails
func TestTheWriteAccessSectionStaysWhenTheApplyFails(t *testing.T) {
	res := startStage2(t, stage2{answers: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "Error: example failure\n", Exit: 1}, "tofu", "apply"),
	}})
	if res.Code != 1 {
		t.Errorf("exit code = %d, want 1\nstderr:\n%s", res.Code, res.Stderr)
	}
	if sec := accessSection(t, res); !hasLine(sec, "Write access: dns, labels") {
		t.Errorf("the section has no line `Write access: dns, labels`:\n%s", sec)
	}
}

// Scenario: No write access is said too
func TestNoWriteAccessIsSaidToo(t *testing.T) {
	outputs := unitsOutput()
	res := startStage2(t, stage2{approved: &outputs, fresh: &outputs})
	wantStage2Applied(t, res)
	sec := accessSection(t, res)
	for _, l := range []string{"Write access: none", "Read access only: dns, labels, planning, repos"} {
		if !hasLine(sec, l) {
			t.Errorf("the section has no line %q:\n%s", l, sec)
		}
	}
}

// --- Requirement: Apply uses only the stage's read-write access (modified) ---

// Scenario: Stage 2 is applied with its read-write access
func TestStage2IsAppliedWithItsReadWriteAccess(t *testing.T) {
	res := startStage2(t, stage2{})
	wantStage2Applied(t, res)
	reads := calls(res.Result, "gcloud", "storage")
	if len(reads) == 0 {
		t.Errorf("the state of stage 2-workloads was not read; calls:\n%s", callList(res.Result))
	}
	for _, c := range reads {
		if !names(c, wlObject) {
			t.Errorf("a storage call that does not read %s: %s", wlObject, c.Line())
		}
		if !names(c, wlRWAccount) {
			t.Errorf("the state is not read as %s: %s", wlRWAccount, c.Line())
		}
	}
	others := []string{
		"tackler-bootstrap-rw@example-seed.iam.gserviceaccount.com",
		"tackler-resman-rw@example-seed.iam.gserviceaccount.com",
	}
	for _, s := range roStages {
		others = append(others, s.account)
	}
	for _, c := range res.Calls {
		for _, other := range others {
			if names(c, other) {
				t.Errorf("%s acts as another account, %s", c.Line(), other)
			}
		}
	}
	for _, c := range tofuCalls(t, res.Result) {
		if got := c.Lookup("GOOGLE_OAUTH_ACCESS_TOKEN"); len(got) != 1 || got[0] != rwToken {
			t.Errorf("%s got access token(s) %q, want only %s's (%q)", c.Line(), got, wlRWAccount, rwToken)
		}
		for _, other := range allTokens() {
			if where := reachesTofu(c, other); where != "" {
				t.Errorf("%s sees another Google access (%s in %s)", c.Line(), other, where)
			}
		}
	}
}

// --- Requirement: People read "stage", never "root", in Apply's text ---

// Scenario: No "root" in Apply's text
//
// The stage 2 runs of this file (apply_test.go has the others).
func TestNoRootInStage2ApplysText(t *testing.T) {
	runs := map[string]struct {
		s    stage2
		code int
	}{
		"applied":            {stage2{}, 0},
		"plans differ":       {stage2{fresh: planOf(labelsBug(), dnsWww(), reposLoom())}, 1},
		"settings missing":   {stage2{unset: []string{"KEYRING"}}, 1},
		"read refused":       {stage2{answers: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stderr: secretGone, Exit: 1}, "gcloud", secretRead("gandi-read")...)}}, 1},
		"write refused":      {stage2{answers: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stderr: secretGone, Exit: 1}, "gcloud", secretRead("gandi-write")...)}}, 1},
		"revocation refused": {stage2{github: func(api *githubapi.Server) { api.FailRevoke(500) }}, 0},
	}
	for name, r := range runs {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, r.s)
			if res.Code != r.code {
				t.Errorf("exit code = %d, want %d\nstderr:\n%s", res.Code, r.code, res.Stderr)
			}
			for what, text := range map[string]string{"stdout": res.Stdout, "stderr": res.Stderr, "GITHUB_STEP_SUMMARY": res.Summary} {
				lower := strings.ToLower(text)
				for _, s := range []string{"root", "drift"} {
					if strings.Contains(lower, s) {
						t.Errorf("%s contains %q:\n%s", what, s, text)
					}
				}
			}
		})
	}
}
