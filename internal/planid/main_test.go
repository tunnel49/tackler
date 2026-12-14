package planid_test

// Unit tests of the command's arguments, settings and results (design.md Decision 6).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
)

const usage = "usage: plan-id check-run | plan-id open <dir>\n"

func runJSON(sha string) string {
	return `{"id":555,"path":".github/workflows/plan.yaml","head_branch":"main","head_sha":"` + sha +
		`","event":"push","status":"completed","conclusion":"success","repository":{"full_name":"tunnel49/tackler"}}`
}

// api serves run 555 at sha and counts requests.
func api(t *testing.T, sha string) (url string, requests *int) {
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		_, _ = w.Write([]byte(runJSON(sha)))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &n
}

func checkEnv(url, output string) []string {
	return []string{"PLAN_ID=555-0123456789abcdef", "GITHUB_REPOSITORY=tunnel49/tackler", "GITHUB_SHA=" + commit,
		"GITHUB_API_URL=" + url, "GITHUB_TOKEN=ghs_example", "GITHUB_OUTPUT=" + output}
}

func outputFile(t *testing.T, initial string) string {
	p := filepath.Join(t.TempDir(), "output")
	if err := os.WriteFile(p, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func read(t *testing.T, p string) string {
	data, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func dropEnv(env []string, name string) []string {
	var out []string
	for _, kv := range env {
		if !strings.HasPrefix(kv, name+"=") {
			out = append(out, kv)
		}
	}
	return out
}

// Scenario: Wrong arguments to plan-id
func TestMainUsage(t *testing.T) {
	url, requests := api(t, commit)
	for _, args := range [][]string{nil, {}, {"seal", "tofu"}, {"check-run", "run.json"}, {"open"}, {"open", "a", "b"},
		{"-h"}, {"--help"}, {"open", "-x"}, {"check-run", "-v"}, {"-check-run"}} {
		out := outputFile(t, "")
		var stdout, stderr bytes.Buffer
		if code := planid.Main("", args, checkEnv(url, out), &stdout, &stderr); code != 2 || stderr.String() != usage || stdout.Len() != 0 {
			t.Errorf("%q: exit %d, stderr %q", args, code, stderr.String())
		}
		if read(t, out) != "" {
			t.Errorf("%q wrote outputs", args)
		}
	}
	if *requests != 0 {
		t.Errorf("%d requests", *requests)
	}
}

// Scenario: An acceptable run is accepted
func TestMainCheckRunAccepts(t *testing.T) {
	url, requests := api(t, commit)
	out := outputFile(t, "earlier=kept\n")
	var stdout, stderr bytes.Buffer
	code := planid.Main("", []string{"check-run"}, checkEnv(url, out), &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 || stdout.String() != "Plan run 555 is a finished plan of main at aaaabbbbcccc.\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if got := read(t, out); got != "earlier=kept\nrun=555\n" {
		t.Errorf("output %q", got)
	}
	if *requests != 1 {
		t.Errorf("%d requests", *requests)
	}
}

// Scenarios: Main has moved since the plan; A refused check reports nothing
func TestMainCheckRunRefuses(t *testing.T) {
	url, _ := api(t, otherCommit)
	out := outputFile(t, "earlier=kept\n")
	var stdout, stderr bytes.Buffer
	code := planid.Main("", []string{"check-run"}, checkEnv(url, out), &stdout, &stderr)
	want := "::error::main has moved since plan run 555 (planned at 111122223333, main is now at aaaabbbbcccc): run Setup · Plan again and apply its new plan ID\n"
	if code != 1 || stderr.String() != want || stdout.Len() != 0 {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if got := read(t, out); got != "earlier=kept\n" {
		t.Errorf("output %q", got)
	}
}

// Scenario: A setting is missing
func TestMainNamesEverySettingProblemTogether(t *testing.T) {
	url, requests := api(t, commit)
	cases := map[string]struct {
		args []string
		env  []string
		want []string
	}{
		"check, all missing": {[]string{"check-run"}, nil,
			[]string{"missing settings: PLAN_ID, GITHUB_REPOSITORY, GITHUB_SHA, GITHUB_API_URL, GITHUB_TOKEN, GITHUB_OUTPUT"}},
		"check, malformed": {[]string{"check-run"}, append(dropEnv(dropEnv(checkEnv(url, "/dev/null"), "GITHUB_TOKEN"), "PLAN_ID"),
			"PLAN_ID=x", "GITHUB_REPOSITORY=tackler", "GITHUB_SHA=main", "GITHUB_API_URL=api.github.com"),
			[]string{"missing settings: GITHUB_TOKEN", `"x" is not a plan ID`, `GITHUB_REPOSITORY is not <owner>/<name>: "tackler"`,
				`GITHUB_SHA is not a commit (40 or 64 lower-case hex digits): "main"`, `GITHUB_API_URL is not an http or https URL: "api.github.com"`}},
		"check, file URL": {[]string{"check-run"}, append(checkEnv(url, "/dev/null"), "GITHUB_API_URL=file:///etc"),
			[]string{`GITHUB_API_URL is not an http or https URL: "file:///etc"`}},
		"open, all missing": {[]string{"open", "fetched"}, nil, []string{"missing settings: PLAN_ID, GITHUB_SHA, GITHUB_OUTPUT"}},
		"open, malformed": {[]string{"open", "fetched"}, []string{"PLAN_ID=x", "GITHUB_SHA=main", "GITHUB_OUTPUT=/dev/null"},
			[]string{`"x" is not a plan ID`, `GITHUB_SHA is not a commit`}},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := planid.Main("", tc.args, tc.env, &stdout, &stderr)
			lines := strings.Split(strings.TrimSuffix(stderr.String(), "\n"), "\n")
			if code != 1 || len(lines) != 1 || !strings.HasPrefix(lines[0], "::error::") {
				t.Fatalf("exit %d, stderr %q", code, stderr.String())
			}
			for _, w := range tc.want {
				if !strings.Contains(lines[0], w) {
					t.Errorf("%q does not contain %q", lines[0], w)
				}
			}
		})
	}
	if *requests != 0 {
		t.Errorf("%d requests", *requests)
	}
}

// Scenario: Outputs of an opened plan
func TestMainOpenReports(t *testing.T) {
	id := openDir(t, fetched(), nil)
	out := outputFile(t, "earlier=kept\n")
	var stdout, stderr bytes.Buffer
	code := planid.Main("", []string{"open", "fetched"}, []string{"PLAN_ID=" + strings.ToUpper(id) + " ", "GITHUB_SHA=" + commit, "GITHUB_OUTPUT=" + out}, &stdout, &stderr)
	if code != 0 || stderr.Len() != 0 || stdout.String() != "Plan "+id+" matches its files.\n" {
		t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
	}
	if got := read(t, out); got != "earlier=kept\nstage=1-resman\nstate-generation=1700000000000002\nmodules=labels,repos\noperations=\n" {
		t.Errorf("output %q", got)
	}
}

// Scenario: A refused open reports and places nothing
func TestMainOpenRefuses(t *testing.T) {
	id := openDir(t, with(fetched(), "1-resman/plan.tfplan", "changed"), nil)
	out := outputFile(t, "")
	var stdout, stderr bytes.Buffer
	code := planid.Main("", []string{"open", "fetched"}, []string{"PLAN_ID=" + id, "GITHUB_SHA=" + otherCommit, "GITHUB_OUTPUT=" + out}, &stdout, &stderr)
	if code != 1 || !strings.HasPrefix(stderr.String(), "::error::the sealed plan was planned at") || read(t, out) != "" {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
	untouched(t)
}

// Scenario: The operations of an opened plan
func TestMainOpenReportsTheOperations(t *testing.T) {
	record := strings.Replace(goodRecord, "  ]\n}", "  ],\n  \"operations\": [\n    \"untaint google_folder.units\",\n    \"forget google_folder.old\"\n  ]\n}", 1)
	id := openDir(t, with(fetched(), "plan-meta.json", record), nil)
	out := outputFile(t, "")
	var stdout, stderr bytes.Buffer
	code := planid.Main("", []string{"open", "fetched"}, []string{"PLAN_ID=" + id, "GITHUB_SHA=" + commit, "GITHUB_OUTPUT=" + out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if got := read(t, out); !strings.Contains(got, "\noperations=untaint google_folder.units; forget google_folder.old\n") {
		t.Errorf("output %q", got)
	}
}
