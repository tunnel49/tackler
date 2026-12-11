// Command fakecli is a fake gcloud, tofu and gh for the behaviour tests (tests/behaviour). The tests
// put it on PATH under those names; the commands under test run it as they would the real one.
//
// It answers from $FAKE_DIR/rules.json and appends each call to $FAKE_DIR/calls.jsonl. A rule
// answers the first command whose line ("gcloud kms keys list …") starts with its prefix, and
// may answer only once; it may also create a file in the working directory (as `tofu plan
// -out=plan.tfplan` would). Unmatched commands succeed with no output, except describe commands,
// which fail like gcloud's NOT_FOUND when describe_missing is set.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Rules is $FAKE_DIR/rules.json.
type Rules struct {
	Rules           []Rule `json:"rules"`
	DescribeMissing bool   `json:"describe_missing"`
}

// Rule is one scripted answer.
type Rule struct {
	Prefix string `json:"prefix"`
	// Contains, if set, must also appear in the line: for a flag a real command refuses.
	Contains string `json:"contains"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	Code     int    `json:"code"`
	Once     bool   `json:"once"`
	// Creates, if set, is a file the command writes in its working directory.
	Creates string `json:"creates"`
	Used    bool   `json:"used"`
}

// Call is one line of $FAKE_DIR/calls.jsonl.
type Call struct {
	Line  string            `json:"line"`
	Dir   string            `json:"dir"`
	Stdin string            `json:"stdin,omitempty"`
	Env   map[string]string `json:"env,omitempty"`   // credentials and settings the command was given
	Files map[string]string `json:"files,omitempty"` // contents of files named in the arguments
}

func main() {
	dir := os.Getenv("FAKE_DIR")
	if dir == "" {
		fmt.Fprintln(os.Stderr, "fake cli: FAKE_DIR is not set")
		os.Exit(127)
	}
	line := strings.TrimSpace(filepath.Base(os.Args[0]) + " " + strings.Join(os.Args[1:], " "))
	call := Call{Line: line, Env: map[string]string{}, Files: map[string]string{}}
	call.Dir, _ = os.Getwd()
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		for _, p := range []string{"GOOGLE_", "CLOUDSDK_", "TF_VAR_", "TF_ENCRYPTION", "GH_"} {
			if strings.HasPrefix(k, p) {
				call.Env[k] = v
			}
		}
	}
	for _, a := range os.Args[1:] {
		if st, err := os.Stat(a); err == nil && st.Mode().IsRegular() {
			b, _ := os.ReadFile(a)
			call.Files[a] = string(b)
		}
	}
	if st, _ := os.Stdin.Stat(); st != nil && st.Mode()&os.ModeCharDevice == 0 {
		b, _ := io.ReadAll(os.Stdin)
		call.Stdin = string(b)
	}

	rulesPath := filepath.Join(dir, "rules.json")
	var rules Rules
	if b, err := os.ReadFile(rulesPath); err == nil {
		if err := json.Unmarshal(b, &rules); err != nil {
			fmt.Fprintln(os.Stderr, "fake cli: rules.json:", err)
			os.Exit(127)
		}
	}
	f, err := os.OpenFile(filepath.Join(dir, "calls.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		_ = json.NewEncoder(f).Encode(call)
		f.Close()
	}

	for i := range rules.Rules {
		r := &rules.Rules[i]
		if r.Used || !strings.HasPrefix(line, r.Prefix) || !strings.Contains(line, r.Contains) {
			continue
		}
		if r.Once {
			r.Used = true
			b, _ := json.Marshal(rules)
			_ = os.WriteFile(rulesPath, b, 0o644)
		}
		if r.Creates != "" {
			_ = os.WriteFile(filepath.Join(call.Dir, r.Creates), []byte("fake "+r.Creates), 0o644)
		}
		fmt.Print(r.Stdout)
		fmt.Fprint(os.Stderr, r.Stderr)
		os.Exit(r.Code)
	}
	if rules.DescribeMissing && strings.Contains(" "+strings.Join(os.Args[1:], " ")+" ", " describe ") {
		fmt.Fprintln(os.Stderr, "ERROR: NOT_FOUND")
		os.Exit(1)
	}
}
