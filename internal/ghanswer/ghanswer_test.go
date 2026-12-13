package ghanswer_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/ghanswer"
)

func TestMessageCarriesGitHubsOwnWords(t *testing.T) {
	got := ghanswer.Message(403, []byte(`{"message":"Resource not accessible by integration","documentation_url":"https://docs.github.com/rest"}`))
	for _, w := range []string{"403", "Resource not accessible by integration", "https://docs.github.com/rest"} {
		if !strings.Contains(got, w) {
			t.Errorf("%q doesn't hold %q", got, w)
		}
	}
	if got := ghanswer.Message(502, []byte("<html>Bad gateway</html>")); !strings.Contains(got, "Bad gateway") {
		t.Errorf("%q doesn't hold the body", got)
	}
	if got := ghanswer.Message(500, nil); !strings.Contains(got, "500") {
		t.Errorf("%q doesn't hold the status", got)
	}
}
