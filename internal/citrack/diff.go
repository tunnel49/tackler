package citrack

import (
	"path"
	"regexp"
	"strconv"
	"strings"
)

// change is one file a diff changes: its paths before and after, and the lines it removes
// (1-based, in the file before).
type change struct {
	from, to string
	deleted  bool
	removed  []int
}

// hunkHeader matches a hunk's header: where its lines start in the file before and after.
var hunkHeader = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@`)

// parseDiff reads git's diff of two commits, made with no context lines.
func parseDiff(diff string) []change {
	var changes []change
	var c *change
	old := 0
	inHunk := false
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
		if strings.HasPrefix(l, "deleted file mode ") && !inHunk {
			c.deleted = true
			continue
		}
		if m := hunkHeader.FindStringSubmatch(l); m != nil {
			old, _ = strconv.Atoi(m[1])
			inHunk = true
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
