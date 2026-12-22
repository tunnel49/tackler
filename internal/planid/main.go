package planid

import (
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/run"
)

const usage = "usage: plan-id check-run | plan-id open <dir>"

var repoForm = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Main runs the command plan-id in the working directory dir ("" is the current directory),
// Apply's checkout, with its arguments and environment and returns the exit code. It runs git
// through r, to read the checkout's tree.
// Settings come from the environment, so a value the approver typed never reaches a command
// line.
func Main(r run.Runner, dir string, args, env []string, stdout, stderr io.Writer) int {
	open := len(args) == 2 && args[0] == "open" && !strings.HasPrefix(args[1], "-")
	if !open && (len(args) != 1 || args[0] != "check-run") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	get := lookup(env)
	names := []string{"PLAN_ID", "GITHUB_REPOSITORY", "GITHUB_API_URL", "GITHUB_TOKEN", "GITHUB_OUTPUT"}
	if open {
		names = []string{"PLAN_ID", "GITHUB_OUTPUT"}
	}
	if problems := settings(get, names); len(problems) > 0 {
		return refuse(stderr, strings.Join(problems, "; "))
	}
	id, _ := ParseID(get("PLAN_ID"))
	output := In(dir, get("GITHUB_OUTPUT"))
	tree, err := Tree(r, dir, env)
	if err != nil {
		return refuse(stderr, err.Error())
	}
	if open {
		rec, err := Open(dir, args[1], get("PLAN_ID"), tree)
		if err != nil {
			return refuse(stderr, err.Error())
		}
		imports := make([]string, len(rec.Imports))
		for i, im := range rec.Imports {
			imports[i] = im.To
		}
		if err := appendTo(output, fmt.Sprintf("stage=%s\nstate-generation=%s\nmodules=%s\nuntaint=%s\nimports=%s\n",
			rec.Stage, rec.StateGeneration, strings.Join(rec.Modules, ","), strings.Join(rec.Untaint, " "), strings.Join(imports, " "))); err != nil {
			return refuse(stderr, "can't write GITHUB_OUTPUT: "+oneLine(err))
		}
		if rec.Move != nil {
			if err := appendTo(output, "move-from="+rec.Move.From+"\nmove-to="+rec.Move.To+"\n"); err != nil {
				return refuse(stderr, "can't write GITHUB_OUTPUT: "+oneLine(err))
			}
		}
		fmt.Fprintf(stdout, "Plan %s matches its files.\n", id)
		return 0
	}
	repo := get("GITHUB_REPOSITORY")
	got, err := Client{APIURL: get("GITHUB_API_URL"), Token: get("GITHUB_TOKEN")}.Run(repo, id.Run)
	if err == nil {
		err = CheckRun(got, id.Run, repo, tree)
	}
	if err != nil {
		return refuse(stderr, err.Error())
	}
	if err := appendTo(output, "run="+id.Run+"\n"); err != nil {
		return refuse(stderr, "can't write GITHUB_OUTPUT: "+oneLine(err))
	}
	fmt.Fprintf(stdout, "Plan run %s is a finished plan of the files main has now (git tree %s).\n", id.Run, Short(tree))
	return 0
}

// settings lists every one of names that is missing or malformed.
func settings(get func(string) string, names []string) []string {
	var missing, problems []string
	for _, name := range names {
		v := get(name)
		if v == "" {
			missing = append(missing, name)
			continue
		}
		switch name {
		case "PLAN_ID":
			if _, err := ParseID(v); err != nil {
				problems = append(problems, err.Error())
			}
		case "GITHUB_REPOSITORY":
			if !repoForm.MatchString(v) {
				problems = append(problems, fmt.Sprintf("GITHUB_REPOSITORY is not <owner>/<name>: %s", quote(v)))
			}
		case "GITHUB_API_URL":
			if u, err := url.Parse(v); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
				problems = append(problems, fmt.Sprintf("GITHUB_API_URL is not an http or https URL: %s", quote(v)))
			}
		}
	}
	if len(missing) > 0 {
		problems = append([]string{"missing settings: " + strings.Join(missing, ", ")}, problems...)
	}
	return problems
}

// lookup returns the value of a variable in env, the last one winning as in exec.
func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

// appendTo appends text to a file.
func appendTo(path, text string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(text)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// refuse reports why the command refused and returns exit code 1.
func refuse(stderr io.Writer, msg string) int {
	annotate.Error(stderr, msg)
	return 1
}
