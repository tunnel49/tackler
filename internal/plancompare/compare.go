package plancompare

import (
	"encoding/json"
	"sort"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
)

// runDiff is one run's differences: a line per object the head plans that the merge base
// doesn't (added), the other way round (removed) or both plan otherwise (changed), by address.
type runDiff struct {
	run       string
	lines     []string
	addresses []string // the objects that differ
}

// differences is each run's differences, by run name.
func differences(atBase, atHead runs) []runDiff {
	var diffs []runDiff
	for _, name := range runNames(atBase, atHead) {
		b, h := atBase[name], atHead[name]
		d := runDiff{run: name}
		for _, a := range addresses(b, h) {
			bo, inBase := b[a]
			ho, inHead := h[a]
			switch {
			case !inBase:
				d.addresses = append(d.addresses, a)
				d.lines = append(d.lines, "Added: "+annotate.Span(a))
			case !inHead:
				d.addresses = append(d.addresses, a)
				d.lines = append(d.lines, "Removed: "+annotate.Span(a))
			default:
				if names := differing(bo, ho); len(names) > 0 {
					d.addresses = append(d.addresses, a)
					d.lines = append(d.lines, "Changed: "+annotate.Span(a)+" ("+strings.Join(names, ", ")+")")
				}
			}
		}
		diffs = append(diffs, d)
	}
	return diffs
}

// differs reports whether any run differs.
func differs(diffs []runDiff) bool {
	for _, d := range diffs {
		if len(d.lines) > 0 {
			return true
		}
	}
	return false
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

// differing is the names of what differs between two plans of one object: "actions" when its
// actions do, and each attribute whose value does, sorted. Never a value.
func differing(a, b object) []string {
	var names []string
	if !equalJSON(a.Actions, b.Actions) {
		names = append(names, "actions")
	}
	set := map[string]bool{}
	for k := range a.Values {
		set[k] = true
	}
	for k := range b.Values {
		set[k] = true
	}
	for _, k := range sorted(set) {
		va, ina := a.Values[k]
		vb, inb := b.Values[k]
		if ina != inb || !equalJSON(va, vb) {
			names = append(names, k)
		}
	}
	return names
}

func equalJSON(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
