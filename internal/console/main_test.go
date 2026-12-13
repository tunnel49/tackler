package console_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/console"
)

// Scenario: The signed-out page
// (the command refuses to start without its settings, naming each)
func TestMainNamesEveryMissingSetting(t *testing.T) {
	var stderr bytes.Buffer
	code := console.Main([]string{"PORT=0", "GITHUB_ORG=tunnel49"}, &stderr)
	if code != 1 {
		t.Errorf("exit %d, want 1", code)
	}
	for _, want := range []string{"CONSOLE_URL", "APPROVER_GITHUB_ID", "CLIENT_SECRET"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr doesn't name %s: %s", want, stderr.String())
		}
	}
}
