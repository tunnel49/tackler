package clitest_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/clitest"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const probe = "./internal/testsupport/clitest/testdata/probe"

func lines(s, prefix string) []string {
	var out []string
	for _, l := range strings.Split(s, "\n") {
		if strings.HasPrefix(l, prefix) {
			out = append(out, strings.TrimPrefix(l, prefix))
		}
	}
	return out
}

func env(res clitest.Result) map[string]string {
	m := map[string]string{}
	for _, kv := range lines(res.Stdout, "env=") {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return m
}

func TestRunsInAFreshWorkingDirectoryWithOnlyTheGivenEnvironment(t *testing.T) {
	t.Setenv("CLITEST_INHERITED", "leak")
	f := fakecli.New(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "from-gcloud\n"}, "gcloud", "probe"))
	res := clitest.Run(t, f, clitest.Options{Package: probe, Args: []string{"a", "b"}, Env: map[string]string{"X": "1"}})

	if res.Code != 0 {
		t.Fatalf("exit code = %d, stderr: %s", res.Code, res.Stderr)
	}
	if got := lines(res.Stdout, "dir="); len(got) != 1 || got[0] != res.Dir {
		t.Errorf("dir = %q, want %q", got, res.Dir)
	}
	if entries, _ := os.ReadDir(res.Dir); len(entries) != 0 {
		t.Errorf("working directory not fresh: %v", entries)
	}
	e := env(res)
	want := map[string]string{
		"X":                   "1",
		"PATH":                f.BinDir(),
		"GITHUB_OUTPUT":       e["GITHUB_OUTPUT"],
		"GITHUB_STEP_SUMMARY": e["GITHUB_STEP_SUMMARY"],
	}
	if len(e) != len(want) {
		t.Errorf("environment = %v, want only %v", e, want)
	}
	for k, v := range want {
		if e[k] != v {
			t.Errorf("%s = %q, want %q", k, e[k], v)
		}
	}
	if e["GITHUB_OUTPUT"] == "" || e["GITHUB_STEP_SUMMARY"] == "" || e["GITHUB_OUTPUT"] == e["GITHUB_STEP_SUMMARY"] {
		t.Errorf("GITHUB_OUTPUT/GITHUB_STEP_SUMMARY not two temp files: %v", e)
	}
	if strings.HasPrefix(e["GITHUB_OUTPUT"], res.Dir) {
		t.Error("GITHUB_OUTPUT lies inside the working directory")
	}
	if res.Stderr != "args=a b\n" {
		t.Errorf("stderr = %q", res.Stderr)
	}
	if !strings.Contains(res.Stdout, "from-gcloud\n") {
		t.Errorf("fake gcloud not found on PATH; stdout = %q", res.Stdout)
	}
	if res.Output != "GITHUB_OUTPUT:a b\n" || res.Summary != "GITHUB_STEP_SUMMARY:a b\n" {
		t.Errorf("output = %q, summary = %q", res.Output, res.Summary)
	}
	if len(res.Calls) != 1 || res.Calls[0].Line() != "gcloud probe" || res.Calls[0].Dir != res.Dir {
		t.Errorf("calls = %+v", res.Calls)
	}
}

func TestReturnsTheExitCode(t *testing.T) {
	f := fakecli.New(t)
	res := clitest.Run(t, f, clitest.Options{Package: probe, Env: map[string]string{"EXIT_CODE": "3"}})
	if res.Code != 3 {
		t.Errorf("exit code = %d, want 3", res.Code)
	}
	if len(res.Calls) != 1 || !res.Calls[0].Unscripted {
		t.Errorf("unscripted call not recorded: %+v", res.Calls)
	}
}

func TestCreatesDirsFilesAndInitialResults(t *testing.T) {
	f := fakecli.New(t)
	res := clitest.Run(t, f, clitest.Options{
		Package: probe,
		Args:    []string{"x"},
		Dirs:    []string{"tofu/1-resman"},
		Files:   map[string]string{"tofu/2-workloads/plan.tfplan": "old"},
		Output:  "earlier=1\n",
		Summary: "# Earlier\n",
	})
	if info, err := os.Stat(res.Path("tofu/1-resman")); err != nil || !info.IsDir() {
		t.Errorf("tofu/1-resman not created: %v", err)
	}
	if !res.Exists("tofu/2-workloads/plan.tfplan") || res.Exists("tofu/nothing") {
		t.Error("Exists is wrong")
	}
	if data, _ := os.ReadFile(res.Path("tofu/2-workloads/plan.tfplan")); string(data) != "old" {
		t.Errorf("file content = %q", data)
	}
	if res.Output != "earlier=1\nGITHUB_OUTPUT:x\n" || res.Summary != "# Earlier\nGITHUB_STEP_SUMMARY:x\n" {
		t.Errorf("output = %q, summary = %q", res.Output, res.Summary)
	}
	if got := res.Rel(filepath.Join(res.Dir, "tofu", "1-resman")); got != "tofu/1-resman" {
		t.Errorf("Rel = %q", got)
	}
	if got := res.Rel(res.Dir); got != "." {
		t.Errorf("Rel of the working directory = %q", got)
	}
}

