package fakecli_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// run calls program through the fake's runner in dir with env, and returns stdout, stderr
// and the exit code.
func run(t *testing.T, f *fakecli.Fake, dir string, env []string, program string, args ...string) (string, string, int) {
	t.Helper()
	res, err := f.Runner().Run(cmdrun.Command{Name: program, Args: args, Dir: dir, Env: env})
	if err != nil {
		t.Fatalf("running %s: %v", program, err)
	}
	return res.Stdout, res.Stderr, res.Code
}

func TestUnscriptedCallExits99AndIsRecorded(t *testing.T) {
	f := fakecli.InProcess(t)
	dir := t.TempDir()
	stdout, stderr, code := run(t, f, dir, nil, "gcloud", "storage", "rm", "gs://x")
	if code != fakecli.UnscriptedExit {
		t.Errorf("exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
	if !bytes.Contains([]byte(stderr), []byte("gcloud storage rm gs://x")) {
		t.Errorf("stderr = %q, want it to name the call", stderr)
	}
	calls := f.Calls(t)
	if len(calls) != 1 || !calls[0].Unscripted || calls[0].Line() != "gcloud storage rm gs://x" {
		t.Errorf("calls = %+v, want one unscripted gcloud storage rm gs://x", calls)
	}
}

func TestExactRuleAnswers(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "out\n", Stderr: "err\n", Exit: 2}, "tofu", "plan", "-x"))
	stdout, stderr, code := run(t, f, t.TempDir(), nil, "tofu", "plan", "-x")
	if stdout != "out\n" || stderr != "err\n" || code != 2 {
		t.Errorf("got (%q, %q, %d), want (\"out\\n\", \"err\\n\", 2)", stdout, stderr, code)
	}
}

func TestExactRuleDoesNotMatchOtherArgv(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{}, "tofu", "plan"))
	if _, _, code := run(t, f, t.TempDir(), nil, "tofu", "plan", "-extra"); code != fakecli.UnscriptedExit {
		t.Errorf("longer argv: exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
	if _, _, code := run(t, f, t.TempDir(), nil, "tofu"); code != fakecli.UnscriptedExit {
		t.Errorf("shorter argv: exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
	if _, _, code := run(t, f, t.TempDir(), nil, "gcloud", "plan"); code != fakecli.UnscriptedExit {
		t.Errorf("other program: exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
}

func TestPrefixRuleMatchesLongerArgv(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "yes"}, "gcloud", "auth"))
	stdout, _, code := run(t, f, t.TempDir(), nil, "gcloud", "auth", "list", "--x")
	if stdout != "yes" || code != 0 {
		t.Errorf("got (%q, %d), want (\"yes\", 0)", stdout, code)
	}
	if _, _, code := run(t, f, t.TempDir(), nil, "gcloud", "storage"); code != fakecli.UnscriptedExit {
		t.Errorf("non-matching prefix: exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
}

func TestFirstMatchingRuleWins(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "first"}, "tofu", "init"))
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "second"}, "tofu"))
	if stdout, _, _ := run(t, f, t.TempDir(), nil, "tofu", "init"); stdout != "first" {
		t.Errorf("stdout = %q, want first", stdout)
	}
	if stdout, _, _ := run(t, f, t.TempDir(), nil, "tofu", "show"); stdout != "second" {
		t.Errorf("stdout = %q, want second", stdout)
	}
}

func TestAnswerCreatesFilesInTheCallsDirectory(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Files: map[string]string{"plan.tfplan": "saved", "sub/x": "y"}}, "tofu", "plan"))
	dir := t.TempDir()
	if _, _, code := run(t, f, dir, nil, "tofu", "plan"); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	for name, want := range map[string]string{"plan.tfplan": "saved", "sub/x": "y"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", name, got, err, want)
		}
	}
}

