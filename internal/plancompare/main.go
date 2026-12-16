// Package plancompare is ci's comparison of what each stage plans at a pull request's merge
// base and at its head (spec plan-compare; openspec/changes/archive/2026-12-16-ci-plan-compare/design.md).
package plancompare

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/runpage"
)

// refactor matches a Conventional Commit title of type refactor, with or without a scope and
// `!` (design.md, Decision 7).
var refactor = regexp.MustCompile(`^refactor(\([^()]*\))?!?: `)

// Main compares, for a pull request (GITHUB_EVENT_NAME), what each stage plans at its merge
// base and at its head (BASE_SHA, HEAD_SHA), in dir (ci's checkout), with settings from env,
// and writes the comparison on the run page (GITHUB_STEP_SUMMARY) and in the log. It returns
// the exit code.
func Main(r run.Runner, dir string, env []string, stdout, stderr io.Writer) int {
	get := lookup(env)
	if get("GITHUB_EVENT_NAME") != "pull_request" {
		return 0
	}
	findings, err := compare(r, dir, env, stderr)
	if err != nil {
		annotate.Error(stderr, err.Error())
		return 1
	}
	if refactor.MatchString(get("PR_TITLE")) && len(findings) > 0 {
		annotate.Error(stderr, "A refactor plans nothing different from its merge base, but:\n"+strings.Join(findings, "\n"))
		return 1
	}
	return 0
}

// compare writes the comparison on the run page and in the log, and returns a line per
// object that differs (stage, run and address) and per stage the merge base can't plan.
func compare(r run.Runner, dir string, env []string, stderr io.Writer) ([]string, error) {
	get := lookup(env)
	out, err := git(r, dir, env, "merge-base", get("BASE_SHA"), get("HEAD_SHA"))
	if err != nil {
		return nil, err
	}
	mergeBase := strings.TrimSpace(out)
	work, err := os.MkdirTemp(get("RUNNER_TEMP"), "tackler-plan-compare-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	baseTree, err := checkout(r, dir, env, work, "base", mergeBase)
	if err != nil {
		return nil, err
	}
	headTree, err := checkout(r, dir, env, work, "head", get("HEAD_SHA"))
	if err != nil {
		return nil, err
	}
	stages, err := stagesOf(headTree)
	if err != nil {
		return nil, err
	}
	var findings []string
	var b strings.Builder
	fmt.Fprintf(&b, "### ci: how this pull request changes each stage's plan\n\nCompared with its merge base %s.\n\n", annotate.Span(mergeBase))
	if err := os.MkdirAll(filepath.Join(work, "plugins"), 0o755); err != nil {
		return nil, err
	}
	p := planner{r: r, env: tofuEnv(env, work), goEnv: env, work: work, configs: map[string]string{}}
	for _, s := range stages {
		scenario, err := os.ReadFile(filepath.Join(headTree, filepath.FromSlash(scenarioPath(s))))
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("%s has no planning scenario (%s)", s, scenarioPath(s))
		}
		if err != nil {
			return nil, err
		}
		atHead, err := p.plan(headTree, "head", s, scenario)
		if err != nil {
			return nil, fmt.Errorf("%s can't be planned at the head with its scenario: %w", s, err)
		}
		fmt.Fprintf(&b, "#### %s\n\n", s)
		if info, err := os.Stat(filepath.Join(baseTree, "tofu", s)); err != nil || !info.IsDir() {
			fmt.Fprintf(&b, "%s doesn't exist at the merge base: nothing to compare.\n\n", s)
			findings = append(findings, s+" doesn't exist at the merge base")
			continue
		}
		atBase, err := p.plan(baseTree, "base", s, scenario)
		if err != nil {
			fmt.Fprintf(&b, "%s can't be planned at the merge base with the head's scenario: nothing to compare.\n\n%s\n", s, codeBlock(err.Error()))
			findings = append(findings, s+" can't be planned at the merge base (see the run page)")
			continue
		}
		diffs := differences(atBase, atHead)
		if !differs(diffs) {
			fmt.Fprintf(&b, "%s plans the same at the merge base and at the head.\n\n", s)
			continue
		}
		for _, d := range diffs {
			if len(d.lines) == 0 {
				fmt.Fprintf(&b, "Run %s plans the same.\n\n", annotate.Span(d.run))
				continue
			}
			fmt.Fprintf(&b, "Run %s:\n\n", annotate.Span(d.run))
			for _, a := range d.addresses {
				findings = append(findings, fmt.Sprintf("%s plans %s otherwise (run %s)", s, a, d.run))
			}
			for _, l := range d.lines {
				fmt.Fprintf(&b, "- %s in run %s\n", l, annotate.Span(d.run))
			}
			b.WriteString("\n")
		}
	}
	return findings, runpage.Append(get("GITHUB_STEP_SUMMARY"), stderr, b.String())
}

// lookup reads a setting from env (the last entry wins).
func lookup(env []string) func(string) string {
	return func(name string) string {
		v := ""
		for _, kv := range env {
			if k, val, ok := strings.Cut(kv, "="); ok && k == name {
				v = val
			}
		}
		return v
	}
}

// codeBlock is text as a Markdown code block whose fence no line of text can close.
func codeBlock(text string) string {
	fence := "```"
	for strings.Contains(text, fence) {
		fence += "`"
	}
	return fence + "\n" + strings.TrimRight(text, "\n") + "\n" + fence + "\n"
}
