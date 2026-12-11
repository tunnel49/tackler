// Package planid ties an approval to one saved plan (docs/design.md, Approval).
//
// The plan job seals what Apply will use: the saved plans, the lock files and each root's
// .terraform directory (providers), plus a small record of the plan run (Meta). The plan ID,
// "<run id>-<hash>", names the run and a SHA-256 over all of those. The approver starts Apply
// with that ID, so the approval is of exactly those files: Apply finds the run, checks it is a
// finished plan of the code it runs, downloads its artifact, and opens it only if the hash
// still matches.
package planid

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// MetaFile is the record of the plan run, in the artifact's top directory (tofu/).
const MetaFile = "plan-meta.json"

// Workflow is the plan workflow's path; Apply accepts plans only from it.
const Workflow = ".github/workflows/plan.yaml"

// hashLen is how many hex digits of the SHA-256 the ID carries: 64 bits, enough that no other
// set of files can be made to match it, short enough to type.
const hashLen = 16

// Meta is what Apply needs from the plan job, sealed with the plans.
type Meta struct {
	RunID      string            `json:"run_id"`
	HeadSHA    string            `json:"head_sha"`
	Refresh    string            `json:"refresh"`
	Changes    map[string]bool   `json:"changes"`    // root → has changes
	Generation map[string]string `json:"generation"` // root → state generation planned against
	Modules    []string          `json:"modules"`    // root 2's modules that change
}

// Run is the part of GitHub's workflow run (GET /repos/{repo}/actions/runs/{id}) that Open checks.
type Run struct {
	ID         int64  `json:"id"`
	Path       string `json:"path"`
	HeadBranch string `json:"head_branch"`
	HeadSHA    string `json:"head_sha"`
	Event      string `json:"event"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

// sealed reports whether a path under the artifact's top directory is part of the seal.
func sealed(rel string) bool {
	parts := strings.Split(filepath.ToSlash(rel), "/")
	switch {
	case len(parts) == 1:
		return parts[0] == MetaFile
	case len(parts) == 2:
		return parts[1] == "plan.tfplan" || parts[1] == ".terraform.lock.hcl"
	default:
		return parts[1] == ".terraform"
	}
}

// Hash is the SHA-256 over every sealed file under dir: each file's path, then its content's
// own SHA-256, in path order. Symbolic links are followed, as the artifact upload does.
func Hash(dir string) (string, error) {
	files := map[string]string{} // relative path → content hash
	var walk func(abs, rel string) error
	walk = func(abs, rel string) error {
		entries, err := os.ReadDir(abs)
		if err != nil {
			return err
		}
		for _, e := range entries {
			a, r := filepath.Join(abs, e.Name()), path.Join(rel, e.Name())
			st, err := os.Stat(a) // follows links
			if err != nil {
				return err
			}
			if st.IsDir() {
				if err := walk(a, r); err != nil {
					return err
				}
				continue
			}
			if !st.Mode().IsRegular() || !sealed(r) {
				continue
			}
			b, err := os.ReadFile(a)
			if err != nil {
				return err
			}
			sum := sha256.Sum256(b)
			files[r] = hex.EncodeToString(sum[:])
		}
		return nil
	}
	if err := walk(dir, ""); err != nil {
		return "", err
	}
	if _, ok := files[MetaFile]; !ok {
		return "", fmt.Errorf("no %s in %s", MetaFile, dir)
	}
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		fmt.Fprintf(h, "%s\x00%s\n", n, files[n])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Seal writes m into dir and returns the plan ID.
func Seal(dir string, m Meta) (string, error) {
	if m.RunID == "" || m.HeadSHA == "" {
		return "", errors.New("plan run ID and commit are needed to seal a plan")
	}
	b, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, MetaFile), append(b, '\n'), 0o644); err != nil {
		return "", err
	}
	sum, err := Hash(dir)
	if err != nil {
		return "", err
	}
	return m.RunID + "-" + sum[:hashLen], nil
}

var idPattern = regexp.MustCompile(`^([0-9]{1,20})-([0-9a-f]{` + fmt.Sprint(hashLen) + `})$`)

// Parse splits a plan ID into its run ID and hash. Spaces around it are ignored.
func Parse(id string) (runID, sum string, err error) {
	m := idPattern.FindStringSubmatch(strings.ToLower(strings.TrimSpace(id)))
	if m == nil {
		return "", "", fmt.Errorf("%q is not a plan ID (<run>-<%d hex digits>, as the plan run's page shows it)", id, hashLen)
	}
	return m[1], m[2], nil
}

// CheckRun says why run can't be applied by Apply running repo at sha, or nil.
func CheckRun(run Run, runID, repo, sha string) error {
	switch {
	case fmt.Sprint(run.ID) != runID:
		return fmt.Errorf("run %s not found", runID)
	case run.Repository.FullName != repo:
		return fmt.Errorf("run %s is of %s, not %s", runID, run.Repository.FullName, repo)
	case run.Path != Workflow:
		return fmt.Errorf("run %s is not a plan (%s, not %s)", runID, run.Path, Workflow)
	case run.HeadBranch != "main" || (run.Event != "push" && run.Event != "workflow_dispatch"):
		return fmt.Errorf("run %s did not plan main (%s on %s)", runID, run.Event, run.HeadBranch)
	case run.Status != "completed" || run.Conclusion != "success":
		return fmt.Errorf("run %s has not succeeded (%s, %s)", runID, run.Status, run.Conclusion)
	case run.HeadSHA != sha:
		return fmt.Errorf("main has moved since plan run %s (planned %.12s, now %.12s): run Setup · Plan again and apply its new plan ID", runID, run.HeadSHA, sha)
	}
	return nil
}

// Open checks the downloaded artifact in dir against the plan ID and returns its record.
func Open(dir, id, sha string) (Meta, error) {
	runID, want, err := Parse(id)
	if err != nil {
		return Meta{}, err
	}
	got, err := Hash(dir)
	if err != nil {
		return Meta{}, err
	}
	if got[:hashLen] != want {
		return Meta{}, fmt.Errorf("the plans of run %s don't match plan ID %s: apply only a plan ID that a plan run showed", runID, id)
	}
	var m Meta
	b, err := os.ReadFile(filepath.Join(dir, MetaFile))
	if err != nil {
		return Meta{}, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return Meta{}, fmt.Errorf("%s: %w", MetaFile, err)
	}
	if m.RunID != runID || m.HeadSHA != sha {
		return Meta{}, fmt.Errorf("%s names run %s at %.12s, not run %s at %.12s", MetaFile, m.RunID, m.HeadSHA, runID, sha)
	}
	return m, nil
}
