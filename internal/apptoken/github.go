package apptoken

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/tunnel49/tackler/internal/ghanswer"
	"io"
	"maps"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Timeout bounds each request to GitHub.
const Timeout = 30 * time.Second

// GitHub is the GitHub API for an organization's App installations. Mask is called with each
// token as soon as GitHub gives it, before anything else is done with it. Errors name the App
// and GitHub's status only: never a body, a token or a login.
type GitHub struct {
	API   string // GITHUB_API_URL
	Owner string // the organization the Apps are installed on
	Mask  func(string)
	// Timeout bounds each request; zero means the package's Timeout.
	Timeout time.Duration
}

// PermissionsError is a token GitHub gave with other permissions than asked: it was refused,
// and revoked unless Revoke says why not.
type PermissionsError struct {
	Revoke error
}

func (*PermissionsError) Error() string { return "GitHub gave other permissions than asked" }

// Installation is the ID of the App's installation on the organization.
func (g GitHub) Installation(app App, jwt string) (int64, error) {
	status, body, err := g.do(http.MethodGet, "/orgs/"+g.Owner+"/installation", jwt, nil)
	if err != nil {
		return 0, unreachable(app, err)
	}
	if status != http.StatusOK {
		return 0, fmt.Errorf("GitHub answered %s for the installation of %s", answer(status, body), app.Name)
	}
	var inst struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(body, &inst); err != nil || inst.ID <= 0 {
		return 0, fmt.Errorf("GitHub's answer for the installation of %s holds no installation ID: %v", app.Name, err)
	}
	return inst.ID, nil
}

// Token is a new installation token with exactly permissions.
func (g GitHub) Token(app App, jwt string, installation int64, permissions map[string]string) (string, error) {
	ask, err := json.Marshal(map[string]map[string]string{"permissions": permissions})
	if err != nil {
		return "", err
	}
	status, body, err := g.do(http.MethodPost, "/app/installations/"+strconv.FormatInt(installation, 10)+"/access_tokens", jwt, ask)
	if err != nil {
		return "", unreachable(app, err)
	}
	if status != http.StatusCreated {
		return "", fmt.Errorf("GitHub answered %s for a token of %s", answer(status, body), app.Name)
	}
	var got struct {
		Token       string            `json:"token"`
		Permissions map[string]string `json:"permissions"`
	}
	if json.Unmarshal(body, &got) != nil || got.Token == "" {
		return "", fmt.Errorf("GitHub answered %d without a token for %s", status, app.Name)
	}
	g.Mask(got.Token)
	if !maps.Equal(got.Permissions, permissions) {
		return "", &PermissionsError{Revoke: g.Revoke(got.Token)}
	}
	return got.Token, nil
}

// Revoke asks GitHub to revoke token.
func (g GitHub) Revoke(token string) error {
	status, body, err := g.do(http.MethodDelete, "/installation/token", token, nil)
	if err != nil {
		return fmt.Errorf("GitHub can't be reached: %w", err)
	}
	if status != http.StatusNoContent {
		return fmt.Errorf("GitHub answered %s", answer(status, body))
	}
	return nil
}

// do sends one request with bearer and gives GitHub's status and body. Its error is only for
// a request that got no answer; it never holds the bearer (only the URL and the transport's
// reason).
func (g GitHub) do(method, path, bearer string, body []byte) (int, []byte, error) {
	timeout := g.Timeout
	if timeout == 0 {
		timeout = Timeout
	}
	client := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, strings.TrimSuffix(g.API, "/")+path, rd)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, data, nil
}

func unreachable(app App, err error) error {
	return fmt.Errorf("GitHub can't be reached for %s: %w", app.Name, err)
}

// answer is GitHub's own message for an error answer.
func answer(status int, body []byte) string { return ghanswer.Message(status, body) }
