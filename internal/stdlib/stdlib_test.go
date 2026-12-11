package stdlib_test

import (
	"os/exec"
	"strings"
	"testing"
)

// The tools and everything they import. A new tool goes here.
var tools = []string{
	"./cmd/root", "./cmd/drift-issue", "./cmd/plan-id", "./cmd/build-provider", "./cmd/gcp-bootstrap", "./cmd/build-site",
}

func TestToolsUseOnlyTheStandardLibrary(t *testing.T) {
	args := append([]string{"list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}"}, tools...)
	cmd := exec.Command("go", args...)
	cmd.Dir = "../.."
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	for _, p := range strings.Fields(string(out)) {
		if !strings.HasPrefix(p, "github.com/tunnel49/tackler/") || strings.HasPrefix(p, "github.com/tunnel49/tackler/internal/githubprovider") {
			t.Errorf("a tool depends on %s; tools stay standard library only (internal/stdlib)", p)
		}
	}
}
