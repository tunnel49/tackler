// Package run runs an external command: argv, directory, environment, captured and
// passed-through output, exit code.
package run

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// Command is one external call. Env is the whole environment (nil means empty, never
// inherited). Stdout and Stderr, when set, also receive the output as it comes. Stdin, when
// set, is the program's standard input (none otherwise).
type Command struct {
	Name           string
	Args           []string
	Dir            string
	Env            []string
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// Result is what a call left. A non-zero exit is a Result, not an error.
type Result struct {
	Code           int
	Stdout, Stderr string
}

// Runner runs external commands. Code that runs programs takes a Runner, so that tests can
// pass one that answers in-process instead of starting real programs.
type Runner interface {
	Run(Command) (Result, error)
}

// Exec is the Runner that starts the real program.
type Exec struct{}

// Run runs the command with Exec.
func (c Command) Run() (Result, error) { return Exec{}.Run(c) }

// Run starts c.Name and waits for it. The error is only for a command that could not run.
func (Exec) Run(c Command) (Result, error) {
	cmd := exec.Command(c.Name, c.Args...)
	cmd.Dir = c.Dir
	cmd.Env = append([]string{}, c.Env...)
	cmd.Stdin = c.Stdin
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = tee(&out, c.Stdout), tee(&errb, c.Stderr)
	err := cmd.Run()
	res := Result{Stdout: out.String(), Stderr: errb.String()}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		res.Code = ee.ExitCode()
		return res, nil
	}
	return res, err
}

func tee(buf *bytes.Buffer, w io.Writer) io.Writer {
	if w == nil {
		return buf
	}
	return io.MultiWriter(buf, w)
}

// Failed is nil when the command ran and exited 0. Otherwise it is an error that carries the
// program's own message (its standard error, or why it could not start), so that a caller passes
// the upstream reason on instead of hiding it. Standard output is never used: it can hold a
// token or a state.
func (r Result) Failed(err error) error {
	if err != nil {
		return err
	}
	if r.Code == 0 {
		return nil
	}
	msg := strings.TrimSpace(r.Stderr)
	if msg == "" {
		return fmt.Errorf("exit status %d, nothing on standard error", r.Code)
	}
	return fmt.Errorf("exit status %d: %s", r.Code, msg)
}
