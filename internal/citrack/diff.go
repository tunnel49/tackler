package citrack

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// change is one file a diff changes: its paths before and after, the lines it removes
// (1-based, in the file before) and the runs of lines it adds.
type change struct {
	from, to string
	deleted  bool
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

// parseDiff reads git's diff of two commits, made with no context lines.
func parseDiff(diff string) []change {
	var changes []change
	var c *change
	old, next := 0, 0
	inHunk := false
	var run *addedRun
	for _, l := range strings.Split(diff, "\n") {
		if rest, ok := strings.CutPrefix(l, "diff --git a/"); ok {
			from, to, _ := strings.Cut(rest, " b/")
			changes = append(changes, change{from: from, to: to})
			c = &changes[len(changes)-1]
			inHunk = false
			continue
		}
		if c == nil {
			continue
		}
		if from, ok := strings.CutPrefix(l, "rename from "); ok && !inHunk {
			c.from = from
			continue
		}
		if to, ok := strings.CutPrefix(l, "rename to "); ok && !inHunk {
			c.to = to
			continue
		}
		if strings.HasPrefix(l, "deleted file mode ") && !inHunk {
			c.deleted = true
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
	return changes
}

// isMaintenance reports whether p is a maintenance.tf under tofu/.
func isMaintenance(p string) bool {
	return strings.HasPrefix(p, "tofu/") && path.Base(p) == "maintenance.tf"
}
