package planid

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// treeForm is a git tree's full ID, SHA-1 or SHA-256.
var treeForm = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)

// Tree is the git tree of the commit checked out in dir: equal trees are identical files,
// whichever commit holds them (design.md Decision 1 of bind-plan-to-tree). Files a run leaves
// in the checkout don't change it.
func Tree(r run.Runner, dir string, env []string) (string, error) {
	res, err := r.Run(run.Command{Name: "git", Dir: dir, Env: env, Args: []string{"rev-parse", "--verify", "HEAD^{tree}"}})
	if err := res.Failed(err); err != nil {
		return "", fmt.Errorf("can't read the checkout's git tree: %w", err)
	}
	tree := strings.TrimSpace(res.Stdout)
	if !treeForm.MatchString(tree) {
		return "", fmt.Errorf("can't read the checkout's git tree: git answered %s, not a git tree", quote(tree))
	}
	return tree, nil
}

// Short is the first 12 digits of a tree's ID, as messages and the run page show it.
func Short(tree string) string {
	if len(tree) > 12 {
		return tree[:12]
	}
	return tree
}
