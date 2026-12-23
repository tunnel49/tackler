// Package manualissue is the logic of the manual-issue command
// (openspec/specs/manual-steps-issue): it keeps the one issue that lists the stage 2 modules
// left out and the steps only the owner can take, from what the Plan run handed on.
package manualissue

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/runpage"
)

const usage = "usage: manual-issue"

// StepsFile is what the Plan run hands on in the working directory (spec plan-run).
const StepsFile = "manual-steps.json"

// settings are the settings the command needs, in the order a stop names them.
var settings = []string{"GITHUB_REPOSITORY", "GITHUB_API_URL", "GITHUB_TOKEN", "GITHUB_SERVER_URL", "GITHUB_RUN_ID", "GITHUB_REF", "GITHUB_STEP_SUMMARY"}

// Main runs the command manual-issue in dir with its arguments and environment and returns
// the exit code.
func Main(dir string, args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	data, err := os.ReadFile(filepath.Join(dir, StepsFile))
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stdout, "The Plan run didn't plan stage 2-github: the steps issue is left as it is.")
		return 0
	}
	if err != nil {
		return stop(stderr, "can't read "+StepsFile+": "+err.Error())
	}
	get := lookup(env)
	var missing []string
	for _, s := range settings {
		if get(s) == "" {
			missing = append(missing, s)
		}
	}
	if len(missing) > 0 {
		return stop(stderr, "missing settings: "+strings.Join(missing, ", "))
	}
	steps, err := parseSteps(data)
	if err != nil {
		return stop(stderr, err.Error())
	}
	if get("GITHUB_REF") != "refs/heads/main" {
		fmt.Fprintln(stdout, "The Plan run is of another branch, and the steps issue describes main: it is left as it is.")
		return 0
	}
	run := strings.TrimSuffix(get("GITHUB_SERVER_URL"), "/") + "/" + get("GITHUB_REPOSITORY") + "/actions/runs/" + get("GITHUB_RUN_ID")
	c := newClient(get("GITHUB_API_URL"), get("GITHUB_REPOSITORY"), get("GITHUB_TOKEN"))
	found, err := c.find()
	if err != nil {
		return stop(stderr, err.Error())
	}
	if len(steps) == 0 {
		if found == nil {
			fmt.Fprintln(stdout, "Stage 2-github leaves no module out, and there is no steps issue to close.")
			return 0
		}
		if err := c.edit(found.Number, map[string]any{"state": "closed", "state_reason": "completed"}, "can't close the steps issue "+found.HTMLURL); err != nil {
			return stop(stderr, err.Error())
		}
		return report(get("GITHUB_STEP_SUMMARY"), stdout, stderr, "Stage 2-github leaves no module out: closed the steps issue "+found.HTMLURL)
	}
	labelled, err := c.labelExists()
	if err != nil {
		return stop(stderr, err.Error())
	}
	if found != nil {
		fields := map[string]any{"body": body(steps, run)}
		if labelled && !found.hasLabel(Label) {
			labels := []string{Label}
			for _, l := range found.Labels {
				labels = append(labels, l.Name)
			}
			fields["labels"] = labels
		}
		if err := c.edit(found.Number, fields, "can't update the steps issue "+found.HTMLURL); err != nil {
			return stop(stderr, err.Error())
		}
		return report(get("GITHUB_STEP_SUMMARY"), stdout, stderr, "Updated the steps issue: "+found.HTMLURL)
	}
	opened, err := c.open(body(steps, run), labelled)
	if err != nil {
		return stop(stderr, err.Error())
	}
	return report(get("GITHUB_STEP_SUMMARY"), stdout, stderr, "Opened the steps issue: "+opened.HTMLURL)
}

// body is the issue's text: a line per module left out, and the run it comes from.
func body(steps []Step, run string) string {
	var b strings.Builder
	b.WriteString("Stage 2-github leaves out these modules until their Apps are ready. Each line says what is missing and what to do.\n\n")
	for _, s := range steps {
		fmt.Fprintf(&b, "- `%s`: %s\n", s.Module, s.Reason)
	}
	fmt.Fprintf(&b, "\nFrom Setup · Plan run %s. Setup · Plan keeps this issue: it updates it after each run that plans stage 2-github, and closes it once nothing is left out.\n", run)
	return b.String()
}

// report says what was done on stdout and in the run page's section (and its log copy, on
// stderr).
func report(summary string, stdout, stderr io.Writer, what string) int {
	fmt.Fprintln(stdout, what)
	if err := runpage.Append(summary, stderr, "## Steps to take by hand\n\n"+what+"\n"); err != nil {
		return stop(stderr, "can't write GITHUB_STEP_SUMMARY: "+err.Error())
	}
	return 0
}

// Step is a module the Plan run left out, and why, with what to do.
type Step struct {
	Module string `json:"module"`
	Reason string `json:"reason"`
}

// parseSteps reads what the Plan run handed on: a JSON list of steps, each with a module and a
// reason.
func parseSteps(data []byte) ([]Step, error) {
	bad := func(why string) error {
		return errors.New(StepsFile + " is not a list of modules left out, each with a module and a reason: " + why)
	}
	var steps []Step
	if err := json.Unmarshal(data, &steps); err != nil {
		return nil, bad(err.Error())
	}
	if steps == nil {
		return nil, bad("it is null")
	}
	for i, s := range steps {
		if s.Module == "" || s.Reason == "" {
			return nil, bad(fmt.Sprintf("item %d has no module or no reason", i+1))
		}
	}
	return steps, nil
}

// lookup returns the value of a variable in env, the last one winning as in exec.
func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

// stop reports why the command stops and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	annotate.Error(stderr, msg)
	return 1
}