func TestEnvOverridesAndUnsetRemoves(t *testing.T) {
	f := fakecli.New(t)
	res := clitest.Run(t, f, clitest.Options{
		Package: probe,
		Env:     map[string]string{"GITHUB_OUTPUT": "", "Y": "2"},
		Unset:   []string{"GITHUB_STEP_SUMMARY", "Y"},
	})
	e := env(res)
	if v, ok := e["GITHUB_OUTPUT"]; !ok || v != "" {
		t.Errorf("GITHUB_OUTPUT = %q, %v; want set and empty", v, ok)
	}
	if _, ok := e["GITHUB_STEP_SUMMARY"]; ok {
		t.Error("GITHUB_STEP_SUMMARY still set")
	}
	if _, ok := e["Y"]; ok {
		t.Error("Y still set")
	}
	if res.Output != "" || res.Summary != "" {
		t.Errorf("results written: %q, %q", res.Output, res.Summary)
	}
}

func TestBuildsOnceAndReportsAFailedBuild(t *testing.T) {
	p1, err := clitest.Build(probe)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := clitest.Build(probe)
	if err != nil || p1 != p2 {
		t.Errorf("second build gave %q, %v; want %q", p2, err, p1)
	}
	if _, err := clitest.Build("./cmd/clitest-does-not-exist"); err == nil {
		t.Error("building a missing command succeeded")
	}
}

func TestPrepareRunsInTheWorkingDirectoryAfterDirsAndFiles(t *testing.T) {
	f := fakecli.New(t)
	source := t.TempDir()
	if err := os.WriteFile(filepath.Join(source, "plan.tfplan"), []byte{0, 1, 2, 0xff}, 0o644); err != nil {
		t.Fatal(err)
	}
	var seen string
	res := clitest.Run(t, f, clitest.Options{
		Package: probe,
		Dirs:    []string{"fetched"},
		Files:   map[string]string{"fetched/plan-meta.json": "{}"},
		Prepare: func(t testing.TB, dir string) {
			seen = dir
			if _, err := os.Stat(filepath.Join(dir, "fetched", "plan-meta.json")); err != nil {
				t.Errorf("Files not written before Prepare: %v", err)
			}
			data, err := os.ReadFile(filepath.Join(source, "plan.tfplan"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "fetched", "copy.tfplan"), data, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink("copy.tfplan", filepath.Join(dir, "fetched", "link.tfplan")); err != nil {
				t.Fatal(err)
			}
		},
	})
	if seen != res.Dir {
		t.Errorf("Prepare got %q, want the working directory %q", seen, res.Dir)
	}
	if got := lines(res.Stdout, "dir="); len(got) != 1 || got[0] != res.Dir {
		t.Errorf("the command ran in %q, want %q", got, res.Dir)
	}
	if data, _ := os.ReadFile(res.Path("fetched/copy.tfplan")); string(data) != "\x00\x01\x02\xff" {
		t.Errorf("copied file = %q", data)
	}
	if target, err := os.Readlink(res.Path("fetched/link.tfplan")); err != nil || target != "copy.tfplan" {
		t.Errorf("link = %q, %v", target, err)
	}
}

func TestPrepareRunsBeforeTheCommand(t *testing.T) {
	f := fakecli.New(t)
	res := clitest.Run(t, f, clitest.Options{
		Package: probe,
		Files:   map[string]string{"gone": "x"},
		Prepare: func(t testing.TB, dir string) {
			if err := os.Remove(filepath.Join(dir, "gone")); err != nil {
				t.Fatal(err)
			}
			// The probe runs `gcloud probe`; no call may be recorded yet.
			if calls := f.Calls(t); len(calls) != 0 {
				t.Errorf("the command ran before Prepare: %+v", calls)
			}
		},
	})
	if res.Exists("gone") {
		t.Error("the file Prepare removed exists")
	}
	if len(res.Calls) != 1 {
		t.Errorf("the command did not run after Prepare: calls %+v", res.Calls)
	}
}
