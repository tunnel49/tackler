package citrack

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/runpage"
)

// Main decides ci's track for one run, in dir (ci's checkout), with settings from env, and
// hands it on as track=<maintenance|normal> in GITHUB_OUTPUT: maintenance for a pull request
// (GITHUB_EVENT_NAME) whose changes from where it left its base branch (BASE_SHA) to its head
// (HEAD_SHA) are all to maintenance.tf files under tofu/ and descriptions
// (tofu/<n>-<name>/imports/*.json), once they pass the maintenance track's checks; normal for
// anything else. It returns the exit code.
func Main(r run.Runner, dir string, env []string, stdout, stderr io.Writer) int {
	get := lookup(env)
	track := "normal"
	if get("GITHUB_EVENT_NAME") == "pull_request" {
		commits := get("BASE_SHA") + "..." + get("HEAD_SHA")
		listing, ok := git(r, dir, env, stderr, "diff", "--raw", "-z", "--no-color", "--find-renames", commits)
		if !ok {
			return 1
		}
		entries, err := parseListing(listing)
		if err != nil {
			annotate.Error(stderr, err.Error())
			return 1
		}
		track = trackOf(entries)
		if track == "maintenance" {
			diff, ok := git(r, dir, env, stderr, "diff", "--no-color", "--no-ext-diff", "--find-renames", "--unified=0", commits)
			if !ok {
				return 1
			}
			changes, err := parseDiff(diff, entries)
			if err != nil {
				annotate.Error(stderr, err.Error())
				return 1
			}
			problems, listed, err := maintenanceChecks(r, dir, env, entries, changes)
			if err != nil {
				annotate.Error(stderr, err.Error())
				return 1
			}
			for _, p := range problems {
				annotate.Error(stderr, p)
			}
			if len(problems) > 0 {
				return 1
			}
			summary := "### ci: maintenance pull request\n\nThe build and the acceptance tests are skipped. The blocks and descriptions it adds:\n\n" + strings.Join(listed, "\n") + "\n"
			if err := toRunPage(get("GITHUB_STEP_SUMMARY"), stderr, summary); err != nil {
				annotate.Error(stderr, err.Error())
				return 1
			}
		}
	}
	if err := appendTo(get("GITHUB_OUTPUT"), "GITHUB_OUTPUT", "track="+track+"\n"); err != nil {
		annotate.Error(stderr, err.Error())
		return 1
	}
	return 0
}

// git runs git with args in dir and returns its standard output; when git fails it writes
// git's own error as an ::error:: line and returns false.
func git(r run.Runner, dir string, env []string, stderr io.Writer, args ...string) (string, bool) {
	res, err := r.Run(run.Command{Name: "git", Dir: dir, Env: env, Args: args})
	if err := res.Failed(err); err != nil {
		annotate.Error(stderr, fmt.Sprintf("can't compare the pull request with its base branch (git %s): %v", strings.Join(args, " "), err))
		return "", false
	}
	return res.Stdout, true
}

// trackOf is the track of a pull request from git's listing of the files it changes:
// maintenance when there is at least one and every one is a maintenance.tf under tofu/ or a
// description.
func trackOf(entries []entry) string {
	if len(entries) == 0 {
		return "normal"
	}
	for _, c := range entries {
		if !isMaintenance(c.from) || !isMaintenance(c.to) {
			return "normal"
		}
	}
	return "maintenance"
}

