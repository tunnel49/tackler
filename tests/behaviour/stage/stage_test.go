// Behaviour tests for `stage plan <stage>` (openspec/specs/stage-plan).
// They run only the built binary, with gcloud and tofu replaced by the fake on PATH.
package behaviour_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
)

const (
	bucket   = "tackler-state"
	seed     = "seed-proj"
	token    = "ya29.fake-ro-token"
	stateKey = "projects/p/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000"
	planText = "OpenTofu will perform the following actions:\n  # module.unit[\"weave\"].google_project.this will be created\nPlan: 1 to add, 0 to change, 0 to destroy."
	initText = "Initializing the backend... FAKE-INIT-OUTPUT"
)

// job is a simulated GitHub Actions job.
type job struct {
	ws      string // GITHUB_WORKSPACE
	cwd     string // the command's working directory (not the workspace)
	output  string // GITHUB_OUTPUT
	summary string // GITHUB_STEP_SUMMARY
	env     map[string]string
}

func newJob(t *testing.T) *job {
	t.Helper()
	ws := realPath(t, t.TempDir())
	for _, s := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		if err := os.MkdirAll(filepath.Join(ws, "tofu", s), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	files := t.TempDir()
	j := &job{
		ws:      ws,
		cwd:     realPath(t, t.TempDir()),
		output:  filepath.Join(files, "github_output"),
		summary: filepath.Join(files, "step_summary"),
	}
	for _, f := range []string{j.output, j.summary} {
		if err := os.WriteFile(f, nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	j.env = map[string]string{
		"GITHUB_ACTIONS":      "true",
		"GITHUB_WORKSPACE":    ws,
		"GITHUB_OUTPUT":       j.output,
		"GITHUB_STEP_SUMMARY": j.summary,
		"STATE_BUCKET":        bucket,
		"STATE_KEY":           stateKey,
		"SEED_PROJECT":        seed,
	}
	return j
}

func realPath(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func roAccount(stage string) string {
	name := map[string]string{"0-bootstrap": "bootstrap", "1-resman": "resman", "2-workloads": "workloads"}[stage]
	return "tackler-" + name + "-ro@" + seed + ".iam.gserviceaccount.com"
}

func tokenLine(stage string) string {
	return "gcloud auth print-access-token --impersonate-service-account=" + roAccount(stage)
}

func generationLine(stage string) string {
	return "gcloud storage objects describe gs://" + bucket + "/" + stage + "/default.tfstate --format=value(generation)"
}

const (
	initLine = "tofu init -input=false -backend-config=bucket=" + bucket
	planLine = "tofu plan -input=false -lock=false -refresh=false -detailed-exitcode -out=plan.tfplan"
	showJSON = "tofu show -json plan.tfplan"
	showText = "tofu show -no-color plan.tfplan"
)

// showJSONFor is `tofu show -json` output with the given changes (module address → actions).
func showJSONFor(changes ...[2]any) string {
	var rc []map[string]any
	for i, c := range changes {
		entry := map[string]any{
			"address": "x.r" + string(rune('a'+i)),
			"change":  map[string]any{"actions": c[1]},
		}
		if c[0].(string) != "" {
			entry["module_address"] = c[0]
		}
		rc = append(rc, entry)
	}
	b, _ := json.Marshal(map[string]any{"format_version": "1.2", "resource_changes": rc})
	return string(b)
}

// happy are the rules of a plan with changes in module.unit["weave"]; tests prepend overrides.
func happy(stage string) []clitest.Rule {
	return []clitest.Rule{
		{Prefix: "gcloud auth print-access-token", Stdout: token + "\n"},
		{Prefix: "gcloud storage objects describe", Stdout: "41\n"},
		{Prefix: "tofu init", Stdout: initText + "\n"},
		{Prefix: "tofu plan", Code: 2, Creates: "plan.tfplan", Stdout: "planning...\n"},
		{Prefix: showJSON, Stdout: showJSONFor([2]any{`module.unit["weave"]`, []string{"create"}})},
		{Prefix: showText, Stdout: planText + "\n"},
	}
}

func run(t *testing.T, j *job, rules []clitest.Rule, args ...string) (clitest.Result, *clitest.Fake) {
	t.Helper()
	bin := clitest.Build(t, "./cmd/stage")
	fake := clitest.NewFake(t, false, rules...)
	return fake.Run(bin, j.cwd, j.env, args...), fake
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// outputs parses GITHUB_OUTPUT's key=value lines.
func outputs(t *testing.T, j *job) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, l := range strings.Split(readFile(t, j.output), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok {
			m[k] = v
		}
	}
	return m
}

// gcloudLines are the gcloud command lines run so far, in order.
func gcloudLines(f *clitest.Fake) []string {
	var out []string
	for _, l := range f.Lines() {
		if strings.HasPrefix(l, "gcloud ") {
			out = append(out, l)
		}
	}
	return out
}

func tofuCalls(f *clitest.Fake) []clitest.Call {
	var out []clitest.Call
	for _, c := range f.Calls() {
		if strings.HasPrefix(c.Line, "tofu ") {
			out = append(out, c)
		}
	}
	return out
}

func findCall(t *testing.T, f *clitest.Fake, line string) clitest.Call {
	t.Helper()
	for _, c := range f.Calls() {
		if c.Line == line {
			return c
		}
	}
	t.Fatalf("no call %q; calls:\n%s", line, strings.Join(f.Lines(), "\n"))
	return clitest.Call{}
}

func indexOf(f *clitest.Fake, prefix string) int {
	for i, l := range f.Lines() {
		if strings.HasPrefix(l, prefix) {
			return i
		}
	}
	return -1
}

func wantCode(t *testing.T, r clitest.Result, code int) {
	t.Helper()
	if r.Code != code {
		t.Fatalf("exit code = %d, want %d; output:\n%s", r.Code, code, r.Output)
	}
}

func wantNoCalls(t *testing.T, f *clitest.Fake) {
	t.Helper()
	if l := f.Lines(); len(l) != 0 {
		t.Errorf("want no gcloud or tofu calls, got:\n%s", strings.Join(l, "\n"))
	}
}

func wantNoTofu(t *testing.T, f *clitest.Fake) {
	t.Helper()
	if c := tofuCalls(f); len(c) != 0 {
		t.Errorf("want no OpenTofu calls, got:\n%s", strings.Join(f.Lines(), "\n"))
	}
}

func wantNoOutputs(t *testing.T, j *job) {
	t.Helper()
	if s := readFile(t, j.output); s != "" {
		t.Errorf("GITHUB_OUTPUT = %q, want nothing written", s)
	}
}

// annotation returns the `::error title=<title>::<message>` line of the output, failing if none.
func annotation(t *testing.T, r clitest.Result, title string) string {
	t.Helper()
	prefix := "::error title=" + title + "::"
	for _, l := range strings.Split(r.Output, "\n") {
		if strings.HasPrefix(l, prefix) {
			return l
		}
	}
	t.Fatalf("no annotation titled %q in output:\n%s", title, r.Output)
	return ""
}

func wantUsage(t *testing.T, r clitest.Result) {
	t.Helper()
	if !strings.Contains(r.Output, "usage: stage plan <stage>") {
		t.Errorf("output does not show the usage; got:\n%s", r.Output)
	}
}

// Scenario: OpenTofu runs with the stage's read-only token
func TestOpenTofuRunsWithTheStagesReadOnlyToken(t *testing.T) {
	j := newJob(t)
	// Credentials the job itself holds must not reach OpenTofu.
	j.env["GOOGLE_APPLICATION_CREDENTIALS"] = "/tmp/job-credentials.json"
	j.env["GOOGLE_CREDENTIALS"] = "{}"
	r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
	wantCode(t, r, 0)
	if !f.Has(tokenLine("2-workloads")) {
		t.Errorf("gcloud was not asked for a token as %s; calls:\n%s", roAccount("2-workloads"), strings.Join(f.Lines(), "\n"))
	}
	calls := tofuCalls(f)
	if len(calls) == 0 {
		t.Fatal("OpenTofu was not run")
	}
	dir := filepath.Join(j.ws, "tofu", "2-workloads")
	for _, c := range calls {
		if c.Dir != dir {
			t.Errorf("%q ran in %s, want %s", c.Line, c.Dir, dir)
		}
		if got := c.Env["GOOGLE_OAUTH_ACCESS_TOKEN"]; got != token {
			t.Errorf("%q has GOOGLE_OAUTH_ACCESS_TOKEN=%q, want the -ro token", c.Line, got)
		}
		for k := range c.Env {
			if strings.HasPrefix(k, "GOOGLE_") && k != "GOOGLE_OAUTH_ACCESS_TOKEN" {
				t.Errorf("%q was given another Google credential %s", c.Line, k)
			}
		}
	}
}

// Scenario: The token is masked
func TestTheTokenIsMasked(t *testing.T) {
	j := newJob(t)
	r, _ := run(t, j, happy("2-workloads"), "plan", "2-workloads")
	wantCode(t, r, 0)
	mask := strings.Index(r.Output, "::add-mask::"+token+"\n")
	if mask < 0 {
		t.Fatalf("no ::add-mask:: line for the token in output:\n%s", r.Output)
	}
	init := strings.Index(r.Output, initText)
	if init < 0 {
		t.Fatalf("init output is not streamed to the log:\n%s", r.Output)
	}
	if mask > init {
		t.Errorf("::add-mask:: is printed after OpenTofu ran")
	}
	if n := strings.Count(r.Output, token); n != 1 {
		t.Errorf("token appears %d times in the log, want only in the mask line", n)
	}
}

// Scenario: The identity can't be used
func TestTheIdentityCantBeUsed(t *testing.T) {
	for name, rule := range map[string]clitest.Rule{
		"impersonation fails": {Prefix: "gcloud auth print-access-token", Code: 1, Stderr: "ERROR: permission denied\n"},
		"no token":            {Prefix: "gcloud auth print-access-token", Stdout: ""},
	} {
		t.Run(name, func(t *testing.T) {
			j := newJob(t)
			r, f := run(t, j, append([]clitest.Rule{rule}, happy("2-workloads")...), "plan", "2-workloads")
			wantCode(t, r, 1)
			a := annotation(t, r, "2-workloads")
			if !strings.Contains(a, roAccount("2-workloads")) {
				t.Errorf("annotation %q does not name the account %s", a, roAccount("2-workloads"))
			}
			wantNoTofu(t, f)
			if f.HasPrefix("gcloud storage") {
				t.Error("state was read after the identity failed")
			}
			wantNoOutputs(t, j)
		})
	}
}

// Scenario: Refresh is off and no lock is taken
func TestRefreshIsOffAndNoLockIsTaken(t *testing.T) {
	j := newJob(t)
	r, f := run(t, j, happy("1-resman"), "plan", "1-resman")
	wantCode(t, r, 0)
	c := findCall(t, f, planLine)
	if want := filepath.Join(j.ws, "tofu", "1-resman"); c.Dir != want {
		t.Errorf("plan ran in %s, want %s", c.Dir, want)
	}
	if !f.Has(initLine) {
		t.Errorf("no %q call; calls:\n%s", initLine, strings.Join(f.Lines(), "\n"))
	}
	if indexOf(f, "tofu init") > indexOf(f, "tofu plan") {
		t.Error("plan ran before init")
	}
}

// Scenario: A refresh setting is ignored
func TestARefreshSettingIsIgnored(t *testing.T) {
	base := newJob(t)
	r, f := run(t, base, happy("2-workloads"), "plan", "2-workloads")
	wantCode(t, r, 0)
	want := findCall(t, f, planLine)
	wantLines := strings.Join(f.Lines(), "\n")
	for _, v := range []string{"full", "only"} {
		t.Run(v, func(t *testing.T) {
			j := newJob(t)
			j.env["REFRESH"] = v
			r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
			wantCode(t, r, 0)
			got := findCall(t, f, planLine)
			if got.Env["TF_ENCRYPTION"] != want.Env["TF_ENCRYPTION"] || got.Env["GOOGLE_OAUTH_ACCESS_TOKEN"] != want.Env["GOOGLE_OAUTH_ACCESS_TOKEN"] {
				t.Error("plan call's environment differs with REFRESH set")
			}
			for k := range got.Env {
				if _, ok := want.Env[k]; !ok {
					t.Errorf("plan call gets %s only with REFRESH set", k)
				}
			}
			if lines := strings.Join(f.Lines(), "\n"); lines != wantLines {
				t.Errorf("calls with REFRESH=%s:\n%s\nwant:\n%s", v, lines, wantLines)
			}
		})
	}
}

// Scenario: Only plan is offered
func TestOnlyPlanIsOffered(t *testing.T) {
	for _, mode := range []string{"drift", "apply", "refresh"} {
		t.Run(mode, func(t *testing.T) {
			j := newJob(t)
			r, f := run(t, j, happy("2-workloads"), mode, "2-workloads")
			wantCode(t, r, 2)
			wantUsage(t, r)
			wantNoCalls(t, f)
		})
	}
}

// Scenario: The key comes from the setting
func TestTheKeyComesFromTheSetting(t *testing.T) {
	j := newJob(t)
	r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
	wantCode(t, r, 0)
	if f.HasPrefix("gcloud kms") {
		t.Errorf("a gcloud kms command was run; calls:\n%s", strings.Join(f.Lines(), "\n"))
	}
	keyRe := regexp.MustCompile(`kms_encryption_key\s*=\s*"` + regexp.QuoteMeta(stateKey) + `"`)
	calls := tofuCalls(f)
	if len(calls) == 0 {
		t.Fatal("OpenTofu was not run")
	}
	for _, c := range calls {
		enc, ok := c.Env["TF_ENCRYPTION"]
		if !ok {
			t.Errorf("%q has no TF_ENCRYPTION", c.Line)
			continue
		}
		for what, re := range map[string]*regexp.Regexp{
			"the key as kms_encryption_key": keyRe,
			"a gcp_kms key provider":        regexp.MustCompile(`key_provider\s+"gcp_kms"`),
			"an aes_gcm method":             regexp.MustCompile(`method\s+"aes_gcm"`),
			"a state block":                 regexp.MustCompile(`(?m)^\s*state\s*\{`),
			"a plan block":                  regexp.MustCompile(`(?m)^\s*plan\s*\{`),
		} {
			if !re.MatchString(enc) {
				t.Errorf("%q: TF_ENCRYPTION lacks %s:\n%s", c.Line, what, enc)
			}
		}
	}
}

// Scenario: The key setting is not a key
func TestTheKeySettingIsNotAKey(t *testing.T) {
	for _, v := range []string{
		"t49-k3y000",
		"projects/p/locations/europe-north1/keyRings/t49-r1ng00",
		"projects/p/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/",
		"projects/p/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000",
		"projects/p/locations/europe-north1/keyRings/t49-r1ng00/cryptoKeys/t49-k3y000/cryptoKeyVersions/1",
	} {
		t.Run(v, func(t *testing.T) {
			j := newJob(t)
			j.env["STATE_KEY"] = v
			r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
			wantCode(t, r, 1)
			a := annotation(t, r, "stage")
			if !strings.Contains(a, "STATE_KEY") {
				t.Errorf("annotation %q does not name STATE_KEY", a)
			}
			wantNoCalls(t, f)
		})
	}
}

// Scenario: The only gcloud calls
func TestTheOnlyGcloudCalls(t *testing.T) {
	j := newJob(t)
	r, f := run(t, j, happy("1-resman"), "plan", "1-resman")
	wantCode(t, r, 0)
	want := []string{tokenLine("1-resman"), generationLine("1-resman")}
	if got := gcloudLines(f); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("gcloud calls:\n%s\nwant exactly:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Scenario: The stage has no state yet
func TestTheStageHasNoStateYet(t *testing.T) {
	for name, stderr := range map[string]string{
		"not found": "ERROR: (gcloud.storage.objects.describe) gs://tackler-state/2-workloads/default.tfstate Not Found\n",
		"NOT FOUND": "ERROR: NOT FOUND\n",
		"404":       "ERROR: HTTPError 404: No such object\n",
	} {
		t.Run(name, func(t *testing.T) {
			j := newJob(t)
			rule := clitest.Rule{Prefix: "gcloud storage objects describe", Code: 1, Stderr: stderr}
			r, f := run(t, j, append([]clitest.Rule{rule}, happy("2-workloads")...), "plan", "2-workloads")
			wantCode(t, r, 1)
			a := annotation(t, r, "2-workloads: no state")
			if !strings.Contains(a, "an approved run that reads the live objects") {
				t.Errorf("annotation %q does not say the stage needs an approved run that reads the live objects", a)
			}
			wantNoTofu(t, f)
			wantNoOutputs(t, j)
			want := []string{tokenLine("2-workloads"), generationLine("2-workloads")}
			if got := gcloudLines(f); strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("gcloud calls:\n%s\nwant only:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// Scenario: A plan with changes
func TestAPlanWithChanges(t *testing.T) {
	j := newJob(t)
	r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
	wantCode(t, r, 0)
	o := outputs(t, j)
	for k, v := range map[string]string{"changes": "true", "generation": "41", "modules": `["unit"]`} {
		if o[k] != v {
			t.Errorf("output %s = %q, want %q (GITHUB_OUTPUT:\n%s)", k, o[k], v, readFile(t, j.output))
		}
	}
	s := readFile(t, j.summary)
	if !strings.Contains(s, "## Stage 2-workloads") {
		t.Errorf("run page has no heading for the stage:\n%s", s)
	}
	if !strings.Contains(s, planText) {
		t.Errorf("run page does not show the plan text:\n%s", s)
	}
	if !strings.Contains(s, "```") {
		t.Errorf("plan text is not in a fenced block:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(j.ws, "tofu", "2-workloads", "plan.tfplan")); err != nil {
		t.Errorf("plan.tfplan was not kept: %v", err)
	}
	ij, it := indexOf(f, showJSON), indexOf(f, showText)
	if ij < 0 || it < 0 || ij > it || ij < indexOf(f, "tofu plan") {
		t.Errorf("want plan, then %q, then %q; calls:\n%s", showJSON, showText, strings.Join(f.Lines(), "\n"))
	}
}

// Scenario: A plan without changes
func TestAPlanWithoutChanges(t *testing.T) {
	j := newJob(t)
	rule := clitest.Rule{Prefix: "tofu plan", Code: 0, Creates: "plan.tfplan"}
	r, f := run(t, j, append([]clitest.Rule{rule}, happy("2-workloads")...), "plan", "2-workloads")
	wantCode(t, r, 0)
	o := outputs(t, j)
	for k, v := range map[string]string{"changes": "false", "generation": "41", "modules": "[]"} {
		if o[k] != v {
			t.Errorf("output %s = %q, want %q (GITHUB_OUTPUT:\n%s)", k, o[k], v, readFile(t, j.output))
		}
	}
	s := readFile(t, j.summary)
	if !strings.Contains(s, "## Stage 2-workloads") || !strings.Contains(s, "No changes.") {
		t.Errorf("run page = %q, want the stage heading and \"No changes.\"", s)
	}
	if _, err := os.Stat(filepath.Join(j.ws, "tofu", "2-workloads", "plan.tfplan")); !os.IsNotExist(err) {
		t.Errorf("plan.tfplan was left in the stage directory (stat: %v)", err)
	}
	if f.HasPrefix("tofu show") {
		t.Error("tofu show ran for a plan without changes")
	}
}

// Scenario: Modules are listed once, top level only, sorted
func TestModulesAreListedOnceTopLevelOnlySorted(t *testing.T) {
	j := newJob(t)
	show := clitest.Rule{Prefix: showJSON, Stdout: showJSONFor(
		[2]any{`module.unit["a"]`, []string{"create"}},
		[2]any{`module.unit["b"].module.x`, []string{"delete"}},
		[2]any{"module.labels", []string{"update"}},
		[2]any{"", []string{"create"}},
		[2]any{"module.dns", []string{"read"}},
	)}
	r, _ := run(t, j, append([]clitest.Rule{show}, happy("2-workloads")...), "plan", "2-workloads")
	wantCode(t, r, 0)
	if got := outputs(t, j)["modules"]; got != `["labels","unit"]` {
		t.Errorf("modules = %q, want %q", got, `["labels","unit"]`)
	}
}

// Scenario: Plan text too long for the run page
func TestPlanTextTooLongForTheRunPage(t *testing.T) {
	j := newJob(t)
	head := strings.Repeat("a", 300000)
	text := clitest.Rule{Prefix: showText, Stdout: head + strings.Repeat("Z", 5000) + "\n"}
	r, _ := run(t, j, append([]clitest.Rule{text}, happy("2-workloads")...), "plan", "2-workloads")
	wantCode(t, r, 0)
	s := readFile(t, j.summary)
	i := strings.Index(s, head)
	if i < 0 {
		t.Fatal("run page does not show the first 300,000 characters")
	}
	if strings.Contains(s, "Z") {
		t.Error("run page shows text past the first 300,000 characters")
	}
	if !strings.Contains(strings.ToLower(s[i+len(head):]), "cut") {
		t.Errorf("run page does not say the text was cut; after the text:\n%s", s[i+len(head):])
	}
}

// Scenario: OpenTofu fails
func TestOpenTofuFails(t *testing.T) {
	for name, tc := range map[string]struct {
		rule  clitest.Rule
		title string
	}{
		"init exits 1": {clitest.Rule{Prefix: "tofu init", Code: 1}, "2-workloads: init failed"},
		"init exits 2": {clitest.Rule{Prefix: "tofu init", Code: 2}, "2-workloads: init failed"},
		"plan exits 1": {clitest.Rule{Prefix: "tofu plan", Code: 1}, "2-workloads: plan failed"},
		"plan exits 3": {clitest.Rule{Prefix: "tofu plan", Code: 3}, "2-workloads: plan failed"},
	} {
		t.Run(name, func(t *testing.T) {
			j := newJob(t)
			r, f := run(t, j, append([]clitest.Rule{tc.rule}, happy("2-workloads")...), "plan", "2-workloads")
			wantCode(t, r, 1)
			annotation(t, r, tc.title)
			wantNoOutputs(t, j)
			if strings.HasPrefix(tc.rule.Prefix, "tofu init") && f.HasPrefix("tofu plan") {
				t.Error("plan ran after init failed")
			}
		})
	}
}

// Scenario: A state exists
func TestAStateExists(t *testing.T) {
	j := newJob(t)
	r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
	wantCode(t, r, 0)
	if got := outputs(t, j)["generation"]; got != "41" {
		t.Errorf("generation = %q, want 41", got)
	}
	c := findCall(t, f, generationLine("2-workloads"))
	if got := c.Env["CLOUDSDK_AUTH_ACCESS_TOKEN"]; got != token {
		t.Errorf("state read with CLOUDSDK_AUTH_ACCESS_TOKEN=%q, want the -ro token", got)
	}
	if indexOf(f, "gcloud storage") > indexOf(f, "tofu init") {
		t.Error("state generation was read after init")
	}
}

// Scenario: The state can't be read
func TestTheStateCantBeRead(t *testing.T) {
	for name, rule := range map[string]clitest.Rule{
		"permission denied": {Prefix: "gcloud storage objects describe", Code: 1, Stderr: "ERROR: HTTPError 403: permission denied\n"},
		"bucket unreadable": {Prefix: "gcloud storage objects describe", Code: 1, Stderr: "ERROR: HTTPError 403: tackler-ro does not have storage.objects.get access to the Google Cloud Storage bucket.\n"},
		"not a number":      {Prefix: "gcloud storage objects describe", Stdout: "abc\n"},
		"no output":         {Prefix: "gcloud storage objects describe", Stdout: ""},
	} {
		t.Run(name, func(t *testing.T) {
			j := newJob(t)
			r, f := run(t, j, append([]clitest.Rule{rule}, happy("2-workloads")...), "plan", "2-workloads")
			wantCode(t, r, 1)
			annotation(t, r, "2-workloads: can't read the state")
			wantNoTofu(t, f)
			wantNoOutputs(t, j)
			// Nothing is created: no gcloud call after the failed read.
			want := []string{tokenLine("2-workloads"), generationLine("2-workloads")}
			if got := gcloudLines(f); strings.Join(got, "\n") != strings.Join(want, "\n") {
				t.Errorf("gcloud calls:\n%s\nwant only:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		})
	}
}

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, setting := range []string{"STATE_KEY", "STATE_BUCKET", "SEED_PROJECT"} {
		t.Run(setting, func(t *testing.T) {
			j := newJob(t)
			j.env[setting] = ""
			r, f := run(t, j, happy("2-workloads"), "plan", "2-workloads")
			wantCode(t, r, 1)
			a := annotation(t, r, "stage")
			if !strings.Contains(a, setting) {
				t.Errorf("annotation %q does not name %s", a, setting)
			}
			wantNoCalls(t, f)
		})
	}
}

// Scenario: Unknown stage
func TestUnknownStage(t *testing.T) {
	for _, stage := range []string{"3-apps", "bootstrap", "../2-workloads"} {
		t.Run(stage, func(t *testing.T) {
			j := newJob(t)
			r, f := run(t, j, happy("2-workloads"), "plan", stage)
			wantCode(t, r, 1)
			if !strings.Contains(r.Output, "::error title=") {
				t.Errorf("no error annotation in output:\n%s", r.Output)
			}
			if !strings.Contains(r.Output, stage) {
				t.Errorf("output does not name the stage %q:\n%s", stage, r.Output)
			}
			wantNoCalls(t, f)
		})
	}
}

// Scenario: Wrong number of arguments
func TestWrongNumberOfArguments(t *testing.T) {
	for _, arg := range []string{"plan", "2-workloads"} {
		t.Run(arg, func(t *testing.T) {
			j := newJob(t)
			r, f := run(t, j, happy("2-workloads"), arg)
			wantCode(t, r, 2)
			wantUsage(t, r)
			wantNoCalls(t, f)
		})
	}
}
