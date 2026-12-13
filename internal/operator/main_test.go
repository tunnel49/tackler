package operator_test

// Unit tests of require-operator's arguments, settings, the roles let through and its messages
// (design.md Decision 10).

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/operator"
)

// roles serves login's role, or 404 when role is "", and counts the requests.
func roles(t *testing.T, role string, n *int) string {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		*n++
		if role == "" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = w.Write([]byte(`{"permission":"admin","role_name":"` + role + `"}`))
	})
	return srv.URL
}

func env(api string, set ...string) []string {
	e := []string{"GITHUB_TRIGGERING_ACTOR=octo", "GITHUB_REPOSITORY=tunnel49/tackler", "GITHUB_API_URL=" + api, "GITHUB_TOKEN=ghs_secret"}
	return append(e, set...)
}

func check(args, env []string) (int, string, string) {
	var out, errb bytes.Buffer
	code := operator.Main(args, env, &out, &errb)
	return code, out.String(), errb.String()
}

func TestWrongArgumentsPrintTheUsage(t *testing.T) {
	n := 0
	api := roles(t, "admin", &n)
	for _, args := range [][]string{{"octo"}, {"--user=octo"}, {"-h"}} {
		if code, out, errb := check(args, env(api)); code != 2 || errb != "usage: require-operator\n" || out != "" {
			t.Errorf("%q: %d %q %q", args, code, out, errb)
		}
	}
	if n != 0 {
		t.Errorf("%d requests", n)
	}
}

func TestMissingAndMalformedSettingsAreNamedTogether(t *testing.T) {
	n := 0
	api := roles(t, "admin", &n)
	for name, tc := range map[string]struct {
		env  []string
		want string
	}{
		"all missing": {nil, "missing settings: GITHUB_TRIGGERING_ACTOR, GITHUB_REPOSITORY, GITHUB_API_URL, GITHUB_TOKEN"},
		"token empty": {env(api, "GITHUB_TOKEN="), "missing settings: GITHUB_TOKEN"},
		"malformed": {env(api, "GITHUB_REPOSITORY=tackler", "GITHUB_API_URL=ftp://x"),
			`GITHUB_REPOSITORY is not <owner>/<name>: "tackler"; GITHUB_API_URL is not an http or https URL: "ftp://x"`},
	} {
		code, out, errb := check(nil, tc.env)
		if code != 1 || out != "" || errb != "::error::"+tc.want+"\n" {
			t.Errorf("%s: %d %q %q", name, code, out, errb)
		}
	}
	if n != 0 {
		t.Errorf("%d requests", n)
	}
}

func TestOnlyAdminAndMaintainGoOn(t *testing.T) {
	for _, role := range []string{"admin", "maintain"} {
		n := 0
		code, out, errb := check(nil, env(roles(t, role, &n)))
		if code != 0 || out != "octo is an operator of tunnel49/tackler (role "+role+")\n" || errb != "" || n != 1 {
			t.Errorf("%s: %d %q %q, %d requests", role, code, out, errb, n)
		}
	}
	for role, shown := range map[string]string{"write": "write", "triage": "triage", "read": "read", "custom-role": "custom-role", "": "none"} {
		n := 0
		code, out, errb := check(nil, env(roles(t, role, &n)))
		want := "::error::octo is not an operator of tunnel49/tackler (role: " + shown + "; needs admin or maintain). Stopping before anything else runs.\n"
		if code != 1 || out != "" || errb != want {
			t.Errorf("%q: %d %q %q", role, code, out, errb)
		}
	}
}

func TestALoginNotInGitHubsFormIsNoneWithoutARequest(t *testing.T) {
	for _, login := range []string{"github-actions[bot]", "-octo", "octo_cat", "a234567890123456789012345678901234567890", "::warning::x", "octo\nx"} {
		n := 0
		code, _, errb := check(nil, env(roles(t, "admin", &n), "GITHUB_TRIGGERING_ACTOR="+login))
		if code != 1 || n != 0 || !strings.HasPrefix(errb, "::error::"+strconvQuote(login)+" is not an operator of tunnel49/tackler (role: none;") || strings.Count(errb, "\n") != 1 {
			t.Errorf("%q: %d %q, %d requests", login, code, errb, n)
		}
	}
}

func TestARoleThatCantBeReadStops(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		_, _ = w.Write([]byte(`{"message":"Server Error"}`))
	})
	code, out, errb := check(nil, env(srv.URL))
	if code != 1 || out != "" || errb != "::error::can't read the role of octo on tunnel49/tackler (GitHub answered 500: Server Error)\n" {
		t.Errorf("%d %q %q", code, out, errb)
	}
}

func TestTheTokenIsNeverShown(t *testing.T) {
	for _, role := range []string{"admin", "read"} {
		n := 0
		_, out, errb := check(nil, env(roles(t, role, &n)))
		if strings.Contains(out+errb, "ghs_secret") {
			t.Errorf("%s: token shown", role)
		}
	}
}

func strconvQuote(s string) string { return strconv.Quote(s) }
