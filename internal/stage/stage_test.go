package stage_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func TestWrongArgumentsPrintUsageAndExit2(t *testing.T) {
	for _, args := range [][]string{nil, {"plan"}, {"apply", "1-resman"}, {"plan", "1-resman", "x"}, {"plan", "-refresh=true"}, {"-h", "plan"}} {
		var out, errb bytes.Buffer
		if code := stage.Main(args, nil, &out, &errb); code != 2 || strings.TrimSpace(errb.String()) != "usage: stage plan <stage>" {
			t.Errorf("%q: %d %q", args, code, errb.String())
		}
	}
}
