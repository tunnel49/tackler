// Package fakecli provides fake command-line programs (gcloud, tofu) for tests, answered
// in-process: InProcess makes a Fake, and Fake.Runner is the run.Runner the code under test is
// given instead of starting programs. A test scripts the answers with Fake.Answer; every call
// is recorded (program, argv, working directory, full environment) and given back by
// Fake.Calls. A call that matches no scripted answer fails with exit code 99, so unexpected
// calls show up as failures. A gcloud call with the argument set-iam-policy is refused before
// any scripted answer (exit code 98, spec object-writes): a test cannot script a whole-policy
// call into passing.
//
// TofuArchive packs a stand-in OpenTofu release (a .tar.gz with tofu at its root) for a program
// that downloads, checks and extracts its own tofu and then runs it through the Runner: the
// Runner matches the extracted tofu by its base name.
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
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/run"
)

// UnscriptedExit is the exit code of a call that matches no scripted answer.
const UnscriptedExit = 99

// RefusedExit is the exit code of a call refused whatever the script says: a gcloud call that
// sets a whole access policy (set-iam-policy; spec object-writes).
const RefusedExit = 98

const logFile = "calls.jsonl"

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
	// ReadArgFiles are argument prefixes (such as "--target-key-file=") whose files are read
	// when the call is made and kept in Call.ArgFileContents (prefix -> content), for a test to
	// see what a file held that the program removes afterwards.
	ReadArgFiles []string `json:"read_arg_files,omitempty"`
}

// Rule matches calls of one program by argv (and optionally working directory) and gives the
// answer. Rules are tried in the order they were added; the first match wins.
type Rule struct {
	Program string   `json:"program"`
	Args    []string `json:"args"`
	// Prefix makes Args match any argv that starts with Args; otherwise argv must equal Args.
	Prefix bool `json:"prefix,omitempty"`
	// Dir, when set, makes the rule match only calls whose working directory ends with this
	// slash-separated path, compared by whole path elements ("tofu/2-workloads" matches
	// /w/tofu/2-workloads, not /w/tofu/12-workloads). Empty matches any directory.
	Dir string `json:"dir,omitempty"`
	// Last, when set, makes the rule match only calls whose last argument is Last.
	Last string `json:"last,omitempty"`
	// Times, when set, makes the rule answer only the first Times calls it matches; later
	// calls go on to the next rules.
	Times  int    `json:"times,omitempty"`
	Answer Answer `json:"answer"`
}

// Only returns a copy of the rule that answers only the first n calls it matches.
func (r Rule) Only(n int) Rule {
	r.Times = n
	return r
}

// In returns a copy of the rule that matches only in a working directory ending with dir.
func (r Rule) In(dir string) Rule {
	r.Dir = dir
	return r
}

