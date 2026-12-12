package stage_test

// Unit tests of stage 2's stop messages, revocation warning and run page section (design.md of
// apply-credentials-for-stage-2, Decisions 8 and 9), and of revocation on every path.

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

const notApplied2 = "; nothing was applied to stage 2-workloads"

func errorsOf(res clitest.Result) []string {
	var out []string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::error::") {
			out = append(out, l)
		}
	}
	return out
}

func TestStage2sCredentialStops(t *testing.T) {
	read := "can't get read access for module "
	write := "can't get write access for module "
	for name, tc := range map[string]struct {
		rules  []fakecli.Rule
		github func(*githubapi.Server)
		opt    func(*clitest.Options)
		want   string
	}{
		"no readonly key": {rules: []fakecli.Rule{fakecli.Exact(fakecli.Answer{}, "gcloud", keysListCall("readonly")...)},
			want: read + "labels: no key labelled tackler-role=app-readonly in " + ring},
		"readonly not installed": {opt: func(o *clitest.Options) { o.Env["GITHUB_REPOSITORY_OWNER"] = "someone-else" },
			want: read + "labels: GitHub answered 404 for the installation of tunnel49-tackler-readonly"},
		"planning read refused": {github: func(api *githubapi.Server) {
			api.RefuseToken("tunnel49-tackler-readonly", map[string]string{"issue_types": "read", "organization_projects": "read", "metadata": "read"}, 422, "example-refusal")
		}, want: read + "planning: GitHub answered 422 for a token of tunnel49-tackler-readonly"},
		"gandi-read": {rules: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stderr: "ERROR: example-refusal\n", Exit: 1}, "gcloud", secretCall("gandi-read")...)},
			want: read + "dns: the secret gandi-read can't be read"},
		"gandi-read empty": {rules: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stdout: "\n"}, "gcloud", secretCall("gandi-read")...)},
			want: read + "dns: the secret gandi-read can't be read"},
		"two labels keys": {rules: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stdout: keyName("labels") + "\n" + keyName("labels") + "-2\n"}, "gcloud", keysListCall("labels")...)},
			want: write + "labels: 2 keys labelled tackler-role=app-labels" + notApplied2},
		"labels not signed": {rules: []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: example-refusal\n", Exit: 1}, "gcloud", signCall("labels")...)},
			want: write + "labels: Cloud KMS did not sign for tunnel49-tackler-labels" + notApplied2},
		"labels write refused": {github: func(api *githubapi.Server) {
			api.RefuseToken("tunnel49-tackler-labels", map[string]string{"issues": "write", "metadata": "read"}, 403, "example-refusal")
		}, want: write + "labels: GitHub answered 403 for a token of tunnel49-tackler-labels" + notApplied2},
		"gandi-write": {rules: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stderr: "ERROR: example-refusal\n", Exit: 1}, "gcloud", secretCall("gandi-write")...)},
			want: write + "dns: the secret gandi-write can't be read" + notApplied2},
	} {
		t.Run(name, func(t *testing.T) {
			api := githubFake(t)
			if tc.github != nil {
				tc.github(api)
			}
			opts := []func(*clitest.Options){withEarlierSummary}
			if tc.opt != nil {
				opts = append(opts, tc.opt)
			}
			res := applyWorkloads(t, stage2Fake(t, tc.rules...), api, opts...)
			if errs := errorsOf(res); res.Code != 1 || len(errs) != 1 || errs[0] != "::error::"+tc.want {
				t.Errorf("exit %d, errors %q\nwant ::error::%s", res.Code, errs, tc.want)
			}
			if strings.Contains(res.Stderr+res.Stdout, "example-refusal") {
				t.Errorf("a refusal is shown:\n%s", res.Stderr)
			}
			if res.Summary != earlier {
				t.Errorf("run page written: %q", res.Summary)
			}
			for _, c := range res.Calls {
				if c.Is("tofu", "apply") {
					t.Errorf("applied")
				}
			}
			for _, tok := range api.Tokens() {
				if tok.Revoked != 1 {
					t.Errorf("token %s revoked %d times", tok.Value, tok.Revoked)
				}
			}
		})
	}
}

