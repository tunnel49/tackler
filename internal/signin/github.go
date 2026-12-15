package signin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/ghanswer"
)

// exchange trades a sign-in's code and PKCE verifier for a user token at GitHub's token
// address, as the sign-in App a.
func (s *Service) exchange(a app, code, verifier string) (string, error) {
	form := url.Values{
		"client_id":     {a.ClientID},
		"client_secret": {a.ClientSecret},
		"code":          {code},
		"redirect_uri":  {s.address + "/callback"},
		"code_verifier": {verifier},
	}
	req, err := http.NewRequest("POST", s.cfg.GitHubURL+"/login/oauth/access_token", strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		answer, _ := io.ReadAll(limited(resp))
		return "", errors.New(ghanswer.Message(resp.StatusCode, answer))
	}
	var answer struct {
		AccessToken      string `json:"access_token"`
		Error            string `json:"error"`
		ErrorDescription string `json:"error_description"`
	}
	if err := json.NewDecoder(limited(resp)).Decode(&answer); err != nil {
		return "", err
	}
	if answer.Error != "" {
		return "", fmt.Errorf("GitHub refused the code: %s: %s", answer.Error, answer.ErrorDescription)
	}
	return answer.AccessToken, nil
}

// githubUser is who a user token belongs to.
type githubUser struct {
	ID    int64  `json:"id"`
	Login string `json:"login"`
}

// user is who token belongs to: GET /user.
func (s *Service) user(token string) (githubUser, error) {
	req, err := http.NewRequest("GET", s.cfg.GitHubAPIURL+"/user", nil)
	if err != nil {
		return githubUser{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := s.client.Do(req)
	if err != nil {
		return githubUser{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		answer, _ := io.ReadAll(limited(resp))
		return githubUser{}, errors.New(ghanswer.Message(resp.StatusCode, answer))
	}
	var u githubUser
	err = json.NewDecoder(limited(resp)).Decode(&u)
	return u, err
}

// revoke revokes the user token token, just got, at GitHub, as the sign-in App a, and logs a
// failure with GitHub's own words and keeps the token to try again at the next sweep: the
// caller goes on either way.
func (s *Service) revoke(ctx context.Context, a app, token string) {
	if err := s.revokeAt(ctx, a, token); err != nil {
		fmt.Fprintf(s.cfg.Log, "A token couldn't be revoked: %q\n", err.Error())
		s.keepToRevoke(&session{token: token, clientID: a.ClientID, created: s.cfg.Now()})
	}
}

// revokeAt is DELETE /applications/{client_id}/token for token.
func (s *Service) revokeAt(ctx context.Context, a app, token string) error {
	body, err := json.Marshal(map[string]string{"access_token": token})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "DELETE", s.cfg.GitHubAPIURL+"/applications/"+url.PathEscape(a.ClientID)+"/token", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.SetBasicAuth(a.ClientID, a.ClientSecret)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		answer, _ := io.ReadAll(limited(resp))
		return errors.New(ghanswer.Message(resp.StatusCode, answer))
	}
	return nil
}

// installation is an App installed on the organization.
type installation struct {
	ID                  int64             `json:"id"`
	AppSlug             string            `json:"app_slug"`
	Permissions         map[string]string `json:"permissions"`
	RepositorySelection string            `json:"repository_selection"`
	CreatedAt           time.Time         `json:"created_at"`
}

// installations are the organization's installed Apps, read with the user token token for as
// long as ctx lasts, page after page as long as GitHub's Link header names a next one.
func (s *Service) installations(ctx context.Context, token string) ([]installation, error) {
	api, err := url.Parse(s.cfg.GitHubAPIURL)
	if err != nil {
		return nil, err
	}
	var all []installation
	next := s.cfg.GitHubAPIURL + "/orgs/" + url.PathEscape(s.org) + "/installations?per_page=100"
	for pages := 0; next != ""; pages++ {
		if pages == maxPages {
			return all, fmt.Errorf("The list of installed Apps couldn't be read completely: it has more than %d pages, and only %d are read", maxPages, maxPages)
		}
		to, err := url.Parse(next)
		if err != nil {
			return nil, err
		}
		if to.Scheme != api.Scheme || to.Host != api.Host {
			return nil, fmt.Errorf("The list of installed Apps couldn't be read completely: GitHub named a next page on %s://%s, not on its API address, and it wasn't followed", to.Scheme, to.Host)
		}
		req, err := http.NewRequestWithContext(ctx, "GET", next, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err := s.client.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(limited(resp))
			resp.Body.Close()
			return nil, errors.New("GitHub didn't list the installed Apps: " + ghanswer.Message(resp.StatusCode, body))
		}
		var answer struct {
			Installations []installation `json:"installations"`
		}
		err = json.NewDecoder(limited(resp)).Decode(&answer)
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		all = append(all, answer.Installations...)
		next = nextPage(resp.Header.Get("Link"))
	}
	return all, nil
}

// appKnown reports whether GitHub knows the App named slug, asked with the user token token:
// its App (true), 404 (false), or any other answer, an error holding GitHub's message.
func (s *Service) appKnown(ctx context.Context, token, slug string) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.cfg.GitHubAPIURL+"/apps/"+url.PathEscape(slug), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := s.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("GitHub couldn't be asked about the App: %w", err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	}
	body, _ := io.ReadAll(limited(resp))
	return false, errors.New("GitHub can't tell whether the App exists: " + ghanswer.Message(resp.StatusCode, body))
}

// maxPages is how many pages of installed Apps are read at most: 500 Apps.
const maxPages = 5

// nextPage is the address a Link header names rel="next", or "".
func nextPage(link string) string {
	for _, part := range strings.Split(link, ",") {
		target, params, _ := strings.Cut(part, ";")
		if strings.Contains(params, `rel="next"`) {
			return strings.Trim(strings.TrimSpace(target), "<>")
		}
	}
	return ""
}
