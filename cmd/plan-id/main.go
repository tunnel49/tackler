// plan-id — seal the plans for Apply, and check them there (internal/planid).
//
//	plan-id seal tofu        in Setup · Plan, after the plans: writes the record, prints the plan ID
//	plan-id check-run r.json in Setup · Apply, before the download: is PLAN_ID's run a plan of this commit?
//	plan-id open tofu        in Setup · Apply, after the download: do the files match PLAN_ID?
//
// seal reads GITHUB_RUN_ID, GITHUB_SHA, REFRESH, CHANGES_<n>, GENERATION_<n> (n = 0, 1, 2) and
// MODULES, and writes the ID to GITHUB_OUTPUT (id) and the run page (GITHUB_STEP_SUMMARY).
// check-run and open read PLAN_ID, GITHUB_SHA and GITHUB_REPOSITORY; open writes refresh,
// changes_<n>, generation_<n> and modules to GITHUB_OUTPUT.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tunnel49/tackler/internal/planid"
)

var roots = []string{"0-bootstrap", "1-resman", "2-workloads"}

func main() {
	os.Exit(cli(os.Args[1:], os.Getenv, os.Stdout))
}

// cli is the whole command, with its environment passed in so tests can run it.
func cli(args []string, getenv func(string) string, out io.Writer) int {
	if len(args) != 2 {
		fmt.Fprintln(out, "usage: plan-id seal|open <dir> | plan-id check-run <run.json>")
		return 2
	}
	var err error
	switch args[0] {
	case "seal":
		err = seal(args[1], getenv, out)
	case "check-run":
		err = checkRun(args[1], getenv, out)
	case "open":
		err = open(args[1], getenv, out)
	default:
		fmt.Fprintln(out, "usage: plan-id seal|open <dir> | plan-id check-run <run.json>")
		return 2
	}
	if err != nil {
		fmt.Fprintf(out, "::error title=plan ID::%s\n", err)
		return 1
	}
	return 0
}

func seal(dir string, getenv func(string) string, out io.Writer) error {
	m := planid.Meta{RunID: getenv("GITHUB_RUN_ID"), HeadSHA: getenv("GITHUB_SHA"), Refresh: getenv("REFRESH"),
		Changes: map[string]bool{}, Generation: map[string]string{}, Modules: []string{}}
	for i, r := range roots {
		m.Changes[r] = getenv(fmt.Sprintf("CHANGES_%d", i)) == "true"
		if g := getenv(fmt.Sprintf("GENERATION_%d", i)); g != "" {
			m.Generation[r] = g
		}
	}
	if mods := getenv("MODULES"); mods != "" {
		if err := json.Unmarshal([]byte(mods), &m.Modules); err != nil {
			return fmt.Errorf("MODULES: %w", err)
		}
	}
	id, err := planid.Seal(dir, m)
	if err != nil {
		return err
	}
	if err := appendFile(getenv("GITHUB_OUTPUT"), "id="+id+"\n"); err != nil {
		return err
	}
	link := fmt.Sprintf("%s/%s/actions/workflows/apply.yaml", getenv("GITHUB_SERVER_URL"), getenv("GITHUB_REPOSITORY"))
	summary := fmt.Sprintf("## To apply these plans\n\nPlan ID: `%s`\n\n"+
		"Open [Setup · Apply](%s) → **Run workflow**, paste the plan ID, and run it. Starting that run yourself is the approval: "+
		"Google lets only the approver's own first attempt of it act as the -rw service accounts. "+
		"It applies exactly these files, kept for a day, and only while main is still at %.12s.\n\n", id, link, m.HeadSHA)
	if err := appendFile(getenv("GITHUB_STEP_SUMMARY"), summary); err != nil {
		return err
	}
	fmt.Fprintln(out, "Plan ID:", id)
	return nil
}

func checkRun(file string, getenv func(string) string, out io.Writer) error {
	runID, _, err := planid.Parse(getenv("PLAN_ID"))
	if err != nil {
		return err
	}
	b, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	var run planid.Run
	if err := json.Unmarshal(b, &run); err != nil {
		return fmt.Errorf("run %s: %w", runID, err)
	}
	if err := planid.CheckRun(run, runID, getenv("GITHUB_REPOSITORY"), getenv("GITHUB_SHA")); err != nil {
		return err
	}
	fmt.Fprintf(out, "Run %s is a finished plan of main at %.12s.\n", runID, run.HeadSHA)
	return appendFile(getenv("GITHUB_OUTPUT"), "run="+runID+"\n")
}

func open(dir string, getenv func(string) string, out io.Writer) error {
	m, err := planid.Open(dir, getenv("PLAN_ID"), getenv("GITHUB_SHA"))
	if err != nil {
		return err
	}
	mods, _ := json.Marshal(m.Modules)
	var b strings.Builder
	fmt.Fprintf(&b, "refresh=%s\nmodules=%s\n", m.Refresh, mods)
	for i, r := range roots {
		fmt.Fprintf(&b, "changes_%d=%t\ngeneration_%d=%s\n", i, m.Changes[r], i, m.Generation[r])
	}
	fmt.Fprintf(out, "Plan %s matches its files.\n", strings.TrimSpace(getenv("PLAN_ID")))
	return appendFile(getenv("GITHUB_OUTPUT"), b.String())
}

func appendFile(name, s string) error {
	if name == "" {
		return nil
	}
	f, err := os.OpenFile(name, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(s)
	return err
}