func TestRecordsArgvDirectoryAndEnvironmentInOrder(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{}, "gcloud"), fakecli.Prefix(fakecli.Answer{}, "tofu"))
	dir1, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir2, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	run(t, f, dir1, []string{"A=1", "B=two=2"}, "gcloud", "auth", "list")
	run(t, f, dir2, []string{"C="}, "tofu", "init", "-input=false")

	calls := f.Calls(t)
	if len(calls) != 2 {
		t.Fatalf("got %d calls, want 2", len(calls))
	}
	if calls[0].Program != "gcloud" || !reflect.DeepEqual(calls[0].Args, []string{"auth", "list"}) || calls[0].Dir != dir1 {
		t.Errorf("first call = %+v", calls[0])
	}
	if !reflect.DeepEqual(calls[0].Env, []string{"A=1", "B=two=2"}) {
		t.Errorf("first call env = %q", calls[0].Env)
	}
	if v, ok := calls[0].Getenv("B"); !ok || v != "two=2" {
		t.Errorf("Getenv(B) = %q, %v", v, ok)
	}
	if _, ok := calls[0].Getenv("C"); ok {
		t.Error("Getenv(C) found a variable that was not set")
	}
	if calls[1].Line() != "tofu init -input=false" || calls[1].Dir != dir2 || calls[1].Unscripted {
		t.Errorf("second call = %+v", calls[1])
	}
	if v, ok := calls[1].Getenv("C"); !ok || v != "" {
		t.Errorf("Getenv(C) = %q, %v; want empty and set", v, ok)
	}
	if !calls[1].Is("tofu", "init") || calls[1].Is("tofu", "plan") || calls[1].Is("gcloud") {
		t.Error("Is does not match on program and argv prefix")
	}
}

func TestNoArgumentsRecordedAsEmpty(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{}, "tofu"))
	if _, _, code := run(t, f, t.TempDir(), nil, "tofu"); code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	calls := f.Calls(t)
	if len(calls) != 1 || len(calls[0].Args) != 0 || calls[0].Line() != "tofu" {
		t.Errorf("calls = %+v", calls)
	}
}

func TestLookupReturnsRepeatedValues(t *testing.T) {
	c := fakecli.Call{Env: []string{"X=1", "Y=2", "X=3"}}
	if got := c.Lookup("X"); !reflect.DeepEqual(got, []string{"1", "3"}) {
		t.Errorf("Lookup(X) = %q", got)
	}
	if v, _ := c.Getenv("X"); v != "3" {
		t.Errorf("Getenv(X) = %q, want the last value", v)
	}
}

func TestNoCallsGivesNothing(t *testing.T) {
	f := fakecli.InProcess(t)
	if calls := f.Calls(t); len(calls) != 0 {
		t.Errorf("calls = %+v, want none", calls)
	}
}

func TestFakesAreIndependent(t *testing.T) {
	a := fakecli.InProcess(t)
	b := fakecli.InProcess(t)
	a.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "a"}, "tofu"))
	if _, _, code := run(t, b, t.TempDir(), nil, "tofu"); code != fakecli.UnscriptedExit {
		t.Errorf("b answered with a's script: exit code %d", code)
	}
	if len(a.Calls(t)) != 0 || len(b.Calls(t)) != 1 {
		t.Error("calls recorded in the wrong fake")
	}
}

func TestRuleMatches(t *testing.T) {
	r := fakecli.Rule{Program: "tofu", Args: []string{"plan"}, Prefix: true}
	if !r.Matches("tofu", []string{"plan", "-x"}, "/") || r.Matches("tofu", []string{"show"}, "/") || r.Matches("gcloud", []string{"plan"}, "/") {
		t.Error("prefix rule matches wrongly")
	}
	r.Prefix = false
	if !r.Matches("tofu", []string{"plan"}, "/") || r.Matches("tofu", []string{"plan", "-x"}, "/") {
		t.Error("exact rule matches wrongly")
	}
}

