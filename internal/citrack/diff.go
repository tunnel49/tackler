package citrack

import (
	"fmt"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// change is one file a diff changes: its paths before and after, the lines it removes
// (1-based, in the file before) and the runs of lines it adds.
type change struct {
	from, to string
	removed  []int
	added    []addedRun
}

// addedRun is a run of lines a diff adds, the first on line start (1-based) of the file after.
type addedRun struct {
	start int
	lines []string
}

// hunkHeader matches a hunk's header: where its lines start in the file before and after.
var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// parseDiff reads git's diff of two commits, made with no context lines, for the files git's
// listing names (entries). It fails on a file header that isn't "diff --git a/<from> b/<to>"
// for one of them, as when git quotes a name: ci never guesses what changed.
func parseDiff(diff string, entries []entry) ([]change, error) {
	headers := map[string]entry{}
	for _, e := range entries {
		headers["diff --git a/"+e.from+" b/"+e.to] = e
	}
	var changes []change
	var c *change
	old, next := 0, 0
	inHunk := false
	var run *addedRun
	for _, l := range strings.Split(diff, "\n") {
		if strings.HasPrefix(l, "diff --git ") {
			e, ok := headers[l]
			if !ok {
				return nil, fmt.Errorf("can't read git's comparison: a file's header names no changed file in a form ci reads (git quotes a name with characters other than ASCII, \" or \\)")
			}
			changes = append(changes, change{from: e.from, to: e.to})
			c = &changes[len(changes)-1]
			inHunk = false
			continue
		}
		if c == nil {
			continue
		}
		if m := hunkHeader.FindStringSubmatch(l); m != nil {
			old, _ = strconv.Atoi(m[1])
			next, _ = strconv.Atoi(m[2])
			inHunk = true
			run = nil
			continue
		}
		if inHunk && strings.HasPrefix(l, "+") {
			if run == nil {
				c.added = append(c.added, addedRun{start: next})
				run = &c.added[len(c.added)-1]
			}
			run.lines = append(run.lines, l[1:])
			next++
			continue
		}
		if inHunk && strings.HasPrefix(l, "-") {
			c.removed = append(c.removed, old)
			old++
		}
	}
	return changes, nil
}

// isMaintenance reports whether p is a maintenance.tf under tofu/ or a description.
func isMaintenance(p string) bool {
	return strings.HasPrefix(p, "tofu/") && path.Base(p) == "maintenance.tf" || isDescription(p)
}

// description matches a description's path as the track sees it: a .json file in a stage
// directory's imports/ (its name and form are the rules').
var description = regexp.MustCompile(`^tofu/[0-9]+-[^/]+/imports/[^/]+\.json$`)

// isDescription reports whether p is a description, a JSON file in a stage's imports/.
func isDescription(p string) bool { return description.MatchString(p) }
