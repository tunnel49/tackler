package stage_test

// Unit tests of stage 2's credentials at Apply (design.md of apply-credentials-for-stage-2):
// the order of Decision 5, the calls of Decisions 6 and 7, revocation (Decision 8), what is
// shown (Decision 9).

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
)

const (
	workloadsRW = "tackler-workloads-rw@example-seed.iam.gserviceaccount.com"
	wlGen       = "1700000000000003"
)

var (
	wlTokenCall    = []string{"auth", "print-access-token", "--impersonate-service-account=" + workloadsRW}
	wlDescribeCall = []string{"storage", "objects", "describe", "gs://example-state/2-workloads/default.tfstate",
		"--format=value(generation)", "--impersonate-service-account=" + workloadsRW}
)

func keyName(role string) string { return ring + "/cryptoKeys/key-app-" + role }

func keysListCall(role string) []string {
	return []string{"kms", "keys", "list", "--project=example-seed", "--location=europe-north1", "--keyring=example-ring",
		"--filter=labels.tackler-role=app-" + role, "--format=value(name)"}
}

func versionsCall(role string) []string {
	return []string{"kms", "keys", "versions", "list", "--key=" + keyName(role), "--keyring=example-ring",
		"--location=europe-north1", "--project=example-seed", "--filter=state=ENABLED", "--format=value(name)"}
}

func signCall(role string) []string {
	return []string{"kms", "asymmetric-sign", "--key=" + keyName(role), "--version=1", "--keyring=example-ring",
		"--location=europe-north1", "--project=example-seed", "--digest-algorithm=sha256"}
}

func secretCall(name string) []string {
	return []string{"secrets", "versions", "access", "latest", "--secret=" + name, "--project=example-seed"}
}

func bugLabel() tofuplan.Change {
	return tofuplan.Change{Address: "module.labels.github_label.bug", Actions: []string{"update"},
		Before: map[string]any{"color": "d73a4a"}, After: map[string]any{"color": "ee0701"}}
}

func wwwRecord() tofuplan.Change {
	return tofuplan.Change{Address: "module.dns.gandi_livedns_record.www", Actions: []string{"update"},
		Before: map[string]any{"values": []any{"a."}}, After: map[string]any{"values": []any{"b."}}}
}

func loomRepo() tofuplan.Change {
	return tofuplan.Change{Address: "module.repos.github_repository.loom", Actions: []string{"update"},
		Before: map[string]any{"description": "a"}, After: map[string]any{"description": "b"}}
}

func planJSON(cs ...tofuplan.Change) string { return tofuplan.Plan{Changes: cs}.JSON() }

// manifestPerms are the default permissions of role's manifest.
func manifestPerms(t *testing.T, role string) map[string]string {
	var m struct {
		P map[string]string `json:"default_permissions"`
	}
	if err := json.Unmarshal([]byte(manifest(t, role)), &m); err != nil {
		t.Fatal(err)
	}
	return m.P
}

// appNames are the Apps' names, as their manifests give them.
var appNames = map[string]string{"readonly": "t49-tackler-plan", "repos": "t49-tackler-repos", "labels": "t49-tackler-labels", "planning": "t49-tackler-tracking"}

// githubFake knows the four Apps, each signed for by its key key-app-<role>.
func githubFake(t *testing.T) *githubapi.Server {
	api := githubapi.New(t)
	for i, role := range appRoles {
		api.SetApp(githubapi.App{Role: role, Name: appNames[role], ClientID: "Iv-" + role, Owner: "tunnel49",
			InstallationID: int64(1001 + i), Permissions: manifestPerms(t, role), Signature: "sig-key-app-" + role})
	}
	return api
}

