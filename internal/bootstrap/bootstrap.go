// Package bootstrap is the logic of the gcp-bootstrap command
// (openspec/specs/bootstrap-program): the one-time bootstrap program, run by hand by an
// organization admin, that sets up a new organization by applying the whole of stage 0's own
// code. PLAN=1 previews the run and changes nothing.
package bootstrap

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Settings are the program's settings, read from the environment (design.md Decision 2).
type Settings struct {
	Project, Org, Billing, Repo string
	Plan                        bool
}

// Usage says what the program does.
const Usage = `usage: gcp-bootstrap
  sets up a new organization: applies the whole of stage 0's own code and moves
  its state into the state bucket; it takes no argument
Settings come from the environment; PLAN=1 previews (docs/bootstrap.md).`

// Main runs the program in dir (the current directory when empty), with environ as its
// environment, every external program (gcloud and the downloaded tofu) through r, and returns
// its exit code. It takes no argument: any prints the usage.
func Main(r run.Runner, dir string, args, environ []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		fmt.Fprintln(stderr, Usage)
		return 2
	}
	if dir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return stopped(stderr, err)
		}
		dir = wd
	}
	return newOrgMain(r, dir, environ, stdout, stderr)
}

// IsNotFound reports whether gcloud's error output says the object doesn't exist (main's test).
func IsNotFound(stderr string) bool {
	s := strings.ToLower(stderr)
	return strings.Contains(s, "not_found") || strings.Contains(s, "not found")
}

// stopped reports why the run stopped (main's words) and gives the exit code.
func stopped(stderr io.Writer, err error) int {
	fmt.Fprintln(stderr, "Stopped:", err)
	fmt.Fprintln(stderr, "Fix the cause and run it again; it picks up from what exists.")
	return 1
}
