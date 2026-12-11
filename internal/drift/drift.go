// Package drift keeps one GitHub issue, labelled tackler:drift, in step with the scheduled drift
// check: opened (or updated) while any root drifts or can't be checked, closed once all are clean.
// docs/design.md, Plan, drift and apply.
package drift

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Label marks the drift issue.
const Label = "tackler:drift"

// Title of the drift issue.
const Title = "Drift: live objects differ from Tackler's state"

// Status of one root's check.
type Status string

const (
	Clean  Status = "clean"
	Drift  Status = "drift"
	Failed Status = "failed"
)

// Root is one root's result: its status and, for drift, the report the root runner wrote.
type Root struct {
	Name   string
	Status Status
	Report string
}

// Collect turns step outcomes (root → success|failure|skipped|cancelled) into results, reading
// tofu/<root>/drift.md where the runner left one. Skipped roots are left out.
func Collect(repoDir string, roots []string, outcomes map[string]string) []Root {
	var out []Root
	for _, name := range roots {
		o := outcomes[name]
		if o == "" || o == "skipped" {
			continue
		}
		report, err := os.ReadFile(filepath.Join(repoDir, "tofu", name, "drift.md"))
		switch {
		case err == nil:
			out = append(out, Root{name, Drift, string(report)})
		case o == "success":
			out = append(out, Root{name, Clean, ""})
		default:
			out = append(out, Root{name, Failed, ""})
		}
	}
	return out
}

// maxBody keeps the issue under GitHub's 65,536-character limit.
const maxBody = 60_000

// Body is the issue text for a set of results.
func Body(results []Root, runURL string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "The scheduled drift check found objects that differ from what Tackler last applied, or could not check a root. Run: %s\n\n", runURL)
	b.WriteString("| Root | Result |\n|---|---|\n")
	for _, r := range results {
		fmt.Fprintf(&b, "| %s | %s |\n", r.Name, r.Status)
	}
	b.WriteString("\nWhat to do (docs/design.md, Plan, drift and apply): run **Setup · Plan** with " +
		"**Changes made outside Tackler**: *undo them* to set the objects back to the code, or *keep them* to record them in the state " +
		"and then change the code to match, and apply its plan ID with **Setup · Apply**. Until then Apply stops at its drift check without applying the drifted roots.\n\n")
	for _, r := range results {
		if r.Status == Drift {
			b.WriteString(r.Report)
		}
	}
	s := b.String()
	if len(s) > maxBody {
		s = s[:maxBody] + "\n… (cut; the full report is on the run page)\n"
	}
	return s
}

// Sync opens, updates or closes the drift issue in repo to match results.
func Sync(ctx context.Context, r run.Runner, repo string, results []Root, runURL string) (string, error) {
	gh := func(stdin string, args ...string) (string, error) {
		return run.Output(ctx, r, "gh", append(args, "--repo", repo), run.Opts{Stdin: stdin})
	}
	open, err := gh("", "issue", "list", "--label", Label, "--state", "open", "--json", "number", "--jq", ".[].number")
	if err != nil {
		return "", err
	}
	numbers := strings.Fields(open)
	attention := false
	for _, res := range results {
		attention = attention || res.Status != Clean
	}
	if !attention {
		for _, n := range numbers {
			if _, err := gh("", "issue", "close", n, "--comment", "No drift any more: "+runURL); err != nil {
				return "", err
			}
		}
		if len(numbers) > 0 {
			return "closed #" + strings.Join(numbers, ", #"), nil
		}
		return "no drift", nil
	}
	body := Body(results, runURL)
	if len(numbers) > 0 {
		if _, err := gh(body, "issue", "edit", numbers[0], "--body-file", "-"); err != nil {
			return "", err
		}
		return "updated #" + numbers[0], nil
	}
	if _, err := gh("", "label", "create", Label, "--force", "--color", "d93f0b",
		"--description", "Live objects differ from Tackler's state"); err != nil {
		return "", err
	}
	url, err := gh(body, "issue", "create", "--title", Title, "--label", Label, "--body-file", "-")
	if err != nil {
		return "", err
	}
	return "opened " + url, nil
}