// stage2Fake answers a valid stage 2 apply whose plans both change labels and dns, unless an
// extra rule answers otherwise.
func stage2Fake(t *testing.T, extra ...fakecli.Rule) *fakecli.Fake {
	f := fakecli.InProcess(t)
	f.Answer(t, extra...)
	plan := planJSON(bugLabel(), wwwRecord())
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: ringListing}, "gcloud", listCall...),
		fakecli.Exact(fakecli.Answer{Stdout: rwTok + "\n"}, "gcloud", wlTokenCall...),
		fakecli.Exact(fakecli.Answer{Stdout: wlGen + "\n"}, "gcloud", wlDescribeCall...),
		fakecli.Exact(fakecli.Answer{Stdout: plan}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Exit: 2, Files: map[string]string{"fresh.tfplan": "new plan"}}, "tofu", freshPlanCall...),
		fakecli.Exact(fakecli.Answer{Stdout: plan}, "tofu", showFreshCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "apply output\n"}, "tofu", applyCall...),
		fakecli.Exact(fakecli.Answer{Stdout: "example-gandi-read\n"}, "gcloud", secretCall("gandi-read")...),
		fakecli.Exact(fakecli.Answer{Stdout: "example-gandi-write\n"}, "gcloud", secretCall("gandi-write")...),
	)
	for _, role := range appRoles {
		f.Answer(t,
			fakecli.Exact(fakecli.Answer{Stdout: keyName(role) + "\n"}, "gcloud", keysListCall(role)...),
			fakecli.Exact(fakecli.Answer{Stdout: keyName(role) + "/cryptoKeyVersions/1\n"}, "gcloud", versionsCall(role)...),
			fakecli.Prefix(fakecli.Answer{ArgFiles: map[string]string{"--signature-file=": "sig-key-app-" + role}}, "gcloud", signCall(role)...))
	}
	return f
}

func applyWorkloads(t *testing.T, f *fakecli.Fake, api *githubapi.Server, opts ...func(*options)) inproc.Result {
	opts = append([]func(*options){workloads, stage2Config(t), func(o *options) {
		o.Env["PLANNED_GENERATION"] = wlGen
		o.Env["GITHUB_API_URL"] = api.URL()
	}}, opts...)
	return applyResman(t, f, opts...)
}

// shortCalls are the calls as lines, without the signing call's temporary files.
func shortCalls(res inproc.Result) []string {
	var out []string
	for _, c := range res.Calls {
		args := c.Args
		if c.Is("gcloud", "kms", "asymmetric-sign") && len(args) > 2 {
			args = args[:len(args)-2]
		}
		out = append(out, line(c.Program, args))
	}
	return out
}

func readCalls() []string {
	return []string{line("gcloud", keysListCall("readonly")), line("gcloud", versionsCall("readonly")), line("gcloud", signCall("readonly")),
		line("gcloud", secretCall("gandi-read"))}
}

func writeCalls(role string) []string {
	return []string{line("gcloud", keysListCall(role)), line("gcloud", versionsCall(role)), line("gcloud", signCall(role))}
}