func TestDirRuleMatchesOnlyInThatDirectory(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t,
		fakecli.Prefix(fakecli.Answer{Stdout: "resman"}, "tofu", "plan").In("tofu/1-resman"),
		fakecli.Prefix(fakecli.Answer{Stdout: "workloads"}, "tofu", "plan").In("tofu/2-workloads"),
	)
	work := t.TempDir()
	for _, d := range []string{"tofu/1-resman", "tofu/2-workloads", "tofu/11-resman", "x/1-resman", "tofu/1-resman/sub"} {
		if err := os.MkdirAll(filepath.Join(work, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for dir, want := range map[string]string{
		"tofu/1-resman":    "resman",
		"tofu/2-workloads": "workloads",
	} {
		stdout, _, code := run(t, f, filepath.Join(work, dir), nil, "tofu", "plan", "-x")
		if stdout != want || code != 0 {
			t.Errorf("in %s: got (%q, %d), want (%q, 0)", dir, stdout, code, want)
		}
	}
	for _, dir := range []string{"tofu/11-resman", "x/1-resman", "tofu/1-resman/sub", "."} {
		if _, _, code := run(t, f, filepath.Join(work, dir), nil, "tofu", "plan"); code != fakecli.UnscriptedExit {
			t.Errorf("in %s: exit code = %d, want %d (no rule for this directory)", dir, code, fakecli.UnscriptedExit)
		}
	}
}

func TestDirRuleStillMatchesOnProgramAndArgv(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "yes"}, "tofu", "init").In("tofu/0-bootstrap"))
	dir := filepath.Join(t.TempDir(), "tofu", "0-bootstrap")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if stdout, _, code := run(t, f, dir, nil, "tofu", "init"); stdout != "yes" || code != 0 {
		t.Errorf("got (%q, %d), want (\"yes\", 0)", stdout, code)
	}
	if _, _, code := run(t, f, dir, nil, "tofu", "init", "-x"); code != fakecli.UnscriptedExit {
		t.Errorf("other argv: exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
	if _, _, code := run(t, f, dir, nil, "gcloud", "init"); code != fakecli.UnscriptedExit {
		t.Errorf("other program: exit code = %d, want %d", code, fakecli.UnscriptedExit)
	}
}

func TestRuleWithoutDirMatchesAnywhere(t *testing.T) {
	r := fakecli.Rule{Program: "tofu", Args: []string{"plan"}}
	for _, dir := range []string{"/", "/a/tofu/1-resman", "/b"} {
		if !r.Matches("tofu", []string{"plan"}, dir) {
			t.Errorf("rule without Dir does not match in %s", dir)
		}
	}
}

func TestRuleMatchesDir(t *testing.T) {
	r := fakecli.Exact(fakecli.Answer{}, "tofu", "plan").In("tofu/1-resman")
	if r.Dir != "tofu/1-resman" {
		t.Errorf("In set Dir = %q", r.Dir)
	}
	for dir, want := range map[string]bool{
		"/w/tofu/1-resman":     true,
		"/w/tofu/1-resman/":    true,
		"tofu/1-resman":        true,
		"/w/tofu/11-resman":    false,
		"/w/xtofu/1-resman":    false,
		"/w/tofu/1-resman/sub": false,
		"/w/tofu":              false,
	} {
		if got := r.Matches("tofu", []string{"plan"}, dir); got != want {
			t.Errorf("Matches in %q = %v, want %v", dir, got, want)
		}
	}
	if r.Matches("tofu", []string{"show"}, "/w/tofu/1-resman") {
		t.Error("Dir rule matches other argv")
	}
}

func TestRuleMatchesTheLastArgument(t *testing.T) {
	r := fakecli.Prefix(fakecli.Answer{}, "tofu", "untaint").Ending("b.c")
	for args, want := range map[string]bool{
		"untaint b.c":           true,
		"untaint -no-color b.c": true,
		"untaint a.b":           false,
		"untaint b.c a.b":       false,
		"show b.c":              false,
	} {
		if got := r.Matches("tofu", strings.Fields(args), "/w"); got != want {
			t.Errorf("Matches %q = %v, want %v", args, got, want)
		}
	}
}

func TestArgFilesWritesThePathAnArgumentNames(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{ArgFiles: map[string]string{"--signature-file=": "sig-key"}}, "gcloud", "kms", "asymmetric-sign"))
	dir := t.TempDir()
	abs := filepath.Join(t.TempDir(), "out", "signature")
	if err := os.MkdirAll(filepath.Dir(abs), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, stderr, code := run(t, f, dir, nil, "gcloud", "kms", "asymmetric-sign", "--key=k", "--signature-file="+abs, "--input-file=in"); code != 0 {
		t.Fatalf("exit code = %d, stderr %q", code, stderr)
	}
	if got, err := os.ReadFile(abs); err != nil || string(got) != "sig-key" {
		t.Errorf("absolute path holds (%q, %v), want sig-key", got, err)
	}
	if _, stderr, code := run(t, f, dir, nil, "gcloud", "kms", "asymmetric-sign", "--signature-file=sig"); code != 0 {
		t.Fatalf("exit code = %d, stderr %q", code, stderr)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "sig")); err != nil || string(got) != "sig-key" {
		t.Errorf("relative path holds (%q, %v), want sig-key in the call's directory", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "in")); err == nil {
		t.Errorf("an argument without a matching prefix got a file")
	}
}

