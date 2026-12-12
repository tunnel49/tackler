package githubapi_test

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

var (
	readonlyApp = githubapi.App{
		Role:           "readonly",
		Name:           "tunnel49-tackler-readonly",
		ClientID:       "Iv-readonly",
		Owner:          "tunnel49",
		InstallationID: 101,
		Permissions:    map[string]string{"administration": "read", "issues": "read", "metadata": "read"},
		Signature:      "sig-key-readonly",
	}
	labelsApp = githubapi.App{
		Role:           "labels",
		Name:           "tunnel49-tackler-labels",
		ClientID:       "Iv-labels",
		Owner:          "tunnel49",
		InstallationID: 102,
		Permissions:    map[string]string{"issues": "write", "metadata": "read"},
		Signature:      "sig-key-labels",
	}
)

func b64(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }

// login is an App login (a JWT) with the given header, claims and signature bytes.
func login(header, claims, signature string) string {
	return b64(header) + "." + b64(claims) + "." + b64(signature)
}

// validLogin is a login GitHub accepts for app.
func validLogin(app githubapi.App) string {
	return login(`{"alg":"RS256","typ":"JWT"}`,
		fmt.Sprintf(`{"iat":1700000000,"exp":1700000540,"iss":%q}`, app.ClientID), app.Signature)
}