// maintenanceChecks checks a maintenance pull request: its changes only add whole maintenance
// blocks and new descriptions, every maintenance.tf and description under dir's tofu/ meets
// the rules and OpenTofu can read each maintenance.tf. It returns the problems found and the
// run page's line for each block and description added (a description's to and id, never its
// attributes).
func maintenanceChecks(r run.Runner, dir string, env []string, entries []entry, changes []change) (problems, listed []string, err error) {
	deleted := map[string]bool{}
	for _, e := range entries {
		if e.status == "D" {
			problems = append(problems, fmt.Sprintf("%s: a maintenance pull request deletes no file", e.from))
			deleted[e.from] = true
		}
		if e.from != e.to {
			problems = append(problems, fmt.Sprintf("%s → %s: a maintenance pull request renames no file", e.from, e.to))
		}
		if isDescription(e.to) && e.status != "A" && e.status != "D" && e.from == e.to {
			problems = append(problems, fmt.Sprintf("%s: a maintenance pull request only adds new descriptions: this one is already there and changes", e.to))
		}
		if e.oldMode != "000000" && e.newMode != "000000" && e.oldMode != e.newMode {
			problems = append(problems, fmt.Sprintf("%s: a maintenance pull request changes no file mode (%s → %s)", e.to, e.oldMode, e.newMode))
		}
	}
	for _, c := range changes {
		if deleted[c.from] || isDescription(c.to) {
			continue
		}
		for _, n := range c.removed {
			problems = append(problems, fmt.Sprintf("%s:%d: a maintenance pull request only adds lines: this line is removed or changed", c.from, n))
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(c.to)))
		if err != nil {
			return nil, nil, fmt.Errorf("can't read %s: %v", c.to, err)
		}
		top := outside(strings.Split(string(data), "\n"))
		for _, a := range c.added {
			if end := a.start - 1 + len(a.lines); a.start < 1 || end >= len(top) || !top[a.start-1] || !top[end] {
				problems = append(problems, fmt.Sprintf("%s:%d: a maintenance pull request adds whole blocks: these lines are added inside a block already there", c.to, a.start))
				continue
			}
			blocks, stray := scan(a.lines)
			for _, n := range stray {
				problems = append(problems, fmt.Sprintf("%s:%d: a maintenance pull request adds whole blocks: this line is outside any import, moved or removed block it adds", c.to, a.start+n-1))
			}
			for _, b := range blocks {
				if !maintenanceKinds[b.kind] {
					problems = append(problems, fmt.Sprintf("%s:%d: a maintenance pull request adds whole blocks: it adds a %s block, not an import, moved or removed block", c.to, a.start+b.line-1, b.kind))
					continue
				}
				listed = append(listed, listing(c.to, a, b))
			}
		}
	}
	for _, e := range entries {
		if e.status != "A" || !isDescription(e.to) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(e.to)))
		if err != nil {
			return nil, nil, fmt.Errorf("can't read %s: %v", e.to, err)
		}
		// A description not in the form is not listed: the rules below name it.
		if d, err := importdesc.Parse(e.to, data); err == nil {
			listed = append(listed, fmt.Sprintf("- %s: description of %s, id %s", annotate.Span(d.Path), annotate.Span(d.To), annotate.Span(d.ID)))
		}
	}
	rules, files, err := check(dir)
	if err != nil {
		return nil, nil, fmt.Errorf("can't read tofu/ for the maintenance rules: %v", err)
	}
	problems = append(problems, rules...)
	for _, f := range files {
		args := []string{"fmt", "-no-color", "-write=false", "-list=false", f}
		res, err := r.Run(run.Command{Name: "tofu", Dir: dir, Env: env, Args: args})
		if err := res.Failed(err); err != nil {
			problems = append(problems, fmt.Sprintf("%s: OpenTofu can't read it (tofu %s): %v", f, strings.Join(args, " "), err))
		}
	}
	return problems, listed, nil
}

// appendTo appends text to file, which the variable name names.
func appendTo(file, name, text string) error {
	if file == "" {
		return fmt.Errorf("%s is not set", name)
	}
	f, err := os.OpenFile(file, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("can't write to %s: %v", name, err)
	}
	if _, err := io.WriteString(f, text); err != nil {
		f.Close()
		return fmt.Errorf("can't write to %s: %v", name, err)
	}
	return f.Close()
}

// toRunPage writes the section to the log, then to the run page (spec run-log).
func toRunPage(file string, log io.Writer, section string) error {
	if file == "" {
		_ = runpage.Log(log, section)
		return errors.New("GITHUB_STEP_SUMMARY is not set")
	}
	if err := runpage.Append(file, log, section); err != nil {
		return fmt.Errorf("can't write to GITHUB_STEP_SUMMARY: %v", err)
	}
	return nil
}

// listing is the run page's line for a block a pull request adds to file: its kind, its
// address(es) and its dated comment line.
func listing(file string, a addedRun, b block) string {
	attrs := attributes(b)
	var addr string
	switch b.kind {
	case "import":
		addr = annotate.Span(attrs["to"])
	case "moved":
		addr = "from " + annotate.Span(attrs["from"]) + " to " + annotate.Span(attrs["to"])
	case "removed":
		addr = annotate.Span(attrs["from"])
	}
	comment := strings.TrimSpace(strings.TrimPrefix(commentAbove(a.lines, b.line), "#"))
	return fmt.Sprintf("- %s: %s %s — %s", annotate.Span(fmt.Sprintf("%s:%d", file, a.start+b.line-1)), b.kind, addr, comment)
}

// attribute matches an attribute line of a block: its name and its value.
var attribute = regexp.MustCompile(`^\s*(from|to|id)\s*=\s*(.*?)\s*$`)

// attributes are a maintenance block's from, to and id, each as the code writes it.
func attributes(b block) map[string]string {
	attrs := map[string]string{}
	for _, l := range b.code {
		if m := attribute.FindStringSubmatch(l); m != nil {
			attrs[m[1]] = m[2]
		}
	}
	return attrs
}

// lookup returns the value of a variable in env, the last one winning as in exec.
func lookup(env []string) func(string) string {
	vars := map[string]string{}
	for _, kv := range env {
		if k, v, ok := strings.Cut(kv, "="); ok {
			vars[k] = v
		}
	}
	return func(name string) string { return vars[name] }
}