func TestArgFilesWritesNothingWithoutTheArgument(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "ok", ArgFiles: map[string]string{"--signature-file=": "sig-key"}}, "gcloud", "kms"))
	dir := t.TempDir()
	stdout, _, code := run(t, f, dir, nil, "gcloud", "kms", "keys", "list")
	if stdout != "ok" || code != 0 {
		t.Errorf("got (%q, %d), want (ok, 0)", stdout, code)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("files written: %v", entries)
	}
}

// Scenario: A whole-policy call fails under test
// (openspec/specs/object-writes/spec.md; design.md,
// Decision 4: the stand-in gcloud refuses set-iam-policy before any scripted rule.)
func TestAWholePolicyCallFailsUnderTest(t *testing.T) {
	for _, args := range [][]string{
		{"projects", "set-iam-policy", "example-seed", "policy.json"},
		{"organizations", "set-iam-policy", "123", "policy.json", "--format=json"},
		{"storage", "buckets", "set-iam-policy", "gs://example-state", "policy.json"},
		{"kms", "keys", "set-iam-policy", "key-1", "policy.json", "--keyring=ring", "--location=europe-west1"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			f := fakecli.InProcess(t)
			scripted := fakecli.Answer{Stdout: "scripted answer\n"}
			f.Answer(t,
				fakecli.Exact(scripted, "gcloud", args...),
				fakecli.Prefix(scripted, "gcloud", args[0]),
				fakecli.Prefix(scripted, "gcloud"),
			)
			stdout, stderr, code := run(t, f, t.TempDir(), nil, "gcloud", args...)
			if code != fakecli.RefusedExit {
				t.Errorf("exit code = %d, want %d (RefusedExit)", code, fakecli.RefusedExit)
			}
			if strings.Contains(stdout, "scripted answer") {
				t.Errorf("stdout = %q: the scripted answer was given, want the call refused", stdout)
			}
			if !strings.Contains(stderr, "set-iam-policy") || !strings.Contains(stderr, "object-writes") {
				t.Errorf("stderr = %q, want it to name set-iam-policy and the rule (spec object-writes)", stderr)
			}
			calls := f.Calls(t)
			if len(calls) != 1 {
				t.Fatalf("calls = %+v, want one", calls)
			}
			want := strings.Join(append([]string{"gcloud"}, args...), " ")
			if calls[0].Line() != want || !calls[0].Refused {
				t.Errorf("call = %+v, want %q recorded as refused", calls[0], want)
			}
		})
	}
}

// Scenario: A whole-policy call fails under test
// (a per-item call is not refused: the scripted answer is given.)
func TestAWholePolicyCallFailsUnderTestNotAPerItemCall(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "added\n"}, "gcloud", "projects"))
	stdout, _, code := run(t, f, t.TempDir(), nil, "gcloud", "projects", "add-iam-policy-binding", "example-seed", "--member=user:a@example.com", "--role=roles/viewer")
	if code != 0 || stdout != "added\n" {
		t.Errorf("exit %d, stdout %q; want the scripted answer", code, stdout)
	}
	if calls := f.Calls(t); len(calls) != 1 || calls[0].Refused {
		t.Errorf("calls = %+v, want one call not refused", calls)
	}
}

// extract unpacks a .tar.gz into a fresh directory with the standard library only, and
// returns the directory and the names of the entries it held.
func extract(t *testing.T, archive []byte) (string, []string) {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		t.Fatalf("not a gzip stream: %v", err)
	}
	tr := tar.NewReader(zr)
	dir := t.TempDir()
	var names []string
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("not a tar archive: %v", err)
		}
		names = append(names, h.Name)
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, filepath.Base(h.Name)), data, os.FileMode(h.Mode).Perm()); err != nil {
			t.Fatal(err)
		}
	}
	return dir, names
}

