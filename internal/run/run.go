// Package run runs an external command: argv, directory, environment, captured and
// passed-through output, exit code.
package run

import (
	"bytes"
	"errors"
	"io"
	"os/exec"
)

// Command is one external call. Env is the whole environment (nil means empty, never
// inherited). Stdout and Stderr, when set, also receive the output as it comes.
type Command struct {
	Name           string
	Args           []string
	Dir            string
	Env            []string
	Stdout, Stderr io.Writer
	// Stdin, when set, is the command's standard input.
	Stdin io.Reader
}

// Result is what a call left. A non-zero exit is a Result, not an error.
type Result struct {
	Code           int
	Stdout, Stderr string
}

// Run runs the command. The error is only for a command that could not run.
func (c Command) Run() (Result, error) {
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
