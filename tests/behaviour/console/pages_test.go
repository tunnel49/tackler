package console_test

import (
	"net/http"
	"strings"
	"testing"
)

// Scenario: The signed-out page
func TestTheSignedOutPage(t *testing.T) {
	b := open(t, setup{})
	p := b.get("/")
	if p.StatusCode != http.StatusOK {
		t.Fatalf("GET / = %d, want 200:\n%s", p.StatusCode, p.body)
	}
	for _, want := range []string{"Sign in with GitHub", `method="post"`, `action="/signin"`} {
		if !strings.Contains(p.body, want) {
			t.Errorf("the signed-out page doesn't hold %q:\n%s", want, p.body)
		}
	}
	if strings.Contains(strings.ToLower(p.body), "<script") {
		t.Errorf("the page holds a script:\n%s", p.body)
	}
}