func TestTofuArchiveHoldsTofuAtItsRootWithItsSHA256(t *testing.T) {
	archive, sum := fakecli.TofuArchive(t)
	want := sha256.Sum256(archive)
	if sum != hex.EncodeToString(want[:]) {
		t.Errorf("sha256 = %s, want %x", sum, want)
	}
	dir, names := extract(t, archive)
	if !reflect.DeepEqual(names, []string{"tofu"}) {
		t.Errorf("archive entries = %v, want only tofu", names)
	}
	info, err := os.Stat(filepath.Join(dir, "tofu"))
	if err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("tofu is not an executable file: %v %v", info, err)
	}
	if data, _ := os.ReadFile(filepath.Join(dir, "tofu")); string(data) != fakecli.StandInTofu {
		t.Errorf("tofu = %q, want StandInTofu", data)
	}
}

func TestTofuFromTheArchiveIsAnsweredByTheRunnerByItsBaseName(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "planned\n", Exit: 3}, "tofu", "plan"))
	archive, _ := fakecli.TofuArchive(t)
	dir, _ := extract(t, archive)
	work := t.TempDir()
	res, err := f.Runner().Run(cmdrun.Command{Name: filepath.Join(dir, "tofu"), Args: []string{"plan", "-out=x"}, Dir: work, Env: []string{"A=1"}})
	if err != nil || res.Code != 3 || res.Stdout != "planned\n" {
		t.Fatalf("%+v %v; want the scripted answer (exit 3)", res, err)
	}
	calls := f.Calls(t)
	if len(calls) != 1 || calls[0].Line() != "tofu plan -out=x" || calls[0].Dir != work {
		t.Fatalf("calls = %+v, want one tofu plan -out=x in %s", calls, work)
	}
	if v, _ := calls[0].Getenv("A"); v != "1" {
		t.Errorf("the call's environment = %v, want the one it was given", calls[0].Env)
	}
}

func TestTofuArchiveIsTheSameEachTime(t *testing.T) {
	a, sa := fakecli.TofuArchive(t)
	b, sb := fakecli.TofuArchive(t)
	if !bytes.Equal(a, b) || sa != sb {
		t.Errorf("two archives differ")
	}
}

// --- The Runner with a command and its output streams ---

func TestRunnerAnswersFromTheRulesAndRecordsTheCall(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "out\n", Stderr: "err\n", Exit: 3, Files: map[string]string{"made/file": "x"}}, "tofu", "plan"))
	dir := t.TempDir()
	var shownOut, shownErr bytes.Buffer
	res, err := f.Runner().Run(cmdrun.Command{Name: "/somewhere/bin/tofu", Args: []string{"plan"}, Dir: dir, Env: []string{"A=1"}, Stdout: &shownOut, Stderr: &shownErr})
	if err != nil || res.Code != 3 || res.Stdout != "out\n" || res.Stderr != "err\n" {
		t.Fatalf("%+v %v", res, err)
	}
	if shownOut.String() != "out\n" || shownErr.String() != "err\n" {
		t.Errorf("passed on %q %q", shownOut.String(), shownErr.String())
	}
	if got, err := os.ReadFile(filepath.Join(dir, "made", "file")); err != nil || string(got) != "x" {
		t.Errorf("file in the call's directory: %q %v", got, err)
	}
	want := []fakecli.Call{{Program: "tofu", Args: []string{"plan"}, Dir: dir, Env: []string{"A=1"}}}
	if got := f.Calls(t); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %+v, want %+v", got, want)
	}
}

func TestRunnerUnscriptedCallExits99AndIsRecorded(t *testing.T) {
	f := fakecli.InProcess(t)
	res, err := f.Runner().Run(cmdrun.Command{Name: "gcloud", Args: []string{"projects", "list"}, Dir: t.TempDir()})
	if err != nil || res.Code != fakecli.UnscriptedExit || !strings.Contains(res.Stderr, "gcloud projects list") {
		t.Fatalf("%+v %v", res, err)
	}
	calls := f.Calls(t)
	if len(calls) != 1 || !calls[0].Unscripted || calls[0].Env == nil || calls[0].Args == nil {
		t.Errorf("calls = %+v", calls)
	}
}

