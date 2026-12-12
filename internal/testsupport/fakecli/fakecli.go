// Package fakecli provides fake command-line programs (gcloud, tofu) for tests.
//
// New builds one small Go program (./cmd/fakecli in this directory) and installs copies of it
// under the names gcloud and tofu in a temporary bin directory. A test scripts each program's
// answers with Fake.Answer; every call is recorded (program, argv, working directory, full
// environment) and given back by Fake.Calls. A call that matches no scripted answer fails with
// exit code 99, so unexpected calls show up as failures. A gcloud call with the argument
// set-iam-policy is refused before any scripted answer (exit code 98, spec object-writes):
// a test cannot script a whole-policy call into passing.
//
// The installed programs find their script and log next to their own bin directory, so they
// work whatever environment the program under test gives them.
//
// TofuArchive packs the fake tofu as a stand-in OpenTofu release (a .tar.gz with tofu at its
// root) for a program that downloads, checks and extracts its own tofu: once extracted
// anywhere, that tofu still records its calls in the same Fake and answers from its rules.
package fakecli

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// Programs are the names New installs.
var Programs = []string{"gcloud", "tofu"}

// UnscriptedExit is the exit code of a call that matches no scripted answer.
const UnscriptedExit = 99

// RefusedExit is the exit code of a call refused whatever the script says: a gcloud call that
// sets a whole access policy (set-iam-policy; spec object-writes).
const RefusedExit = 98

const (
	scriptFile = "script.json"
	logFile    = "calls.jsonl"
	binDir     = "bin"
	// releaseDir holds the fake tofu that TofuArchive's tofu runs: a directory next to bin, so
	// that the program finds the script and log as the installed ones do.
	releaseDir = "release"
)

// Answer is what a fake program does when a call matches.
type Answer struct {
	Stdout string `json:"stdout,omitempty"`
	Stderr string `json:"stderr,omitempty"`
	Exit   int    `json:"exit,omitempty"`
	// Files are created before answering, relative to the call's working directory
	// (name -> content).
	Files map[string]string `json:"files,omitempty"`
	// ArgFiles are written to the paths that arguments name (argument prefix, such as
	// "--signature-file=", -> content): for each argument that starts with a prefix, the rest
	// of the argument is the path, relative to the call's working directory unless absolute.
	ArgFiles map[string]string `json:"arg_files,omitempty"`
}

// Rule matches calls of one program by argv (and optionally working directory) and gives the
// answer. Rules are tried in the order they were added; the first match wins.
type Rule struct {
	Program string   `json:"program"`
	Args    []string `json:"args"`
	// Prefix makes Args match any argv that starts with Args; otherwise argv must equal Args.
	Prefix bool `json:"prefix,omitempty"`
	// Dir, when set, makes the rule match only calls whose working directory ends with this
	// slash-separated path, compared by whole path elements ("tofu/1-resman" matches
	// /w/tofu/1-resman, not /w/tofu/11-resman). Empty matches any directory.
	Dir    string `json:"dir,omitempty"`
	Answer Answer `json:"answer"`
}

// In returns a copy of the rule that matches only in a working directory ending with dir.
func (r Rule) In(dir string) Rule {
	r.Dir = dir
	return r
}

// Matches reports whether the rule matches a call of program with args, made in dir.
func (r Rule) Matches(program string, args []string, dir string) bool {
	if r.Program != program {
		return false
	}
	if r.Dir != "" && !dirEndsWith(dir, r.Dir) {
		return false
	}
	if r.Prefix {
		return hasPrefix(args, r.Args)
	}
	return equal(args, r.Args)
}

// dirEndsWith reports whether dir ends with the path elements of suffix.
func dirEndsWith(dir, suffix string) bool {
	d := path.Clean(filepath.ToSlash(dir))
	s := path.Clean(filepath.ToSlash(suffix))
	return d == s || strings.HasSuffix(d, "/"+s)
}

// Call is one recorded call of a fake program.
type Call struct {
	Program string   `json:"program"`
	Args    []string `json:"args"`
	Dir     string   `json:"dir"`
	Env     []string `json:"env"`
	// Unscripted is true when no rule matched and the call exited with UnscriptedExit.
	Unscripted bool `json:"unscripted,omitempty"`
	// Refused is true when the call was refused before any scripted rule and exited with
	// RefusedExit (a gcloud set-iam-policy call).
	Refused bool `json:"refused,omitempty"`
}

// Line is the call as a command line: the program and its arguments joined by spaces.
func (c Call) Line() string {
	return strings.Join(append([]string{c.Program}, c.Args...), " ")
}

