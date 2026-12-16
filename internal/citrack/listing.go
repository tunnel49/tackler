package citrack

import (
	"fmt"
	"strings"
)

// entry is one file git's raw listing names as changed: its status (A, M, D, R100, …), its
// modes before and after, and its paths before and after (the same but for a rename or copy).
type entry struct {
	status           string
	oldMode, newMode string
	from, to         string
}

// parseListing reads git's raw listing of a comparison made with -z: for each file a
// ":<old mode> <new mode> <old blob> <new blob> <status>" field, then its path, or for a
// rename or copy both paths, each ended by a NUL and never quoted.
func parseListing(out string) ([]entry, error) {
	fields := strings.Split(out, "\x00")
	var entries []entry
	for i := 0; i < len(fields); i++ {
		if fields[i] == "" && i == len(fields)-1 {
			break
		}
		meta := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if !strings.HasPrefix(fields[i], ":") || len(meta) != 5 || i+1 >= len(fields) {
			return nil, fmt.Errorf("can't read git's listing of the changed files at %q", fields[i])
		}
		e := entry{status: meta[4], oldMode: meta[0], newMode: meta[1], from: fields[i+1], to: fields[i+1]}
		i++
		if strings.HasPrefix(e.status, "R") || strings.HasPrefix(e.status, "C") {
			if i+1 >= len(fields) {
				return nil, fmt.Errorf("can't read git's listing of the changed files: %s %s has no second path", e.status, e.from)
			}
			e.to = fields[i+1]
			i++
		}
		entries = append(entries, e)
	}
	return entries, nil
}
