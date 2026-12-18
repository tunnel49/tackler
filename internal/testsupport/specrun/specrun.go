// Package specrun runs the scenarios of an OpenSpec spec.md as tests: each step of a scenario
// is run through the step definition registered for its text. A copy of loom's
// internal/specrun (tunnel49/loom@ff91ed0, spec spec-runner, kept in testdata/); change it in
// loom first, then copy it here.
package specrun

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Step is one step of a scenario, as its definition gets it.
type Step struct {
	Text  string   // the step as written, after its keyword
	Args  []string // the values in backticks, in order
	Block string   // the fenced block under the step, without its fences; empty if none
}

// Steps maps a step's text to its definition.
type Steps map[string]func(Step) error

// Result is the outcome of one scenario.
type Result struct {
	Name string
	Err  error // nil when the scenario passed
}

type scenario struct {
	name  string
	steps []Step
}

// Run runs every scenario of spec. newSteps gives each scenario its own definitions.
func Run(spec string, newSteps func() Steps) []Result {
	var results []Result
	for _, sc := range parse(spec) {
		defs := newSteps()
		var err error
		for _, st := range sc.steps {
			def, ok := defs[key(st.Text)]
			if !ok {
				err = fmt.Errorf("no step definition for %q", key(st.Text))
				break
			}
			if err = def(st); err != nil {
				err = fmt.Errorf("step %q: %w", st.Text, err)
				break
			}
		}
		results = append(results, Result{Name: sc.name, Err: err})
	}
	return results
}

func parse(spec string) []scenario {
	var scenarios []scenario
	lines := strings.Split(spec, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		if indent, fence, ok := fenceOpen(line); ok {
			block, next := fenceBody(lines, i+1, indent, fence)
			i = next
			if n := len(scenarios); n > 0 && len(scenarios[n-1].steps) > 0 {
				sc := &scenarios[n-1]
				sc.steps[len(sc.steps)-1].Block = block
			}
			continue
		}
		if name, ok := strings.CutPrefix(line, "#### Scenario: "); ok {
			scenarios = append(scenarios, scenario{name: strings.TrimSpace(name)})
			continue
		}
		if len(scenarios) == 0 {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "- **"); ok {
			if _, text, ok := strings.Cut(rest, "** "); ok {
				sc := &scenarios[len(scenarios)-1]
				text = strings.TrimSpace(text)
				sc.steps = append(sc.steps, Step{Text: text, Args: args(text)})
			}
		}
	}
	return scenarios
}

// fenceOpen reports whether line opens a fenced block, with its indentation and its fence (the
// run of three or more backticks or tildes).
func fenceOpen(line string) (indent, fence string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	indent = line[:len(line)-len(trimmed)]
	for _, c := range []string{"`", "~"} {
		n := len(trimmed) - len(strings.TrimLeft(trimmed, c))
		if n >= 3 {
			return indent, trimmed[:n], true
		}
	}
	return "", "", false
}

// fenceBody reads a fenced block's lines from lines[start] up to its closing fence, without the
// fence's indentation, and returns them with the index of the closing fence.
func fenceBody(lines []string, start int, indent, fence string) (string, int) {
	var b strings.Builder
	for i := start; i < len(lines); i++ {
		trimmed := strings.TrimLeft(lines[i], " ")
		if strings.HasPrefix(trimmed, fence) && strings.Trim(trimmed, fence[:1]) == "" {
			return b.String(), i
		}
		b.WriteString(strings.TrimPrefix(lines[i], indent))
		b.WriteString("\n")
	}
	return b.String(), len(lines)
}

// key is the text a step's definition is registered under: the step's text with each value in
// backticks written as {}.
func key(text string) string {
	parts := strings.Split(text, "`")
	var b strings.Builder
	for i, p := range parts {
		if i%2 == 1 && i < len(parts)-1 {
			b.WriteString("{}")
		} else {
			if i%2 == 1 {
				b.WriteString("`")
			}
			b.WriteString(p)
		}
	}
	return b.String()
}

// args are the values in backticks of a step's text, in order.
func args(text string) []string {
	parts := strings.Split(text, "`")
	var values []string
	for i := 1; i < len(parts)-1; i += 2 {
		values = append(values, parts[i])
	}
	return values
}

// Test runs every scenario of the spec at path as a subtest of t, named by the scenario. A spec
// that can't be read, or has no scenario, fails t.
func Test(t *testing.T, path string, newSteps func() Steps) {
	t.Helper()
	spec, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading the spec: %v", err)
	}
	results := Run(string(spec), newSteps)
	if len(results) == 0 {
		t.Fatalf("the spec %s has no scenario", path)
	}
	for _, r := range results {
		t.Run(r.Name, func(t *testing.T) {
			if r.Err != nil {
				t.Fatal(r.Err)
			}
		})
	}
}
