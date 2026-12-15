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
)

const usage = "usage: manual-issue"

// StepsFile is what the Plan run hands on in the working directory (spec plan-run).
const StepsFile = "manual-steps.json"

// settings are the settings the command needs, in the order a stop names them.
var settings = []string{"GITHUB_REPOSITORY", "GITHUB_API_URL", "GITHUB_TOKEN", "GITHUB_SERVER_URL", "GITHUB_RUN_ID", "GITHUB_STEP_SUMMARY"}

// Main runs the command manual-issue in dir with its arguments and environment and returns
// the exit code.
func Main(dir string, args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	data, err := os.ReadFile(filepath.Join(dir, StepsFile))
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(stdout, "The Plan run didn't plan stage 2-workloads: the steps issue is left as it is.")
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
	if _, err := parseSteps(data); err != nil {
		return stop(stderr, err.Error())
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
