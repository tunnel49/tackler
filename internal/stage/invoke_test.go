package stage_test

import (
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
	"github.com/tunnel49/tackler/internal/testsupport/inproc"
)

// options are one call of stage.Main: its arguments and the rest of the invocation.
type options struct {
	Args []string
	inproc.Invocation
}

// runStage calls stage.Main in-process with o's arguments and f's runner.
func runStage(t *testing.T, f *fakecli.Fake, o options) inproc.Result {
	t.Helper()
	inv := o.Invocation
	inv.Fake = f
	inv.Files = withPlaces(inv.Files, inv.Dirs)
	f.Answer(t, fakecli.Exact(fakecli.Answer{Stdout: bucketsListing}, "gcloud", bucketsCall...))
	return inproc.Invoke(t, inv, func(dir string, env []string, stdout, stderr io.Writer) int {
		return stage.Main(f.Runner(), "", dir, o.Args, env, stdout, stderr)
	})
}

// withPlaces is files with the state place of each stage that has a directory in dirs or a file
// in files and names none: the bucket example-state, under the stage's name, with the accounts
// tackler-<name>.
func withPlaces(files map[string]string, dirs []string) map[string]string {
	all := maps.Clone(files)
	if all == nil {
		all = map[string]string{}
	}
	dirs = slices.Clone(dirs)
	for name := range files {
		dirs = append(dirs, path.Dir(name))
	}
	for _, dir := range dirs {
		parent, st := path.Split(dir)
		_, name, ok := strings.Cut(st, "-")
		if _, named := all[dir+"/"+stage.PlaceFile]; parent == "tofu/" && ok && !named {
			all[dir+"/"+stage.PlaceFile] = `{"bucket": "example-state", "prefix": "` + st + `", "accounts": "tackler-` + name + `"}`
		}
	}
	return all
}
