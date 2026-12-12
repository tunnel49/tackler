// Behaviour tests for .github/workflows/plan.yaml, one per scenario of the requirement "The Plan
// workflow only runs the command" in openspec/specs/plan-run/spec.md, as modified by
// openspec/changes/seal-the-plan/specs/plan-run/spec.md. The workflow is
// read as text, with the standard library only: a small line reader that knows YAML keys,
// indentation and list items, enough for a GitHub workflow written in block style.
package workflows_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

const workflow = "plan.yaml"

// line is one meaningful line of the file.
type line struct {
	n      int    // line number, from 1
	indent int    // column of the content (after "- " for a list item)
	item   bool   // the line starts a list item
	key    string // "" when the content is not `key:` or `key: value`
	value  string // the value after `key:`, comments removed, unquoted
	text   string // the content, comments removed
}

var keyRE = regexp.MustCompile(`^([A-Za-z0-9_.-]+):(\s+|$)`)

// stripComment removes a trailing ` # comment` that is not inside quotes.
func stripComment(s string) string {
	inSingle, inDouble := false, false
	for i, r := range s {
		switch {
		case r == '\'' && !inDouble:
			inSingle = !inSingle
		case r == '"' && !inSingle:
			inDouble = !inDouble
		case r == '#' && !inSingle && !inDouble && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return strings.TrimRight(s[:i], " \t")
		}
	}
	return strings.TrimRight(s, " \t")
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}

// read reads the workflow, failing the test when it doesn't exist.
func read(t *testing.T) (string, []line) {
	t.Helper()
	path := filepath.Join("..", "..", "..", ".github", "workflows", workflow)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf(".github/workflows/%s can't be read: %v", workflow, err)
	}
	text := string(data)
	var lines []line
	for i, raw := range strings.Split(text, "\n") {
		content := strings.TrimLeft(raw, " ")
		indent := len(raw) - len(content)
		content = stripComment(content)
		if content == "" || strings.HasPrefix(content, "#") {
			continue
		}
		l := line{n: i + 1, indent: indent}
		for strings.HasPrefix(content, "- ") || content == "-" {
			l.item = true
			trimmed := strings.TrimLeft(strings.TrimPrefix(content, "-"), " ")
			l.indent += len(content) - len(trimmed)
			content = trimmed
		}
		l.text = content
		if m := keyRE.FindStringSubmatch(content); m != nil {
			l.key = m[1]
			l.value = unquote(strings.TrimSpace(content[len(m[0]):]))
		}
		lines = append(lines, l)
	}
	return text, lines
}

// children are the lines inside lines[i]'s block: those after it that are indented deeper
// (a list item's indentation is that of its content, after "- ").
func children(lines []line, i int) []line {
	var out []line
	for _, l := range lines[i+1:] {
		if l.indent <= lines[i].indent {
			break
		}
		out = append(out, l)
	}
	return out
}

// direct are the children at the block's first (shallowest) indentation.
func direct(block []line) []line {
	if len(block) == 0 {
		return nil
	}
	min := block[0].indent
	for _, l := range block {
		if l.indent < min {
			min = l.indent
		}
	}
	var out []line
	for _, l := range block {
		if l.indent == min {
			out = append(out, l)
		}
	}
	return out
}

// topLevel is the index of the top-level key, or -1.
func topLevel(lines []line, key string) int {
	for i, l := range lines {
		if l.indent == 0 && l.key == key {
			return i
		}
	}
	return -1
}

// step is one entry of a job's steps.
type step struct {
	start int    // line number of its first line
	lines []line // all its lines, the first one included
}

// field is the step's value for key, with its block's lines appended for a multi-line value.
func (s step) field(key string) (string, bool) {
	top := s.lines[0].indent
	for i, l := range s.lines {
		if l.indent != top || l.key != key {
			continue
		}
		v := l.value
		for _, c := range s.lines[i+1:] {
			if c.indent <= top {
				break
			}
			v += "\n" + c.text
		}
		return v, true
	}
	return "", false
}

// with is the value of key inside the step's `with:` block.
func (s step) with(key string) (string, bool) {
	top := s.lines[0].indent
	in := false
	for _, l := range s.lines {
		if l.indent == top {
			in = l.key == "with"
			continue
		}
		if in && l.key == key {
			return l.value, true
		}
	}
	return "", false
}

