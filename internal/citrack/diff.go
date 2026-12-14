package citrack

import (
	"path"
	"strings"
)

// change is one file a diff changes: its paths before and after.
type change struct {
	from, to string
}

// parseDiff reads git's diff of two commits.
func parseDiff(diff string) []change {
	var changes []change
	for _, l := range strings.Split(diff, "\n") {
		if rest, ok := strings.CutPrefix(l, "diff --git a/"); ok {
			from, to, _ := strings.Cut(rest, " b/")
			changes = append(changes, change{from: from, to: to})
		}
	}
	return changes
}

// isMaintenance reports whether p is a maintenance.tf under tofu/.
func isMaintenance(p string) bool {
	return strings.HasPrefix(p, "tofu/") && path.Base(p) == "maintenance.tf"
}
