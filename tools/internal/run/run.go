// Package run executes commands behind an interface, so the tools can be tested with a fake.
package run

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Opts configures one command.
type Opts struct {
	Dir   string
	Env   map[string]string // added to this process's environment
	Stdin string
	// Stream passes output through to this process (logs) instead of capturing it.
	Stream bool
}

// Result is what a command left behind. Stdout is empty when streamed.
type Result struct {
	Code   int
	Stdout string
	Stderr string
}

// Runner runs a command. A non-zero exit is not an error; failing to start one is.
type Runner interface {
	Run(ctx context.Context, name string, args []string, o Opts) (Result, error)
}

// Exec runs real commands.
type Exec struct{}

func (Exec) Run(ctx context.Context, name string, args []string, o Opts) (Result, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = o.Dir
	if len(o.Env) > 0 {
		cmd.Env = os.Environ()
		for k, v := range o.Env {
			cmd.Env = append(cmd.Env, k+"="+v)
		}
	}
	if o.Stdin != "" {
		cmd.Stdin = strings.NewReader(o.Stdin)
	}
	var out, errb bytes.Buffer
	if o.Stream {
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	} else {
		cmd.Stdout, cmd.Stderr = &out, &errb
	}
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		return Result{Code: ee.ExitCode(), Stdout: out.String(), Stderr: errb.String()}, nil
	}
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", name, err)
	}
	return Result{Stdout: out.String(), Stderr: errb.String()}, nil
}

// Output runs a command and returns its trimmed stdout, or an error on a non-zero exit.
func Output(ctx context.Context, r Runner, name string, args []string, o Opts) (string, error) {
	res, err := r.Run(ctx, name, args, o)
	if err != nil {
		return "", err
	}
	if res.Code != 0 {
		return "", fmt.Errorf("%s %s: exit %d: %s", name, strings.Join(args, " "), res.Code, strings.TrimSpace(res.Stderr))
	}
	return strings.TrimSpace(res.Stdout), nil
}
