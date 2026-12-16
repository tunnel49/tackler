package plancompare

import (
	"sort"

	"github.com/tunnel49/tackler/internal/annotate"
)

// differences lists, for every run, the objects the head plans that the merge base doesn't
// (added), the other way round (removed) and those both plan otherwise (changed), by address.
func differences(atBase, atHead runs) []string {
	var lines []string
	for _, name := range runNames(atBase, atHead) {
		b, h := atBase[name], atHead[name]
		for _, a := range addresses(b, h) {
			bo, inBase := b[a]
			ho, inHead := h[a]
			switch {
			case !inBase:
				lines = append(lines, "Added: "+annotate.Span(a))
			case !inHead:
				lines = append(lines, "Removed: "+annotate.Span(a))
			case !same(bo, ho):
				lines = append(lines, "Changed: "+annotate.Span(a))
			}
		}
	}
	return lines
}

// runNames is the runs of both, sorted.
func runNames(a, b runs) []string {
	set := map[string]bool{}
	for n := range a {
		set[n] = true
	}
	for n := range b {
		set[n] = true
	}
	return sorted(set)
}

// addresses is the addresses of both, sorted.
func addresses(a, b map[string]object) []string {
	set := map[string]bool{}
	for n := range a {
		set[n] = true
	}
	for n := range b {
		set[n] = true
	}
	return sorted(set)
}

func sorted(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for n := range set {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}
