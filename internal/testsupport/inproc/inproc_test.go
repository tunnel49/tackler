package inproc_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

func TestCallsInAFreshWorkingDirectoryWithOnlyTheGivenEnvironment(t *testing.T) {
	t.Setenv("INPROC_INHERITED", "leak")
	var gotDir string
	var gotEnv []string
	res := inproc.Invoke(t, inproc.Invocation{Env: map[string]string{"X": "1"}}, func(dir string, env []string, stdout, stderr io.Writer) int {
		gotDir, gotEnv = dir, env
		entries, _ := os.ReadDir(dir)
		fmt.Fprintf(stdout, "entries=%d\n", len(entries))
		fmt.Fprintln(stderr, "err")
		for _, kv := range env {
			k, v, _ := strings.Cut(kv, "=")
			if k == "GITHUB_OUTPUT" || k == "GITHUB_STEP_SUMMARY" {
				if err := os.WriteFile(v, []byte(k+"\n"), 0o644); err != nil {
					t.Fatal(err)
				}
			}
		}
		return 3
	})
	if res.Code != 3 || res.Stdout != "entries=0\n" || res.Stderr != "err\n" {
		t.Errorf("result = %+v", res)
	}
	if gotDir != res.Dir || !filepath.IsAbs(gotDir) {
		t.Errorf("dir = %q, result dir %q", gotDir, res.Dir)
	}
	var names []string
	for _, kv := range gotEnv {
		k, v, _ := strings.Cut(kv, "=")
		names = append(names, k)
		if (k == "GITHUB_OUTPUT" || k == "GITHUB_STEP_SUMMARY") && strings.HasPrefix(v, res.Dir) {
			t.Errorf("%s lies inside the working directory", k)
		}
	}
	sort.Strings(names)
	if strings.Join(names, " ") != "GITHUB_OUTPUT GITHUB_STEP_SUMMARY X" {
		t.Errorf("environment = %q", gotEnv)
	}
	if res.Output != "GITHUB_OUTPUT\n" || res.Summary != "GITHUB_STEP_SUMMARY\n" {
		t.Errorf("output = %q, summary = %q", res.Output, res.Summary)
	}
}

func TestMakesDirsFilesAndInitialResultsThenPrepares(t *testing.T) {
	abs := filepath.Join(t.TempDir(), "elsewhere")
	res := inproc.Invoke(t, inproc.Invocation{
		Dirs:    []string{"a/b", abs},
		Files:   map[string]string{"c/d.txt": "content"},
		Output:  "o\n",
		Summary: "s\n",
		Prepare: func(t testing.TB, dir string) {
			if err := os.WriteFile(filepath.Join(dir, "prepared"), nil, 0o644); err != nil {
				t.Fatal(err)
			}
		},
	}, func(string, []string, io.Writer, io.Writer) int { return 0 })
	for _, p := range []string{"a/b", "c/d.txt", "prepared"} {
		if !res.Exists(p) {
			t.Errorf("%s missing", p)
		}
	}
	if _, err := os.Stat(abs); err != nil {
		t.Errorf("absolute dir: %v", err)
	}
	if data, _ := os.ReadFile(res.Path("c/d.txt")); string(data) != "content" {
		t.Errorf("c/d.txt = %q", data)
	}
	if res.Output != "o\n" || res.Summary != "s\n" {
		t.Errorf("output = %q, summary = %q", res.Output, res.Summary)
	}
	if res.Rel(res.Path("a/b")) != "a/b" || res.Rel(res.Dir) != "." {
		t.Errorf("Rel = %q %q", res.Rel(res.Path("a/b")), res.Rel(res.Dir))
	}
}

func TestUnsetRemovesEvenTheResultsFiles(t *testing.T) {
	res := inproc.Invoke(t, inproc.Invocation{Env: map[string]string{"X": "1"}, Unset: []string{"X", "GITHUB_OUTPUT"}},
		func(_ string, env []string, stdout, _ io.Writer) int {
			fmt.Fprint(stdout, strings.Join(env, ","))
			return 0
		})
	if strings.Contains(res.Stdout, "X=") || strings.Contains(res.Stdout, "GITHUB_OUTPUT=") || !strings.Contains(res.Stdout, "GITHUB_STEP_SUMMARY=") {
		t.Errorf("environment = %q", res.Stdout)
	}
}

func TestCallsAreTheFakesRecordedCalls(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "hi\n"}, "gcloud", "probe"))
	res := inproc.Invoke(t, inproc.Invocation{Fake: f}, func(dir string, env []string, stdout, stderr io.Writer) int {
		r, err := f.Runner().Run(run.Command{Name: "gcloud", Args: []string{"probe"}, Dir: dir, Env: env, Stdout: stdout})
		if err != nil {
			t.Fatal(err)
		}
		return r.Code
	})
	if res.Code != 0 || res.Stdout != "hi\n" || len(res.Calls) != 1 || res.Calls[0].Line() != "gcloud probe" || res.Calls[0].Dir != res.Dir {
		t.Errorf("result = %+v", res)
	}
}
