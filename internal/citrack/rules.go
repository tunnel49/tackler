// Package citrack holds ci's track decision and the maintenance rules (spec state-maintenance):
// where import, moved and removed blocks live under tofu/ and what each must say.
package citrack

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/importdesc"
)

// maintenanceKinds are the blocks that maintain the state.
var maintenanceKinds = map[string]bool{"import": true, "moved": true, "removed": true}

// inStageCode matches the places a maintenance.tf may be: a stage directory, or a module
// directory under it.
var inStageCode = regexp.MustCompile(`^tofu/[0-9]+-[^/]+/(modules/[^/]+/)*maintenance\.tf$`)

// inStageDir matches a stage's own maintenance.tf, the only place for an import block.
var inStageDir = regexp.MustCompile(`^tofu/[0-9]+-[^/]+/maintenance\.tf$`)

// forgets matches a removed block's body that says lifecycle { destroy = false }.
var forgets = regexp.MustCompile(`\blifecycle\s*\{[^{}]*\bdestroy\s*=\s*false\b[^{}]*\}`)

// Check runs the maintenance rules on root's tofu/ and returns each problem as
// "<file>:<line>: <why>", the file relative to root.
func Check(root string) ([]string, error) {
	problems, _, err := check(root)
	return problems, err
}

// check is Check that also returns the maintenance.tf files under root's tofu/ (paths
// relative to root, with slashes).
func check(root string) (problems, maintenance []string, err error) {
	files, err := readTofu(root)
	if err != nil {
		return nil, nil, err
	}
	add := func(format string, args ...any) { problems = append(problems, fmt.Sprintf(format, args...)) }
	for _, f := range files {
		inMaintenance := path.Base(f.path) == "maintenance.tf"
		if inMaintenance {
			maintenance = append(maintenance, f.path)
		}
		if inMaintenance && !inStageCode.MatchString(f.path) {
			add("%s: a maintenance.tf belongs in a stage or module directory (tofu/<n>-<name>/ or a modules/ directory under it)", f.path)
		}
		if inMaintenance {
			for _, n := range f.stray {
				add("%s:%d: a maintenance.tf holds only import, moved and removed blocks, comments and blank lines", f.path, n)
			}
		}
		for _, b := range f.blocks {
			switch {
			case !maintenanceKinds[b.kind]:
				if inMaintenance {
					add("%s:%d: a %s block doesn't belong in a maintenance.tf, which holds only import, moved and removed blocks", f.path, b.line, b.kind)
				}
				continue
			case !inMaintenance:
				add("%s:%d: a %s block belongs in a maintenance.tf", f.path, b.line, b.kind)
			case b.kind == "import" && !inStageDir.MatchString(f.path):
				add("%s:%d: import blocks belong in the stage's own directory (tofu/<n>-<name>/maintenance.tf): OpenTofu refuses them in a module", f.path, b.line)
			}
			if b.kind == "removed" && !forgets.MatchString(strings.Join(b.code, "\n")) {
				add("%s:%d: a removed block must say lifecycle { destroy = false }: Tackler forgets an object, never destroys it", f.path, b.line)
			}
			problems = append(problems, dated(f, b)...)
		}
	}
	descs, descProblems, err := importdesc.ReadAll(root)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range descProblems {
		problems = append(problems, e.Error())
	}
	for _, e := range pairing(files, descs) {
		problems = append(problems, e.Error())
	}
	return problems, maintenance, nil
}

// pairing pairs, per stage, the import blocks of the stage's own maintenance.tf with the
// stage's descriptions and returns the problems.
func pairing(files []codeFile, descs []importdesc.Description) []error {
	blocks := map[string][]importdesc.Block{}
	byStage := map[string][]importdesc.Description{}
	var stages []string
	seen := func(stage string) {
		if _, ok := blocks[stage]; !ok {
			blocks[stage] = nil
			stages = append(stages, stage)
		}
	}
	for _, f := range files {
		if !inStageDir.MatchString(f.path) {
			continue
		}
		stage := path.Dir(f.path)
		seen(stage)
		for _, b := range f.blocks {
			if b.kind == "import" {
				attrs := attributes(b)
				blocks[stage] = append(blocks[stage], importdesc.Block{File: f.path, Line: b.line, To: attrs["to"], ID: attrs["id"]})
			}
		}
	}
	for _, d := range descs {
		stage := path.Dir(path.Dir(d.Path))
		seen(stage)
		byStage[stage] = append(byStage[stage], d)
	}
	sort.Strings(stages)
	var problems []error
	for _, stage := range stages {
		_, found := importdesc.Pair(blocks[stage], byStage[stage])
		problems = append(problems, found...)
	}
	return problems
}

// codeFile is one .tf file under tofu/: its path relative to the tree's root, with slashes,
// and its top-level blocks.
type codeFile struct {
	path   string
	lines  []string
	blocks []block
	stray  []int // lines outside any block that hold code
}

// readTofu reads and scans every .tf file under root's tofu/, sorted by path.
func readTofu(root string) ([]codeFile, error) {
	var files []codeFile
	err := filepath.WalkDir(filepath.Join(root, "tofu"), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if os.IsNotExist(err) && p == filepath.Join(root, "tofu") {
				return fs.SkipAll
			}
			return err
		}
		if d.IsDir() && d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".tf") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		lines := strings.Split(string(data), "\n")
		blocks, stray := scan(lines)
		files = append(files, codeFile{path: filepath.ToSlash(rel), lines: lines, blocks: blocks, stray: stray})
		return nil
	})
	sort.Slice(files, func(i, j int) bool { return files[i].path < files[j].path })
	return files, err
}

// datedLine matches a dated comment line: "# YYYY-MM-DD:".
var datedLine = regexp.MustCompile(`^#\s*(\d{4}-\d{2}-\d{2}):(.*)$`)

// dated checks the comment directly above a maintenance block.
func dated(f codeFile, b block) []string {
	m := datedLine.FindStringSubmatch(commentAbove(f.lines, b.line))
	if m == nil {
		return []string{fmt.Sprintf("%s:%d: a %s block needs, directly above it, a comment that starts \"# YYYY-MM-DD: <why>\"", f.path, b.line, b.kind)}
	}
	if _, err := time.Parse(time.DateOnly, m[1]); err != nil {
		return []string{fmt.Sprintf("%s:%d: the %s block's date %s is not a real date", f.path, b.line, b.kind, m[1])}
	}
	if strings.TrimSpace(m[2]) == "" {
		return []string{fmt.Sprintf("%s:%d: the %s block's dated comment says no why: the reason is missing after %s:", f.path, b.line, b.kind, m[1])}
	}
	return nil
}

// commentAbove is the first line of the run of comment lines directly above line (1-based) of
// lines, trimmed; "" when the line above isn't a comment.
func commentAbove(lines []string, line int) string {
	above := ""
	for i := line - 2; i >= 0 && strings.HasPrefix(strings.TrimSpace(lines[i]), "#"); i-- {
		above = strings.TrimSpace(lines[i])
	}
	return above
}
