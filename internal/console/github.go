package console

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/tunnel49/tackler/internal/ghanswer"
)

// exchange turns the code into the user's access token (GitHub's web flow, with the PKCE
// verifier). Everything goes in the POST body. A refresh token, if GitHub gives one, is dropped
// here: nothing keeps it.
func (c *console) exchange(code, verifier, secret string) (string, error) {
	form := url.Values{"client_id": {c.s.clientID}, "client_secret": {secret}, "code": {code},
		"redirect_uri": {c.s.url + "/callback"}, "code_verifier": {verifier}}
	req, _ := http.NewRequest(http.MethodPost, c.s.github+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("GitHub can't be reached to finish the sign-in: %v", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	var a struct {
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
		Description string `json:"error_description"`
	}
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub refused the sign-in: %s", ghanswer.Message(res.StatusCode, body))
	}
	if err := json.Unmarshal(body, &a); err != nil {
		return "", fmt.Errorf("GitHub's answer to the sign-in is not JSON: %v", err)
	}
	if a.Error != "" || a.AccessToken == "" {
		return "", fmt.Errorf("GitHub refused the sign-in: %s: %s", a.Error, a.Description)
	}
	return a.AccessToken, nil
}

// user is who token belongs to.
type user struct {
	Login string `json:"login"`
	ID    int64  `json:"id"`
}

func (c *console) user(token string) (user, error) {
	var u user
	err := c.githubGet(token, "/user", &u, "who signed in")
	return u, err
}

// installation is one App installed on the organization.
type installation struct {
	AppSlug             string `json:"app_slug"`
	RepositorySelection string `json:"repository_selection"`
	CreatedAt           string `json:"created_at"`
}

func (c *console) installations(token string) ([]installation, error) {
	var a struct {
		Installations []installation `json:"installations"`
	}
	err := c.githubGet(token, "/orgs/"+url.PathEscape(c.s.org)+"/installations?per_page=100", &a, "the organization's installed Apps")
	return a.Installations, err
}

// githubGet reads path of GitHub's API with the user's token into v; an error holds GitHub's own
// message.
func (c *console) githubGet(token, path string, v any, what string) error {
	req, _ := http.NewRequest(http.MethodGet, c.s.api+path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub can't be reached to read %s: %v", what, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("GitHub refused to show %s: %s", what, ghanswer.Message(res.StatusCode, body))
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("GitHub's answer for %s is not JSON: %v", what, err)
	}
	return nil
}

// revoke revokes token with GitHub (the App's client ID and secret as basic auth).
func (c *console) revoke(token string) error {
	secret, err := c.clientSecret()
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]string{"access_token": token})
	req, _ := http.NewRequest(http.MethodDelete, c.s.api+"/applications/"+url.PathEscape(c.s.clientID)+"/token", bytes.NewReader(body))
	req.SetBasicAuth(c.s.clientID, secret)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("GitHub can't be reached to revoke the token: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		answer, _ := io.ReadAll(io.LimitReader(res.Body, 4<<10))
		return fmt.Errorf("GitHub refused to revoke the token: %s", ghanswer.Message(res.StatusCode, answer))
	}
	return nil
}