// steps are every step of every job, in file order.
func steps(lines []line) []step {
	var out []step
	for i, l := range lines {
		if l.key != "steps" {
			continue
		}
		block := children(lines, i)
		var cur *step
		itemIndent := -1
		for _, c := range block {
			if c.item && (itemIndent < 0 || c.indent == itemIndent) {
				itemIndent = c.indent
				out = append(out, step{start: c.n})
				cur = &out[len(out)-1]
			}
			if cur != nil {
				cur.lines = append(cur.lines, c)
			}
		}
	}
	return out
}

func keys(ls []line) []string {
	var out []string
	for _, l := range ls {
		k := l.key
		if k == "" {
			k = l.text
		}
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Scenario: The workflow has no inputs and no conditions
func TestTheWorkflowHasNoInputsAndNoConditions(t *testing.T) {
	_, lines := read(t)
	for _, l := range lines {
		if l.key == "inputs" || l.key == "if" {
			t.Errorf("line %d: key %s:", l.n, l.key)
		}
	}

	on := topLevel(lines, "on")
	if on < 0 {
		on = topLevel(lines, `"on"`)
	}
	if on < 0 {
		t.Fatalf("no top-level `on:`")
	}
	if lines[on].value != "" {
		t.Errorf("`on:` is %q; want a block with workflow_dispatch and push", lines[on].value)
	}
	onBlock := children(lines, on)
	if got := keys(direct(onBlock)); strings.Join(got, ",") != "push,workflow_dispatch" {
		t.Errorf("`on:` holds %q, want exactly workflow_dispatch and push", got)
	}
	for i := on + 1; i < len(lines) && lines[i].indent > lines[on].indent; i++ {
		l := lines[i]
		if l.indent != direct(onBlock)[0].indent {
			continue
		}
		switch l.key {
		case "workflow_dispatch":
			if l.value != "" && l.value != "{}" && l.value != "null" {
				t.Errorf("workflow_dispatch: %q, want nothing under it", l.value)
			}
			if c := children(lines, i); len(c) != 0 {
				t.Errorf("workflow_dispatch holds %q, want nothing", keys(c))
			}
		case "push":
			push := children(lines, i)
			if got := keys(direct(push)); strings.Join(got, ",") != "branches" {
				t.Errorf("push holds %q, want only branches", got)
				continue
			}
			b := push[0]
			value := strings.Join(strings.Fields(strings.NewReplacer(`"`, "", "'", "").Replace(b.value)), "")
			if value == "" {
				var items []string
				for _, c := range push[1:] {
					items = append(items, unquote(c.text))
				}
				value = "[" + strings.Join(items, ",") + "]"
			}
			if value != "[main]" {
				t.Errorf("push branches are %s, want [main]", value)
			}
		}
	}

	name := topLevel(lines, "name")
	if name < 0 {
		t.Fatalf("no top-level `name:`")
	}
	if got := lines[name].value; got != "Setup · Plan" {
		t.Errorf("name: %q, want \"Setup · Plan\"", got)
	}
}

// Scenario: The workflow holds no GitHub or Gandi credential
func TestTheWorkflowHoldsNoGitHubOrGandiCredential(t *testing.T) {
	text, lines := read(t)
	lower := strings.ToLower(text)
	for _, s := range []string{"secrets.", "create-github-app-token", "gandi"} {
		if strings.Contains(lower, s) {
			t.Errorf("the workflow contains %q", s)
		}
	}
	found := 0
	for i, l := range lines {
		if l.key != "permissions" {
			continue
		}
		found++
		if l.value != "" {
			t.Errorf("line %d: permissions: %s, want only contents: read and id-token: write", l.n, l.value)
			continue
		}
		var got []string
		for _, c := range direct(children(lines, i)) {
			got = append(got, c.key+": "+c.value)
		}
		sort.Strings(got)
		if strings.Join(got, "; ") != "contents: read; id-token: write" {
			t.Errorf("line %d: permissions are %q, want only contents: read and id-token: write", l.n, got)
		}
	}
	if found == 0 {
		t.Errorf("no permissions: block; want only contents: read and id-token: write")
	}
}

// planRunStep is the index of the step whose run: holds `stage plan-run`, failing the test
// unless there is exactly one.
func planRunStep(t *testing.T, ss []step) int {
	t.Helper()
	at := -1
	for i, s := range ss {
		if run, ok := s.field("run"); ok && strings.Contains(run, "stage plan-run") {
			if at >= 0 {
				t.Errorf("more than one step runs `stage plan-run` (lines %d and %d)", ss[at].start, s.start)
			}
			at = i
		}
	}
	if at < 0 {
		t.Errorf("no step's run: contains `stage plan-run`")
	}
	return at
}

var planOneStage = regexp.MustCompile(`stage plan\s+\S`)

// Scenario: The workflow runs the command once
func TestTheWorkflowRunsTheCommandOnce(t *testing.T) {
	_, lines := read(t)
	ss := steps(lines)
	planRunStep(t, ss)
	for _, s := range ss {
		if run, ok := s.field("run"); ok && planOneStage.MatchString(run) {
			t.Errorf("the step at line %d plans one stage: %q", s.start, run)
		}
	}

	env := false
	group := false
	for i, l := range lines {
		switch l.key {
		case "environment":
			if l.value == "plan" {
				env = true
			}
			for _, c := range direct(children(lines, i)) {
				env = env || (c.key == "name" && c.value == "plan")
			}
		case "concurrency":
			if l.value == "tackler-state" {
				group = true
			}
			for _, c := range direct(children(lines, i)) {
				group = group || (c.key == "group" && c.value == "tackler-state")
			}
		}
	}
	if !env {
		t.Errorf("the job has no `environment: plan`")
	}
	if !group {
		t.Errorf("no concurrency group tackler-state")
	}
}

var pinned = regexp.MustCompile(`^google-github-actions/auth@[0-9a-f]{40}$`)

// Scenario: The workflow signs in once, as the plan environment
func TestTheWorkflowSignsInOnceAsThePlanEnvironment(t *testing.T) {
	_, lines := read(t)
	ss := steps(lines)
	auth := -1
	for i, s := range ss {
		uses, _ := s.field("uses")
		if !strings.HasPrefix(uses, "google-github-actions/auth") {
			continue
		}
		if auth >= 0 {
			t.Errorf("more than one step uses google-github-actions/auth (lines %d and %d)", ss[auth].start, s.start)
		}
		auth = i
		if !pinned.MatchString(uses) {
			t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
		}
		if v, ok := s.with("workload_identity_provider"); !ok || v != "${{ vars.GCP_WIF_PROVIDER }}" {
			t.Errorf("line %d: workload_identity_provider is %q (set %v), want ${{ vars.GCP_WIF_PROVIDER }}", s.start, v, ok)
		}
		for _, l := range s.lines {
			if l.key == "service_account" {
				t.Errorf("line %d: the sign-in names a service account", l.n)
			}
		}
	}
	if auth < 0 {
		t.Fatalf("no step uses google-github-actions/auth")
	}
	if run := planRunStep(t, ss); run >= 0 && run < auth {
		t.Errorf("the step that runs `stage plan-run` (line %d) comes before the sign-in (line %d)", ss[run].start, ss[auth].start)
	}
}

var pinnedUpload = regexp.MustCompile(`^actions/upload-artifact@[0-9a-f]{40}$`)

// Scenario: The workflow keeps the sealed plan for a day
func TestTheWorkflowKeepsTheSealedPlanForADay(t *testing.T) {
	_, lines := read(t)
	ss := steps(lines)
	run := planRunStep(t, ss)
	upload := -1
	for i, s := range ss {
		uses, _ := s.field("uses")
		runText, _ := s.field("run")
		if strings.HasPrefix(uses, "actions/upload-artifact") {
			if upload >= 0 {
				t.Errorf("more than one step uses actions/upload-artifact (lines %d and %d)", ss[upload].start, s.start)
			}
			upload = i
			continue
		}
		if strings.Contains(strings.ToLower(uses), "upload") || strings.Contains(strings.ToLower(runText), "upload") {
			t.Errorf("the step at line %d uploads something", s.start)
		}
	}
	if upload < 0 {
		t.Fatalf("no step uses actions/upload-artifact")
	}
	s := ss[upload]
	if uses, _ := s.field("uses"); !pinnedUpload.MatchString(uses) {
		t.Errorf("line %d: %s is not pinned by commit hash", s.start, uses)
	}
	if run >= 0 && upload < run {
		t.Errorf("the upload (line %d) comes before the step that runs `stage plan-run` (line %d)", s.start, ss[run].start)
	}
	for key, want := range map[string]string{
		"name":                 "plan",
		"path":                 "sealed-plan/",
		"include-hidden-files": "true",
		"retention-days":       "1",
		"if-no-files-found":    "ignore",
	} {
		if v, ok := s.with(key); !ok || strings.TrimSpace(v) != want {
			t.Errorf("line %d: with.%s is %q (set %v), want %q", s.start, key, v, ok, want)
		}
	}
	for _, l := range s.lines {
		if l.key == "if" && l.indent == s.lines[0].indent {
			t.Errorf("line %d: the upload step has an if:", l.n)
		}
	}
}