func wantLines(t *testing.T, what string, got []string, want ...string) {
	t.Helper()
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("%s:\n%s\nwant:\n%s", what, strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// requestLines are the fake GitHub API's requests: method, path and, for token requests,
// whose login asked.
func requestLines(api *githubapi.Server) []string {
	var out []string
	for _, r := range api.Requests() {
		out = append(out, r.Method+" "+r.Path)
	}
	return out
}

func tokenLines(api *githubapi.Server) []string {
	var out []string
	for _, tok := range api.Tokens() {
		perms, _ := json.Marshal(tok.Permissions)
		out = append(out, fmt.Sprintf("%s %s %s revoked %d", tok.Value, tok.App, perms, tok.Revoked))
	}
	return out
}

func TestStage2sCallsComeInTheOrderOfDecision5(t *testing.T) {
	api := githubFake(t)
	res := applyWorkloads(t, stage2Fake(t), api)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	var want []string
	want = append(want, line("gcloud", listCall), line("gcloud", wlTokenCall), line("gcloud", wlDescribeCall), line("tofu", showApprovedCall))
	want = append(want, readCalls()...)
	want = append(want, line("tofu", freshPlanCall), line("tofu", showFreshCall))
	want = append(want, writeCalls("labels")...)
	want = append(want, line("gcloud", secretCall("gandi-write")), line("tofu", applyCall))
	wantLines(t, "calls", shortCalls(res), want...)
	wantLines(t, "requests", requestLines(api),
		"GET /orgs/tunnel49/installation",
		"POST /app/installations/1001/access_tokens", "POST /app/installations/1001/access_tokens", "POST /app/installations/1001/access_tokens",
		"GET /orgs/tunnel49/installation", "POST /app/installations/1003/access_tokens",
		"DELETE /installation/token", "DELETE /installation/token", "DELETE /installation/token", "DELETE /installation/token")
	wantLines(t, "tokens", tokenLines(api),
		`ghs_readonly_1 t49-tackler-plan {"issues":"read","metadata":"read"} revoked 1`,
		`ghs_readonly_2 t49-tackler-plan {"issue_types":"read","metadata":"read","organization_projects":"read"} revoked 1`,
		`ghs_readonly_3 t49-tackler-plan {"administration":"read","metadata":"read"} revoked 1`,
		`ghs_labels_4 t49-tackler-labels {"issues":"write","metadata":"read"} revoked 1`)
}

// tokenInputs are a tofu call's module token inputs.
func tokenInputs(c fakecli.Call) map[string]string {
	out := map[string]string{}
	for _, in := range []string{"TF_VAR_token_labels", "TF_VAR_token_planning", "TF_VAR_token_repos", "TF_VAR_token_gandi"} {
		v, _ := c.Getenv(in)
		out[in] = v
	}
	return out
}

func TestOnlyPlanAndApplyGetModuleCredentials(t *testing.T) {
	api := githubFake(t)
	res := applyWorkloads(t, stage2Fake(t), api)
	none := map[string]string{"TF_VAR_token_labels": "none", "TF_VAR_token_planning": "none", "TF_VAR_token_repos": "none", "TF_VAR_token_gandi": "none"}
	read := map[string]string{"TF_VAR_token_labels": "ghs_readonly_1", "TF_VAR_token_planning": "ghs_readonly_2", "TF_VAR_token_repos": "ghs_readonly_3",
		"TF_VAR_token_gandi": "example-gandi-read"}
	write := map[string]string{"TF_VAR_token_labels": "ghs_labels_4", "TF_VAR_token_planning": "ghs_readonly_2", "TF_VAR_token_repos": "ghs_readonly_3",
		"TF_VAR_token_gandi": "example-gandi-write"}
	for _, c := range res.Calls {
		if c.Program != "tofu" {
			continue
		}
		want := none
		switch c.Args[0] {
		case "plan":
			want = read
		case "apply":
			want = write
		}
		if got := tokenInputs(c); !maps.Equal(got, want) {
			t.Errorf("%s got %v, want %v", c.Line(), got, want)
		}
	}
}

func TestPlansThatDifferMakeNoWriteCredential(t *testing.T) {
	api := githubFake(t)
	res := applyWorkloads(t, stage2Fake(t, fakecli.Exact(fakecli.Answer{Stdout: planJSON(bugLabel(), wwwRecord(), loomRepo())}, "tofu", showFreshCall...)), api)
	if res.Code != 1 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	var want []string
	want = append(want, line("gcloud", listCall), line("gcloud", wlTokenCall), line("gcloud", wlDescribeCall), line("tofu", showApprovedCall))
	want = append(want, readCalls()...)
	want = append(want, line("tofu", freshPlanCall), line("tofu", showFreshCall))
	wantLines(t, "calls", shortCalls(res), want...)
	wantLines(t, "tokens", tokenLines(api),
		`ghs_readonly_1 t49-tackler-plan {"issues":"read","metadata":"read"} revoked 1`,
		`ghs_readonly_2 t49-tackler-plan {"issue_types":"read","metadata":"read","organization_projects":"read"} revoked 1`,
		`ghs_readonly_3 t49-tackler-plan {"administration":"read","metadata":"read"} revoked 1`)
}

func TestGandiWriteIsReadOnlyWhenDNSGetsWriteAccess(t *testing.T) {
	api := githubFake(t)
	only := planJSON(bugLabel())
	res := applyWorkloads(t, stage2Fake(t,
		fakecli.Exact(fakecli.Answer{Stdout: only}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Stdout: only}, "tofu", showFreshCall...)), api)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	for _, c := range res.Calls {
		if c.Is("gcloud", secretCall("gandi-write")...) {
			t.Errorf("gandi-write is read")
		}
		if c.Is("tofu", "apply") {
			if v, _ := c.Getenv("TF_VAR_token_gandi"); v != "example-gandi-read" {
				t.Errorf("applied with the Gandi token %q", v)
			}
		}
	}
}

func TestOnlyDNSChangedMakesNoWriteToken(t *testing.T) {
	api := githubFake(t)
	only := planJSON(wwwRecord())
	res := applyWorkloads(t, stage2Fake(t,
		fakecli.Exact(fakecli.Answer{Stdout: only}, "tofu", showApprovedCall...),
		fakecli.Exact(fakecli.Answer{Stdout: only}, "tofu", showFreshCall...)), api)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	if got := len(api.Tokens()); got != 3 {
		t.Errorf("%d tokens made, want the 3 read tokens", got)
	}
}