// Scenario: A whole-policy call fails under test (with the output streams the runner is given)
func TestRunnerRefusesAWholePolicyCall(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{Stdout: "scripted answer\n"}, "gcloud"))
	res, err := f.Runner().Run(cmdrun.Command{Name: "gcloud", Args: []string{"projects", "set-iam-policy", "p", "policy.json"}, Dir: t.TempDir()})
	if err != nil || res.Code != fakecli.RefusedExit || strings.Contains(res.Stdout, "scripted") || !strings.Contains(res.Stderr, "object-writes") {
		t.Fatalf("%+v %v", res, err)
	}
	if calls := f.Calls(t); len(calls) != 1 || !calls[0].Refused {
		t.Errorf("calls = %+v", calls)
	}
}

func TestRunnerWritesArgFiles(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{ArgFiles: map[string]string{"--signature-file=": "sig-key"}}, "gcloud", "kms"))
	dir := t.TempDir()
	if res, err := f.Runner().Run(cmdrun.Command{Name: "gcloud", Args: []string{"kms", "asymmetric-sign", "--signature-file=sig"}, Dir: dir}); err != nil || res.Code != 0 {
		t.Fatalf("%+v %v", res, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "sig")); err != nil || string(got) != "sig-key" {
		t.Errorf("%q %v", got, err)
	}
}

func TestRunnerMatchesDirRulesAndUsesTheCurrentDirectoryWhenNoneIsGiven(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: "here"}, "tofu", "init").In("tofu/1-resman"))
	dir := filepath.Join(t.TempDir(), "tofu", "1-resman")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if res, _ := f.Runner().Run(cmdrun.Command{Name: "tofu", Args: []string{"init"}, Dir: dir}); res.Stdout != "here" {
		t.Errorf("in the directory: %+v", res)
	}
	if res, _ := f.Runner().Run(cmdrun.Command{Name: "tofu", Args: []string{"init"}}); res.Code != fakecli.UnscriptedExit {
		t.Errorf("elsewhere: %+v", res)
	}
	wd, _ := os.Getwd()
	if calls := f.Calls(t); len(calls) != 2 || calls[1].Dir != wd {
		t.Errorf("calls = %+v", calls)
	}
}

func TestRunnerAMissingDirectoryIsAnError(t *testing.T) {
	f := fakecli.InProcess(t)
	if _, err := f.Runner().Run(cmdrun.Command{Name: "tofu", Dir: filepath.Join(t.TempDir(), "none")}); err == nil {
		t.Fatal("no error")
	}
}

func TestRunnerRecordsWhatTheCallGetsOnStandardInput(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t, fakecli.Prefix(fakecli.Answer{}, "tofu", "state", "push"))
	if _, err := f.Runner().Run(cmdrun.Command{Name: "tofu", Args: []string{"state", "push", "-"}, Stdin: strings.NewReader(`{"version":4}`)}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.Runner().Run(cmdrun.Command{Name: "tofu", Args: []string{"state", "push", "x"}}); err != nil {
		t.Fatal(err)
	}
	calls := f.Calls(t)
	if len(calls) != 2 || calls[0].Stdin != `{"version":4}` || calls[1].Stdin != "" {
		t.Errorf("calls = %+v", calls)
	}
}

// A rule with Times answers only its first Times matching calls; later calls go on to the next
// rules. A call an earlier rule answers doesn't count.
func TestRuleWithTimesAnswersOnlyThatManyCalls(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: "earlier"}, "tofu", "init", "-x"),
		fakecli.Prefix(fakecli.Answer{Stdout: "first", Exit: 1}, "tofu", "init").Only(2),
		fakecli.Prefix(fakecli.Answer{Stdout: "later"}, "tofu", "init"),
	)
	var got []string
	for _, args := range [][]string{{"init", "-x"}, {"init"}, {"init"}, {"init"}} {
		stdout, _, _ := run(t, f, t.TempDir(), nil, "tofu", args...)
		got = append(got, stdout)
	}
	if want := []string{"earlier", "first", "first", "later"}; !reflect.DeepEqual(got, want) {
		t.Errorf("answers %q, want %q", got, want)
	}
}