// Is reports whether the call is of program and its argv starts with args.
func (c Call) Is(program string, args ...string) bool {
	return c.Program == program && hasPrefix(c.Args, args)
}

// Getenv returns the value of name in the call's environment (the last one if repeated).
func (c Call) Getenv(name string) (string, bool) {
	values := c.Lookup(name)
	if len(values) == 0 {
		return "", false
	}
	return values[len(values)-1], true
}

// Lookup returns every value of name in the call's environment, in order.
func (c Call) Lookup(name string) []string {
	var values []string
	for _, kv := range c.Env {
		k, v, _ := strings.Cut(kv, "=")
		if k == name {
			values = append(values, v)
		}
	}
	return values
}

// Fake is a set of installed fake programs with their script and call log.
type Fake struct {
	dir   string
	mu    sync.Mutex
	rules []Rule
}

// New builds the fake program (once per test binary) and installs it as gcloud and tofu in a
// fresh temporary directory. It starts with no answers: every call exits 99 until scripted.
func New(t testing.TB) *Fake {
	t.Helper()
	prog, err := build()
	if err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	f := &Fake{dir: t.TempDir()}
	bin := filepath.Join(f.dir, binDir)
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	data, err := os.ReadFile(prog)
	if err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	for _, name := range Programs {
		if err := os.WriteFile(filepath.Join(bin, name), data, 0o755); err != nil {
			t.Fatalf("fakecli: %v", err)
		}
	}
	if err := f.writeScript(); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	return f
}

// BinDir is the directory holding the fake programs; put it on PATH.
func (f *Fake) BinDir() string { return filepath.Join(f.dir, binDir) }

// Answer adds rules after the ones already added (earlier rules win).
func (f *Fake) Answer(t testing.TB, rules ...Rule) {
	t.Helper()
	f.mu.Lock()
	f.rules = append(f.rules, rules...)
	f.mu.Unlock()
	if err := f.writeScript(); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
}

// TofuArchive is the fake tofu packed as a stand-in OpenTofu release, as
// tofu_<version>_linux_amd64.tar.gz is: a .tar.gz with an executable tofu at its root, and the
// archive's SHA-256 in hex. Extracted anywhere, that tofu runs this Fake's program (a copy kept
// next to its bin directory, so removing bin/tofu doesn't affect it): its calls are recorded in
// Calls and answered from the rules. The archive is the same on every call for one Fake.
func (f *Fake) TofuArchive(t testing.TB) (archive []byte, sha256sum string) {
	t.Helper()
	prog, err := build()
	if err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	target := filepath.Join(f.dir, releaseDir, "tofu")
	if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
		data, err := os.ReadFile(prog)
		if err == nil {
			err = os.MkdirAll(filepath.Dir(target), 0o755)
		}
		if err == nil {
			err = os.WriteFile(target, data, 0o755)
		}
		if err != nil {
			t.Fatalf("fakecli: %v", err)
		}
	}
	// The packed tofu is a small script that runs the copy: the copy's own path tells it where
	// the script and log are, wherever the archive is extracted.
	script := "#!/bin/sh\nexec '" + strings.ReplaceAll(target, "'", `'\''`) + "' \"$@\"\n"
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	hdr := &tar.Header{Name: "tofu", Mode: 0o755, Size: int64(len(script)), ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	if _, err := tw.Write([]byte(script)); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:])
}

// Exact is a rule that matches exactly program with args.
func Exact(answer Answer, program string, args ...string) Rule {
	return Rule{Program: program, Args: args, Answer: answer}
}

// Prefix is a rule that matches program with any argv starting with args.
func Prefix(answer Answer, program string, args ...string) Rule {
	return Rule{Program: program, Args: args, Prefix: true, Answer: answer}
}

// Calls returns the recorded calls in the order they were made.
func (f *Fake) Calls(t testing.TB) []Call {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, logFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	var calls []Call
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 0, 64*1024), 64*1024*1024)
	for sc.Scan() {
		var c Call
		if err := json.Unmarshal(sc.Bytes(), &c); err != nil {
			t.Fatalf("fakecli: call log: %v", err)
		}
		calls = append(calls, c)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("fakecli: call log: %v", err)
	}
	return calls
}

func (f *Fake) writeScript() error {
	f.mu.Lock()
	defer f.mu.Unlock()
	rules := f.rules
	if rules == nil {
		rules = []Rule{}
	}
	data, err := json.Marshal(rules)
	if err != nil {
		return err
	}
	tmp := filepath.Join(f.dir, scriptFile+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(f.dir, scriptFile))
}