// Ending returns a copy of the rule that matches only calls whose last argument is arg.
func (r Rule) Ending(arg string) Rule {
	r.Last = arg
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
	if r.Last != "" && (len(args) == 0 || args[len(args)-1] != r.Last) {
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
	// ArgFileContents are the files the matching answer's ReadArgFiles named, as they were
	// when the call was made (prefix -> content; bytes, as a key file is binary).
	ArgFileContents map[string][]byte `json:"arg_file_contents,omitempty"`
	// Stdin is what the call was given on standard input (Command.Stdin), read in full.
	Stdin string `json:"stdin,omitempty"`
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

// Fake is a set of fake programs with their scripted answers and call log.
type Fake struct {
	dir   string
	mu    sync.Mutex
	rules []Rule
	// used counts the calls each rule (by index) has answered, for Rule.Times.
	used map[int]int
	// logMu keeps calls from writing the log at the same time.
	logMu sync.Mutex
}

// InProcess is a Fake with no answers: every call exits 99 until scripted.
func InProcess(t testing.TB) *Fake {
	t.Helper()
	return &Fake{dir: t.TempDir()}
}

// Answer adds rules after the ones already added (earlier rules win).
func (f *Fake) Answer(t testing.TB, rules ...Rule) {
	t.Helper()
	f.mu.Lock()
	f.rules = append(f.rules, rules...)
	f.mu.Unlock()
}

// StandInTofu is the tofu inside TofuArchive: a script that only says it is a stand-in, since
// code under test runs the tofu it extracts through Fake.Runner, which matches it by its base
// name and never starts it.
const StandInTofu = "#!/bin/sh\necho 'stand-in OpenTofu: run it through fakecli.Fake.Runner' >&2\nexit 99\n"

// TofuArchive is a stand-in OpenTofu release, as tofu_<version>_linux_amd64.tar.gz is: a
// .tar.gz with an executable tofu (StandInTofu) at its root, and the archive's SHA-256 in hex.
// It is the same on every call.
func TofuArchive(t testing.TB) (archive []byte, sha256sum string) {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	hdr := &tar.Header{Name: "tofu", Mode: 0o755, Size: int64(len(StandInTofu)), ModTime: time.Unix(0, 0), Typeflag: tar.TypeReg}
	if err := tw.WriteHeader(hdr); err != nil {
		t.Fatalf("fakecli: %v", err)
	}
	if _, err := tw.Write([]byte(StandInTofu)); err != nil {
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

// respond is what a fake program does with a call: refuse a
// whole-policy call, or answer from the first rule script gives that matches, record the call
// in the log at logPath and return the exit code.
func respond(call Call, script func() []Rule, logPath string, stdout, stderr io.Writer) int {
	if call.Args == nil {
		call.Args = []string{}
	}
	if refused(call.Program, call.Args) {
		call.Refused = true
		if err := appendCall(logPath, call); err != nil {
			fmt.Fprintf(stderr, "fakecli: call log: %v\n", err)
		}
		fmt.Fprintln(stderr, "fakecli: set-iam-policy replaces a whole access policy (spec object-writes)")
		return RefusedExit
	}

	rules := script()
	var match *Rule
	for i := range rules {
		if rules[i].Matches(call.Program, call.Args, call.Dir) {
			match = &rules[i]
			break
		}
	}

	call.Unscripted = match == nil
	if match != nil {
		for _, prefix := range match.Answer.ReadArgFiles {
			for _, a := range call.Args {
				name, ok := strings.CutPrefix(a, prefix)
				if !ok || name == "" {
					continue
				}
				if !filepath.IsAbs(name) {
					name = filepath.Join(call.Dir, name)
				}
				if data, err := os.ReadFile(name); err == nil {
					if call.ArgFileContents == nil {
						call.ArgFileContents = map[string][]byte{}
					}
					call.ArgFileContents[prefix] = data
				}
			}
		}
	}
	if err := appendCall(logPath, call); err != nil {
		fmt.Fprintf(stderr, "fakecli: call log: %v\n", err)
		return UnscriptedExit
	}

	if match == nil {
		fmt.Fprintf(stderr, "fakecli: no answer scripted for: %s\n", call.Line())
		return UnscriptedExit
	}
	for name, content := range match.Answer.Files {
		path := filepath.Join(call.Dir, name)
		err := os.MkdirAll(filepath.Dir(path), 0o755)
		if err == nil {
			err = os.WriteFile(path, []byte(content), 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "fakecli: %v\n", err)
			return UnscriptedExit
		}
	}
	for prefix, content := range match.Answer.ArgFiles {
		for _, a := range call.Args {
			name, ok := strings.CutPrefix(a, prefix)
			if !ok || name == "" {
				continue
			}
			if !filepath.IsAbs(name) {
				name = filepath.Join(call.Dir, name)
			}
			if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
				fmt.Fprintf(stderr, "fakecli: %v\n", err)
				return UnscriptedExit
			}
		}
	}
	_, _ = io.WriteString(stdout, match.Answer.Stdout)
	_, _ = io.WriteString(stderr, match.Answer.Stderr)
	return match.Answer.Exit
}

// Runner is a run.Runner that answers in-process: the program
// is the base name of Command.Name, the call is recorded in Calls with Command's argv,
// directory (the current one when empty) and environment, refused or answered from the rules,
// with the answer's output also passed on to Command.Stdout and Command.Stderr. Command.Stdin,
// when set, is read in full and recorded in Call.Stdin. Its error is only for a directory that can't be found.
func (f *Fake) Runner() run.Runner { return runner{f} }

type runner struct{ f *Fake }

func (r runner) Run(c run.Command) (run.Result, error) {
	dir := c.Dir
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return run.Result{}, err
		}
		dir = wd
	}
	if !filepath.IsAbs(dir) {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return run.Result{}, err
		}
		dir = abs
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return run.Result{}, fmt.Errorf("fakecli: %s: no such directory", dir)
	}
	call := Call{Program: filepath.Base(c.Name), Args: append([]string{}, c.Args...), Dir: dir, Env: append([]string{}, c.Env...)}
	if c.Stdin != nil {
		in, err := io.ReadAll(c.Stdin)
		if err != nil {
			return run.Result{}, err
		}
		call.Stdin = string(in)
	}
	// The rules a call is answered from: those whose Times isn't used up; the first that
	// matches (the one respond answers with) is counted as used.
	script := func() []Rule {
		r.f.mu.Lock()
		defer r.f.mu.Unlock()
		var rules []Rule
		counted := false
		for i, rule := range r.f.rules {
			if rule.Times > 0 && r.f.used[i] >= rule.Times {
				continue
			}
			if !counted && rule.Matches(call.Program, call.Args, call.Dir) {
				counted = true
				if rule.Times > 0 {
					if r.f.used == nil {
						r.f.used = map[int]int{}
					}
					r.f.used[i]++
				}
			}
			rules = append(rules, rule)
		}
		return rules
	}
	var out, errb bytes.Buffer
	r.f.logMu.Lock()
	code := respond(call, script, filepath.Join(r.f.dir, logFile), tee(&out, c.Stdout), tee(&errb, c.Stderr))
	r.f.logMu.Unlock()
	return run.Result{Code: code, Stdout: out.String(), Stderr: errb.String()}, nil
}

func tee(buf *bytes.Buffer, w io.Writer) io.Writer {
	if w == nil {
		return buf
	}
	return io.MultiWriter(buf, w)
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
