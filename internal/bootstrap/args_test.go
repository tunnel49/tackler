package bootstrap_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// Scenario: An argument stops it before any call (usage, exit 2).
func TestAnArgumentPrintsUsageAndExitsTwo(t *testing.T) {
	fake := fakecli.InProcess(t) // never the real gcloud
	for _, args := range [][]string{{"access"}, {"access", "extra"}, {""}} {
		var out, errb bytes.Buffer
		code := bootstrap.Main(fake.Runner(), t.TempDir(), args, []string{"PATH=/nonexistent", "PROJECT=t49-abc123", "ORG=1", "BILLING=b"}, &out, &errb)
		if code != 2 || out.Len() != 0 {
			t.Errorf("%q: code %d, stdout %q", args, code, out.String())
		}
		for _, want := range []string{"usage: gcp-bootstrap\n", "no argument", "new organization"} {
			if !strings.Contains(errb.String(), want) {
				t.Errorf("%q: usage doesn't say %q: %s", args, want, errb.String())
			}
		}
	}
}

// Scenario: Missing settings stop it before any call (no argument is the new run).
func TestNoArgumentIsTheNewOrganizationRun(t *testing.T) {
	fake := fakecli.InProcess(t) // never the real gcloud
	var out, errb bytes.Buffer
	code := bootstrap.Main(fake.Runner(), t.TempDir(), nil, []string{"PATH=/nonexistent", "PROJECT=t49-abc123", "ORG=1", "BILLING=b"}, &out, &errb)
	if code != 2 || !strings.Contains(errb.String(), "REPO_ID") {
		t.Errorf("code %d, stderr %q; want the new run's settings check", code, errb.String())
	}
}