// Main is the fake program itself: it records the call and answers as scripted.
// It returns the exit code.
func Main() int {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "fakecli: %v\n", err)
		return UnscriptedExit
	}
	program := filepath.Base(exe)
	dir := filepath.Dir(filepath.Dir(exe))
	args := os.Args[1:]
	if args == nil {
		args = []string{}
	}
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "fakecli: %v\n", err)
		return UnscriptedExit
	}

	if refused(program, args) {
		call := Call{Program: program, Args: args, Dir: cwd, Env: os.Environ(), Refused: true}
		if err := appendCall(filepath.Join(dir, logFile), call); err != nil {
			fmt.Fprintf(os.Stderr, "fakecli: call log: %v\n", err)
		}
		fmt.Fprintln(os.Stderr, "fakecli: set-iam-policy replaces a whole access policy (spec object-writes)")
		return RefusedExit
	}

	var rules []Rule
	data, err := os.ReadFile(filepath.Join(dir, scriptFile))
	if err == nil {
		err = json.Unmarshal(data, &rules)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "fakecli: script: %v\n", err)
	}

	var match *Rule
	for i := range rules {
		if rules[i].Matches(program, args, cwd) {
			match = &rules[i]
			break
		}
	}

	call := Call{Program: program, Args: args, Dir: cwd, Env: os.Environ(), Unscripted: match == nil}
	if err := appendCall(filepath.Join(dir, logFile), call); err != nil {
		fmt.Fprintf(os.Stderr, "fakecli: call log: %v\n", err)
		return UnscriptedExit
	}

	if match == nil {
		fmt.Fprintf(os.Stderr, "fakecli: no answer scripted for: %s\n", call.Line())
		return UnscriptedExit
	}
	for name, content := range match.Answer.Files {
		path := filepath.Join(cwd, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {
			err = os.WriteFile(path, []byte(content), 0o644)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "fakecli: %v\n", err)
			return UnscriptedExit
		}
	}
	for prefix, content := range match.Answer.ArgFiles {
		for _, a := range args {
			name, ok := strings.CutPrefix(a, prefix)
			if !ok || name == "" {
				continue
			}
			if !filepath.IsAbs(name) {
				name = filepath.Join(cwd, name)
			}
			if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
				fmt.Fprintf(os.Stderr, "fakecli: %v\n", err)
				return UnscriptedExit
			}
		}
	}
	os.Stdout.WriteString(match.Answer.Stdout)
	os.Stderr.WriteString(match.Answer.Stderr)
	return match.Answer.Exit
}

// refused reports whether a call is refused whatever the script says: gcloud with the argument
// set-iam-policy, in any group.
func refused(program string, args []string) bool {
	if program != "gcloud" {
		return false
	}
	for _, a := range args {
		if a == "set-iam-policy" {
			return true
		}
	}
	return false
}

func appendCall(path string, c Call) error {
	line, err := json.Marshal(c)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

var (
	buildOnce sync.Once
	buildPath string
	buildErr  error
)

// build compiles ./cmd/fakecli once per test binary, with the test's own environment.
func build() (string, error) {
	buildOnce.Do(func() {
		root, err := ModuleRoot()
		if err != nil {
			buildErr = err
			return
		}
		out, err := os.MkdirTemp("", "fakecli-")
		if err != nil {
			buildErr = err
			return
		}
		buildPath = filepath.Join(out, "fakecli")
		cmd := exec.Command("go", "build", "-o", buildPath, "./internal/testsupport/fakecli/cmd/fakecli")
		cmd.Dir = root
		if msg, err := cmd.CombinedOutput(); err != nil {
			buildErr = fmt.Errorf("building the fake program: %v\n%s", err, msg)
		}
	})
	return buildPath, buildErr
}

// ModuleRoot is the directory of the main module's go.mod, as seen from the current directory.
func ModuleRoot() (string, error) {
	out, err := exec.Command("go", "env", "GOMOD").Output()
	if err != nil {
		return "", fmt.Errorf("go env GOMOD: %v", err)
	}
	gomod := strings.TrimSpace(string(out))
	if gomod == "" || gomod == os.DevNull {
		return "", errors.New("not inside a Go module")
	}
	return filepath.Dir(gomod), nil
}

func hasPrefix(args, prefix []string) bool {
	return len(args) >= len(prefix) && equal(args[:len(prefix)], prefix)
}

func equal(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
