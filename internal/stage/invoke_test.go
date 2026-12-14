package stage_test

import (
	"io"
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
	return inproc.Invoke(t, inv, func(dir string, env []string, stdout, stderr io.Writer) int {
		return stage.Main(f.Runner(), "", dir, o.Args, env, stdout, stderr)
	})
}
