// Package run runs external commands (gcloud, tofu) for Tackler's commands, behind an interface
// so their logic can be tested without them.
package run

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Opts are how one command runs.
type Opts struct {
	Dir    string
	Env    map[string]string // set on top of the inherited environment
	Drop   []string          // prefixes of inherited variables to leave out (Env still applies)
	Stream bool              // copy output to the runner's Out as well (the job log)
}

// Result is what a command left. A non-zero exit is a Result, not an error.
type Result struct {
	Code           int
	Stdout, Stderr string
}

// Runner runs a command.
type Runner interface {
	Run(ctx context.Context, name string, args []string, o Opts) (Result, error)
}

// Exec runs real commands. Out receives streamed output (os.Stdout when nil).
type Exec struct{ Out io.Writer }

// Run runs name with args. The error is only for a command that couldn't run.
func (e Exec) Run(ctx context.Context, name string, args []string, o Opts) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = o.Dir
	cmd.Env = environ(o)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if o.Stream {
		out := e.Out
		if out == nil {
			out = os.Stdout
		}
		cmd.Stdout, cmd.Stderr = io.MultiWriter(&stdout, out), io.MultiWriter(&stderr, out)
	}
	err := cmd.Run()
	res := Result{Stdout: stdout.String(), Stderr: stderr.String()}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.Code = ee.ExitCode()
		return res, nil
	}
	return res, err
}

func environ(o Opts) []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if _, set := o.Env[k]; set || dropped(k, o.Drop) {
			continue
		}
		env = append(env, kv)
	}
	for k, v := range o.Env {
		env = append(env, k+"="+v)
	}
	return env
}

func dropped(k string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(k, p) {
			return true
		}
	}
	return false
}
