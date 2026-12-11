package run

import (
	"context"
	"strings"
)

// Call is one command a Fake was asked to run.
type Call struct {
	Name string
	Args []string
	Opts Opts
}

// Line is the command as one string, for assertions: "gcloud storage objects describe …".
func (c Call) Line() string { return strings.TrimSpace(c.Name + " " + strings.Join(c.Args, " ")) }

// Fake records calls and answers from Responses: the first key that prefixes the command line
// wins. Unmatched commands succeed with no output.
type Fake struct {
	Calls     []Call
	Responses []Response
	// OnRun, if set, is called for every command before it is answered (to create files a
	// real command would leave behind).
	OnRun func(Call)
}

// Response answers commands whose line starts with Prefix.
type Response struct {
	Prefix string
	Result Result
}

func (f *Fake) Run(_ context.Context, name string, args []string, o Opts) (Result, error) {
	c := Call{Name: name, Args: args, Opts: o}
	f.Calls = append(f.Calls, c)
	if f.OnRun != nil {
		f.OnRun(c)
	}
	for _, r := range f.Responses {
		if strings.HasPrefix(c.Line(), r.Prefix) {
			return r.Result, nil
		}
	}
	return Result{}, nil
}

// Lines returns every recorded command line.
func (f *Fake) Lines() []string {
	out := make([]string, len(f.Calls))
	for i, c := range f.Calls {
		out[i] = c.Line()
	}
	return out
}