func do(t *testing.T, method, url, bearer, body string) (int, string) {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req, err := http.NewRequest(method, url, r)
	if err != nil {
		t.Fatal(err)
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp.StatusCode, string(data)
}

func appsServer(t *testing.T) *githubapi.Server {
	t.Helper()
	api := githubapi.New(t)
	api.SetApp(readonlyApp)
	api.SetApp(labelsApp)
	return api
}

type tokenAnswer struct {
	Token       string            `json:"token"`
	ExpiresAt   string            `json:"expires_at"`
	Permissions map[string]string `json:"permissions"`
}

// mint asks for a token of app's installation with permissions (a JSON object, or "" for no
// body) and returns the status and the answer.
func mint(t *testing.T, api *githubapi.Server, app githubapi.App, jwt, permissions string) (int, tokenAnswer, string) {
	t.Helper()
	body := ""
	if permissions != "" {
		body = `{"permissions":` + permissions + `}`
	}
	code, text := do(t, http.MethodPost, fmt.Sprintf("%s/app/installations/%d/access_tokens", api.URL(), app.InstallationID), jwt, body)
	var a tokenAnswer
	if code == http.StatusCreated {
		if err := json.Unmarshal([]byte(text), &a); err != nil {
			t.Fatalf("answer is not JSON: %v\n%s", err, text)
		}
	}
	return code, a, text
}

func TestTheInstallationIsFoundWithAnAppsLogin(t *testing.T) {
	api := appsServer(t)
	code, body := do(t, http.MethodGet, api.URL()+"/orgs/tunnel49/installation", validLogin(labelsApp), "")
	if code != http.StatusOK {
		t.Fatalf("status = %d, body %s", code, body)
	}
	var got struct {
		ID      int64 `json:"id"`
		Account struct {
			Login string `json:"login"`
		} `json:"account"`
	}
	if err := json.Unmarshal([]byte(body), &got); err != nil {
		t.Fatalf("body is not JSON: %v\n%s", err, body)
	}
	if got.ID != 102 || got.Account.Login != "tunnel49" {
		t.Errorf("installation = %+v, want id 102 on tunnel49", got)
	}
}

func TestAnAppIsNotInstalledOnAnotherOrganization(t *testing.T) {
	api := appsServer(t)
	if code, body := do(t, http.MethodGet, api.URL()+"/orgs/other/installation", validLogin(labelsApp), ""); code != http.StatusNotFound {
		t.Errorf("status = %d, want 404; body %s", code, body)
	}
}

func TestALoginIsRefusedUnlessItIsTheAppsOwn(t *testing.T) {
	header := `{"alg":"RS256","typ":"JWT"}`
	claims := `{"iat":1700000000,"exp":1700000540,"iss":"Iv-labels"}`
	for name, jwt := range map[string]string{
		"no login":                "",
		"not a JWT":               "ghs_example",
		"two parts":               b64(header) + "." + b64(claims),
		"not base64url":           "%%%." + b64(claims) + "." + b64(labelsApp.Signature),
		"padded base64":           b64(header) + "." + b64(claims) + "." + base64.URLEncoding.EncodeToString([]byte(labelsApp.Signature)),
		"another algorithm":       login(`{"alg":"HS256","typ":"JWT"}`, claims, labelsApp.Signature),
		"unknown client ID":       login(header, `{"iat":1700000000,"exp":1700000540,"iss":"Iv-other"}`, labelsApp.Signature),
		"another App's signature": login(header, claims, readonlyApp.Signature),
		"no signature":            login(header, claims, ""),
		"lasts over 10 minutes":   login(header, `{"iat":1700000000,"exp":1700000601,"iss":"Iv-labels"}`, labelsApp.Signature),
		"claims not JSON":         login(header, `iss=Iv-labels`, labelsApp.Signature),
		"no times":                login(header, `{"iss":"Iv-labels"}`, labelsApp.Signature),
	} {
		t.Run(name, func(t *testing.T) {
			api := appsServer(t)
			if code, body := do(t, http.MethodGet, api.URL()+"/orgs/tunnel49/installation", jwt, ""); code != http.StatusUnauthorized {
				t.Errorf("installation: status = %d, want 401; body %s", code, body)
			}
			if code, _, body := mint(t, api, labelsApp, jwt, `{"issues":"write"}`); code != http.StatusUnauthorized {
				t.Errorf("token: status = %d, want 401; body %s", code, body)
			}
			if len(api.Tokens()) != 0 {
				t.Errorf("tokens made: %+v", api.Tokens())
			}
		})
	}
}

func TestATokenIsMadeWithThePermissionsAsked(t *testing.T) {
	api := appsServer(t)
	code, a, body := mint(t, api, readonlyApp, validLogin(readonlyApp), `{"issues":"read","metadata":"read"}`)
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	want := map[string]string{"issues": "read", "metadata": "read"}
	if !strings.HasPrefix(a.Token, "ghs_readonly_") || a.ExpiresAt == "" || !reflect.DeepEqual(a.Permissions, want) {
		t.Errorf("answer = %+v", a)
	}
	toks := api.Tokens()
	if len(toks) != 1 {
		t.Fatalf("Tokens() = %+v, want one", toks)
	}
	got := toks[0]
	if got.Value != a.Token || got.App != readonlyApp.Name || got.Role != "readonly" ||
		!reflect.DeepEqual(got.Permissions, want) || got.Signature != readonlyApp.Signature || got.Revoked != 0 {
		t.Errorf("token = %+v", got)
	}
}

func TestEachTokenIsDistinct(t *testing.T) {
	api := appsServer(t)
	_, a, _ := mint(t, api, readonlyApp, validLogin(readonlyApp), `{"issues":"read"}`)
	_, b, _ := mint(t, api, readonlyApp, validLogin(readonlyApp), `{"issues":"read"}`)
	_, c, _ := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"write"}`)
	if a.Token == b.Token || a.Token == c.Token || b.Token == c.Token || a.Token == "" {
		t.Errorf("tokens %q, %q, %q are not distinct", a.Token, b.Token, c.Token)
	}
	if !strings.HasPrefix(c.Token, "ghs_labels_") {
		t.Errorf("labels token = %q", c.Token)
	}
	if n := len(api.Tokens()); n != 3 {
		t.Errorf("%d tokens listed, want 3", n)
	}
}

func TestNoPermissionsAskedGivesTheAppsOwn(t *testing.T) {
	api := appsServer(t)
	code, a, body := mint(t, api, labelsApp, validLogin(labelsApp), "")
	if code != http.StatusCreated {
		t.Fatalf("status = %d, body %s", code, body)
	}
	if !reflect.DeepEqual(a.Permissions, labelsApp.Permissions) {
		t.Errorf("permissions = %v, want the App's %v", a.Permissions, labelsApp.Permissions)
	}
}

func TestPermissionsTheAppLacksAreRefused(t *testing.T) {
	api := appsServer(t)
	for name, perms := range map[string]string{
		"not the App's":      `{"administration":"read"}`,
		"above its level":    `{"metadata":"write"}`,
		"an unknown level":   `{"issues":"all"}`,
		"one of two too far": `{"issues":"write","metadata":"admin"}`,
	} {
		t.Run(name, func(t *testing.T) {
			if code, _, body := mint(t, api, labelsApp, validLogin(labelsApp), perms); code != http.StatusUnprocessableEntity {
				t.Errorf("status = %d, want 422; body %s", code, body)
			}
		})
	}
	if len(api.Tokens()) != 0 {
		t.Errorf("tokens made: %+v", api.Tokens())
	}
	if code, _, body := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"read"}`); code != http.StatusCreated {
		t.Errorf("a lower level than the App's: status = %d, want 201; body %s", code, body)
	}
}

