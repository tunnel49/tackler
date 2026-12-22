package planid_test

// Unit tests of the read of the checkout's git tree (design.md Decision 1 of
// bind-plan-to-tree).

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/planid"
	"github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Scenario: Another commit with the same files is accepted (real git: the tree follows the
// committed files, not the commit nor what a run leaves in the checkout).
func TestTreeFollowsTheCommittedFiles(t *testing.T) {
	dir := t.TempDir()
	env := append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=a", "GIT_AUTHOR_EMAIL=a@example.com", "GIT_COMMITTER_NAME=a", "GIT_COMMITTER_EMAIL=a@example.com")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir, cmd.Env = dir, env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	tree := func() string {
		t.Helper()
		sha, err := planid.Tree(run.Exec{}, dir, env)
		if err != nil {
			t.Fatal(err)
		}
		return sha
	}
	write(t, dir, map[string]string{"main.tf": "one"})
	git("init", "-q")
	git("add", ".")
	git("commit", "-qm", "first")
	first := tree()
	git("commit", "-q", "--allow-empty", "-m", "second")
	write(t, dir, map[string]string{"plan.tfplan": "left by a run"})
	if second := tree(); second != first {
		t.Errorf("another commit with the same files has tree %s, want %s", second, first)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("commit", "-qam", "third")
	if third := tree(); third == first {
		t.Errorf("a commit with other files has the same tree %s", third)
	}
}

// Scenarios: The checkout's tree can't be read; Apply's own files can't be read
func TestTreeRefusesWhatIsNotATree(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		want   string
	}{
		"git fails":  {fakecli.Answer{Stderr: "fatal: not a git repository\n", Exit: 128}, "fatal: not a git repository"},
		"no tree":    {fakecli.Answer{Stdout: "\n"}, "not a git tree"},
		"not a tree": {fakecli.Answer{Stdout: "HEAD^{tree}\n"}, "not a git tree"},
	} {
		t.Run(name, func(t *testing.T) {
			fake := fakecli.InProcess(t)
			fake.Answer(t, fakecli.Prefix(tc.answer, "git"))
			sha, err := planid.Tree(fake.Runner(), t.TempDir(), nil)
			if sha != "" || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("got %q, %v; want an error with %q", sha, err, tc.want)
			}
		})
	}
}
