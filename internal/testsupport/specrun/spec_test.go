package specrun_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/specrun"
)

// TestSpec runs the spec runner's own spec, spec-runner (loom's, copied as test data), with the
// runner itself.
func TestSpec(t *testing.T) {
	specrun.Test(t, "testdata/spec-runner.md", runnerSteps)
}

// runnerSteps are the step definitions of spec spec-runner: a spec under test, run in-process
// with step definitions that record what they got.
func runnerSteps() specrun.Steps {
	var (
		spec    string
		defined = specrun.Steps{}
		ran     []string
		got     = map[string]specrun.Step{}
		results []specrun.Result
	)
	result := func(name string) (specrun.Result, error) {
		for _, r := range results {
			if r.Name == name {
				return r, nil
			}
		}
		return specrun.Result{}, fmt.Errorf("no scenario %q in the results %+v", name, results)
	}
	lines := func(block string) []string { return strings.Split(strings.TrimSuffix(block, "\n"), "\n") }
	define := func(key string, err error) {
		defined[key] = func(s specrun.Step) error {
			ran = append(ran, key)
			got[key] = s
			return err
		}
	}
	return specrun.Steps{
		"the spec:": func(s specrun.Step) error { spec = s.Block; return nil },
		"the step {} is defined": func(s specrun.Step) error {
			define(s.Args[0], nil)
			return nil
		},
		"the step {} is defined to fail with {}": func(s specrun.Step) error {
			define(s.Args[0], fmt.Errorf("%s", s.Args[1]))
			return nil
		},
		"the spec is run": func(specrun.Step) error {
			results = specrun.Run(spec, func() specrun.Steps { return defined })
			return nil
		},
		"the scenario {} passed": func(s specrun.Step) error {
			r, err := result(s.Args[0])
			if err == nil && r.Err != nil {
				err = fmt.Errorf("scenario %q failed: %v", r.Name, r.Err)
			}
			return err
		},
		"the scenario {} failed": func(s specrun.Step) error {
			r, err := result(s.Args[0])
			if err == nil && r.Err == nil {
				err = fmt.Errorf("scenario %q passed", r.Name)
			}
			return err
		},
		"its failure says {}": func(s specrun.Step) error {
			for _, r := range results {
				if r.Err != nil && strings.Contains(r.Err.Error(), s.Args[0]) {
					return nil
				}
			}
			return fmt.Errorf("no failure says %q in %+v", s.Args[0], results)
		},
		"the steps ran in this order:": func(s specrun.Step) error {
			if want := lines(s.Block); !slices.Equal(ran, want) {
				return fmt.Errorf("ran %q, want %q", ran, want)
			}
			return nil
		},
		"the step {} got the arguments:": func(s specrun.Step) error {
			if args, want := got[s.Args[0]].Args, lines(s.Block); !slices.Equal(args, want) {
				return fmt.Errorf("got %q, want %q", args, want)
			}
			return nil
		},
		"the step {} got the block:": func(s specrun.Step) error {
			if block := got[s.Args[0]].Block; block != s.Block {
				return fmt.Errorf("got %q, want %q", block, s.Block)
			}
			return nil
		},
		"the spec has 1 scenario": func(specrun.Step) error {
			if len(results) != 1 {
				return fmt.Errorf("%d scenarios: %+v", len(results), results)
			}
			return nil
		},
		"the step {} did not run": func(s specrun.Step) error {
			if slices.Contains(ran, s.Args[0]) {
				return fmt.Errorf("the step %q ran", s.Args[0])
			}
			return nil
		},
	}
}