func TestATokenIsOnlyForTheAppsOwnInstallation(t *testing.T) {
	api := appsServer(t)
	other := labelsApp
	other.InstallationID = readonlyApp.InstallationID
	if code, _, body := mint(t, api, other, validLogin(labelsApp), `{"issues":"write"}`); code != http.StatusNotFound {
		t.Errorf("status = %d, want 404; body %s", code, body)
	}
}

func TestRefuseTokenRefusesOneExactRequest(t *testing.T) {
	api := appsServer(t)
	api.RefuseToken(labelsApp.Name, map[string]string{"issues": "write", "metadata": "read"}, 422, "example-refusal")
	code, _, body := mint(t, api, labelsApp, validLogin(labelsApp), `{"metadata":"read","issues":"write"}`)
	if code != 422 || body != "example-refusal" {
		t.Errorf("refused request: (%d, %q), want (422, example-refusal)", code, body)
	}
	if code, _, body := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"write"}`); code != http.StatusCreated {
		t.Errorf("other permissions: status = %d, want 201; body %s", code, body)
	}
	if code, _, body := mint(t, api, readonlyApp, validLogin(readonlyApp), `{"issues":"read","metadata":"read"}`); code != http.StatusCreated {
		t.Errorf("another App: status = %d, want 201; body %s", code, body)
	}
	if n := len(api.Tokens()); n != 2 {
		t.Errorf("%d tokens made, want 2", n)
	}
}

func TestATokenIsRevokedWithItself(t *testing.T) {
	api := appsServer(t)
	_, a, _ := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"write"}`)
	_, b, _ := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"write"}`)
	if code, body := do(t, http.MethodDelete, api.URL()+"/installation/token", a.Token, ""); code != http.StatusNoContent {
		t.Errorf("status = %d, want 204; body %s", code, body)
	}
	if code, _ := do(t, http.MethodDelete, api.URL()+"/installation/token", a.Token, ""); code != http.StatusUnauthorized {
		t.Errorf("revoking again: status = %d, want 401", code)
	}
	if code, _ := do(t, http.MethodDelete, api.URL()+"/installation/token", "ghs_unknown", ""); code != http.StatusUnauthorized {
		t.Errorf("an unknown token: status = %d, want 401", code)
	}
	revoked := map[string]int{}
	for _, tok := range api.Tokens() {
		revoked[tok.Value] = tok.Revoked
	}
	if revoked[a.Token] != 2 || revoked[b.Token] != 0 {
		t.Errorf("revocation requests = %v, want 2 for %s and 0 for %s", revoked, a.Token, b.Token)
	}
	var deletes int
	for _, r := range api.Requests() {
		if r.Method == http.MethodDelete && r.Path == "/installation/token" {
			deletes++
		}
	}
	if deletes != 3 {
		t.Errorf("%d revocation requests recorded, want 3", deletes)
	}
}

func TestFailRevokeAnswersEveryRevocation(t *testing.T) {
	api := appsServer(t)
	api.FailRevoke(500)
	_, a, _ := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"write"}`)
	if code, _ := do(t, http.MethodDelete, api.URL()+"/installation/token", a.Token, ""); code != 500 {
		t.Errorf("status = %d, want 500", code)
	}
	if toks := api.Tokens(); len(toks) != 1 || toks[0].Revoked != 1 {
		t.Errorf("Tokens() = %+v, want one asked to be revoked once", toks)
	}
}

func TestAppRequestsAreRecorded(t *testing.T) {
	api := appsServer(t)
	jwt := validLogin(labelsApp)
	do(t, http.MethodGet, api.URL()+"/orgs/tunnel49/installation", jwt, "")
	reqs := api.Requests()
	if len(reqs) != 1 || reqs[0].Path != "/orgs/tunnel49/installation" || reqs[0].Token != jwt {
		t.Errorf("requests = %+v", reqs)
	}
}

func TestFailAnswersAppRequestsToo(t *testing.T) {
	api := appsServer(t)
	api.Fail(503, "down")
	if code, _, body := mint(t, api, labelsApp, validLogin(labelsApp), `{"issues":"write"}`); code != 503 || body != "down" {
		t.Errorf("got (%d, %q), want (503, down)", code, body)
	}
}
