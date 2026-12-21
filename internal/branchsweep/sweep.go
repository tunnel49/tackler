package branchsweep

import "sort"

// Why a branch is kept.
const (
	keptProtected = "protected"
	keptOpen      = "open pull request"
	keptUnmerged  = "closed without merging"
	keptChanged   = "changed since the merge"
	keptNoPull    = "no pull request"
)

// defaultBranch is the repository's default branch, never deleted nor listed.
const defaultBranch = "main"

// verdict is what the sweep does with one branch: delete it (pull, the merged pull request it
// came from), or keep it (why).
type verdict struct {
	branch string
	pull   int
	why    string
}

// decide sorts the repository's branches into those to delete and those to keep, by name. The
// default branch is left out.
func decide(repo string, branches []branch, pulls []pull) (remove, keep []verdict) {
	open := map[string]bool{}
	from := map[string][]pull{}
	for _, p := range pulls {
		if p.State == "open" {
			open[p.Base.Ref] = true
		}
		if p.Head.Repo == nil || p.Head.Repo.FullName != repo {
			continue
		}
		if p.State == "open" {
			open[p.Head.Ref] = true
		}
		from[p.Head.Ref] = append(from[p.Head.Ref], p)
	}
	sort.Slice(branches, func(i, j int) bool { return branches[i].Name < branches[j].Name })
	for _, b := range branches {
		if b.Name == defaultBranch {
			continue
		}
		v := verdict{branch: b.Name}
		switch {
		case b.Protected:
			v.why = keptProtected
		case open[b.Name]:
			v.why = keptOpen
		case len(from[b.Name]) == 0:
			v.why = keptNoPull
		default:
			v.why = keptUnmerged
			for _, p := range from[b.Name] {
				if p.MergedAt == nil {
					continue
				}
				if p.Head.SHA == b.Commit.SHA {
					v.why, v.pull = "", p.Number
					break
				}
				v.why = keptChanged
			}
		}
		if v.why == "" {
			remove = append(remove, v)
		} else {
			keep = append(keep, v)
		}
	}
	return remove, keep
}
