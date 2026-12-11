// Package stage is the logic of the stage command (openspec/specs/stage-plan).
package stage

import (
	"fmt"
	"io"
	"strings"
)

const usage = "usage: stage plan <stage>"

// Main runs the command with its arguments and environment and returns the exit code.
func Main(args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "plan" || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	cfg, problems := settings(env)
	if len(problems) > 0 {
		return stop(stderr, strings.Join(problems, "; "))
	}
	_ = cfg
	return 0
}

// config holds the checked settings.
type config struct {
	seed, bucket, key, output, summary string
}

// settings reads the settings and lists every one that is missing.
func settings(env []string) (config, []string) {
	get := lookup(env)
	c := config{seed: get("SEED_PROJECT"), bucket: get("STATE_BUCKET"), key: get("STATE_KEY"),
		output: get("GITHUB_OUTPUT"), summary: get("GITHUB_STEP_SUMMARY")}
	var missing []string
	for _, s := range []struct{ name, value string }{
		{"SEED_PROJECT", c.seed}, {"STATE_BUCKET", c.bucket}, {"STATE_KEY", c.key},
		{"GITHUB_OUTPUT", c.output}, {"GITHUB_STEP_SUMMARY", c.summary},
	} {
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	if len(missing) > 0 {
		return c, []string{"missing settings: " + strings.Join(missing, ", ")}
	}
	return c, nil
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

// stop reports why the command stopped and returns exit code 1.
func stop(stderr io.Writer, msg string) int {
	fmt.Fprintln(stderr, "::error::"+msg)
	return 1
}
