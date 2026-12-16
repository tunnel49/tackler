package plancompare

import (
	"archive/tar"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// git runs git with args in dir and returns its standard output, or an error that carries
// git's own message.
func git(r run.Runner, dir string, env []string, args ...string) (string, error) {
	res, err := r.Run(run.Command{Name: "git", Dir: dir, Env: env, Args: args})
	if err := res.Failed(err); err != nil {
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return res.Stdout, nil
}

// checkout writes commit's tree under work/name (design.md, Decision 2: git archive, then
// extracted here) and returns its directory.
func checkout(r run.Runner, dir string, env []string, work, name, commit string) (string, error) {
	archive := filepath.Join(work, name+".tar")
	if _, err := git(r, dir, env, "archive", "--format=tar", "--output="+archive, commit); err != nil {
		return "", err
	}
	tree := filepath.Join(work, name)
	if err := extract(archive, tree); err != nil {
		return "", fmt.Errorf("the tree of %s: %w", commit, err)
	}
	return tree, nil
}

// extract writes the regular files and directories of the tar archive at path under dst.
func extract(path, dst string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	tr := tar.NewReader(f)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		name := filepath.FromSlash(h.Name)
		if !filepath.IsLocal(name) {
			return fmt.Errorf("%s: a path outside the tree", h.Name)
		}
		target := filepath.Join(dst, name)
		switch h.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(h.Mode).Perm()|0o600)
			if err != nil {
				return err
			}
			_, err = io.Copy(out, tr)
			if cerr := out.Close(); err == nil {
				err = cerr
			}
			if err != nil {
				return err
			}
		}
	}
}

// stageName is a stage directory's name under tofu/.
var stageName = regexp.MustCompile(`^[0-9]+-[a-z0-9-]+$`)

// stagesOf is the stages of the tree, sorted.
func stagesOf(tree string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(tree, "tofu"))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var stages []string
	for _, e := range entries {
		if e.IsDir() && stageName.MatchString(e.Name()) {
			stages = append(stages, e.Name())
		}
	}
	sort.Strings(stages)
	return stages, nil
}