func TestEveryTokenIsRevokedOnEveryPathAfterTheFirst(t *testing.T) {
	for name, rule := range map[string]fakecli.Rule{
		"plan fails":       fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", freshPlanCall...),
		"new unreadable":   fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", showFreshCall...),
		"gandi-read fails": fakecli.Exact(fakecli.Answer{Exit: 1}, "gcloud", secretCall("gandi-read")...),
		"apply fails":      fakecli.Exact(fakecli.Answer{Exit: 1}, "tofu", applyCall...),
	} {
		t.Run(name, func(t *testing.T) {
			api := githubFake(t)
			res := applyWorkloads(t, stage2Fake(t, rule), api)
			if res.Code != 1 || len(api.Tokens()) < 3 {
				t.Fatalf("exit %d, %d tokens: %s", res.Code, len(api.Tokens()), res.Stderr)
			}
			for _, tok := range api.Tokens() {
				if tok.Revoked != 1 {
					t.Errorf("token %s revoked %d times", tok.Value, tok.Revoked)
				}
			}
		})
	}
}

func TestATokenThatCantBeRevokedIsAWarningPerToken(t *testing.T) {
	api := githubFake(t)
	api.FailRevoke(500)
	res := applyWorkloads(t, stage2Fake(t), api)
	if res.Code != 0 {
		t.Fatalf("exit %d: %s", res.Code, res.Stderr)
	}
	var warnings []string
	for _, l := range strings.Split(res.Stderr, "\n") {
		if strings.HasPrefix(l, "::warning::") {
			warnings = append(warnings, l)
		}
	}
	w := func(module, kind string) string {
		return "::warning::a GitHub token (module " + module + ", " + kind + ") could not be revoked; it expires within the hour"
	}
	wantLines(t, "warnings", warnings, w("labels", "read"), w("planning", "read"), w("repos", "read"), w("labels", "write"))
}

func TestTheWriteAccessSection(t *testing.T) {
	outputs := `{"output_changes":{"units":{"actions":["update"],"before":"a","after":"b"}}}`
	for name, tc := range map[string]struct {
		rules []fakecli.Rule
		want  string
	}{
		"dns and labels": {want: "Write access: dns, labels\nRead access only: planning, repos\n"},
		"none": {rules: []fakecli.Rule{fakecli.Exact(fakecli.Answer{Stdout: outputs}, "tofu", showApprovedCall...),
			fakecli.Exact(fakecli.Answer{Stdout: outputs}, "tofu", showFreshCall...)},
			want: "Write access: none\nRead access only: dns, labels, planning, repos\n"},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyWorkloads(t, stage2Fake(t, tc.rules...), githubFake(t), withEarlierSummary)
			want := earlier + "## Stage 2-workloads: write access\n\n" + tc.want + "\n" +
				"## Stage 2-workloads: applied\n\n" +
				"Apply's own plan of the live objects proposed the same changes as the approved plan, and was applied.\n\n"
			if res.Code != 0 || res.Summary != want {
				t.Errorf("exit %d, run page:\n%s\nwant:\n%s\nstderr %s", res.Code, res.Summary, want, res.Stderr)
			}
		})
	}
}

func TestStagesOtherThan2GetNoModuleCredential(t *testing.T) {
	api := githubFake(t)
	res := applyResman(t, applyFake(t), func(o *clitest.Options) {
		o.Env["KEYRING"] = ring
		o.Env["GITHUB_API_URL"] = api.URL()
		o.Env["GITHUB_REPOSITORY_OWNER"] = "tunnel49"
	})
	if res.Code != 0 || len(api.Requests()) != 0 || strings.Contains(res.Summary, "write access") {
		t.Errorf("exit %d, %d requests, run page %q", res.Code, len(api.Requests()), res.Summary)
	}
}

func TestAWriteAccessSectionThatCantBeWrittenStopsBeforeApplying(t *testing.T) {
	api := githubFake(t)
	res := applyWorkloads(t, stage2Fake(t), api, func(o *clitest.Options) { o.Env["GITHUB_STEP_SUMMARY"] = "/nonexistent/summary" })
	errs := errorsOf(res)
	if res.Code != 1 || len(errs) != 1 || !strings.HasPrefix(errs[0], "::error::nothing was applied to stage 2-workloads: the run page can't be written: ") {
		t.Errorf("exit %d, errors %q", res.Code, errs)
	}
	for _, c := range res.Calls {
		if c.Is("tofu", "apply") {
			t.Errorf("applied")
		}
	}
	for _, tok := range api.Tokens() {
		if tok.Revoked != 1 {
			t.Errorf("token %s revoked %d times", tok.Value, tok.Revoked)
		}
	}
}
