package operator_test

// Unit tests of the role request (design.md Decision 10): the request, what each answer
// means, and the client's rules (no redirect followed, a timeout).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/operator"
)

func serve(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func TestTheRoleIsReadWithOneRequest(t *testing.T) {
	var got []*http.Request
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r)
		_, _ = w.Write([]byte(`{"permission":"write","role_name":"maintain","user":{"login":"octo"}}`))
	})
	role, err := operator.Client{APIURL: srv.URL + "/", Token: "ghs_x"}.Role("tunnel49/tackler", "octo")
	if err != nil || role != "maintain" {
		t.Fatalf("role %q, err %v", role, err)
	}
	if len(got) != 1 {
		t.Fatalf("%d requests", len(got))
	}
	r := got[0]
	if r.Method != http.MethodGet || r.URL.Path != "/repos/tunnel49/tackler/collaborators/octo/permission" || r.URL.RawQuery != "" {
		t.Errorf("request %s %s", r.Method, r.URL)
	}
	for name, want := range map[string]string{"Authorization": "Bearer ghs_x", "Accept": "application/vnd.github+json", "X-GitHub-Api-Version": "2022-11-28"} {
		if v := r.Header.Get(name); v != want {
			t.Errorf("%s: %q, want %q", name, v, want)
		}
	}
}

func TestNotACollaboratorHasRoleNone(t *testing.T) {
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"message":"Not Found"}`))
	})
	role, err := operator.Client{APIURL: srv.URL, Token: "t"}.Role("o/r", "octo")
	if err != nil || role != "none" {
		t.Errorf("role %q, err %v", role, err)
	}
}

func TestAnAnswerThatCantBeReadIsAnError(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
		cause  string
	}{
		"server error":           {500, `{"message":"Server Error"}`, "GitHub answered 500: Server Error"},
		"forbidden":              {403, `{"message":"Resource not accessible by integration"}`, "GitHub answered 403: Resource not accessible by integration"},
		"redirect":               {301, ``, "GitHub answered 301 with an empty body"},
		"not JSON":               {200, `<html>admin</html>`, "not JSON"},
		"no role_name":           {200, `{"permission":"admin"}`, "no role_name in the answer"},
		"empty role_name":        {200, `{"permission":"admin","role_name":""}`, "no role_name in the answer"},
		"role_name not a string": {200, `{"role_name":["admin"]}`, "no role_name in the answer"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.status == 301 {
					w.Header().Set("Location", "/elsewhere")
				}
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			})
			role, err := operator.Client{APIURL: srv.URL, Token: "t"}.Role("o/r", "octo")
			if err == nil || err.Error() != "can't read the role of octo on o/r ("+tc.cause+")" || role != "" {
				t.Errorf("role %q, err %v", role, err)
			}
		})
	}
}

func TestARedirectIsNotFollowed(t *testing.T) {
	n := 0
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		n++
		http.Redirect(w, r, "/repos/o/r/collaborators/other/permission", http.StatusFound)
	})
	if _, err := (operator.Client{APIURL: srv.URL, Token: "t"}).Role("o/r", "octo"); err == nil || n != 1 {
		t.Errorf("err %v, %d requests", err, n)
	}
}

func TestTheRequestTimesOut(t *testing.T) {
	if operator.Timeout != 30*time.Second {
		t.Errorf("Timeout = %v", operator.Timeout)
	}
	release := make(chan struct{})
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) { <-release })
	defer close(release)
	start := time.Now()
	_, err := operator.Client{APIURL: srv.URL, Token: "t", Timeout: 100 * time.Millisecond}.Role("o/r", "octo")
	if err == nil || !strings.HasPrefix(err.Error(), "can't read the role of octo on o/r (") || time.Since(start) > 5*time.Second {
		t.Errorf("err %v after %v", err, time.Since(start))
	}
}
