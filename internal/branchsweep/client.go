package branchsweep

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/ghanswer"
)

// Timeout bounds each request to GitHub.
const Timeout = 30 * time.Second

// perPage is the most GitHub lists on one page.
const perPage = 100

// client calls GitHub's REST API at api for repo with token.
type client struct {
	api, repo, token string
	http             *http.Client
}

func newClient(api, repo, token string) client {
	return client{
		api: strings.TrimSuffix(api, "/"), repo: repo, token: token,
		http: &http.Client{
			Timeout:       Timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// branch is one branch, reduced to what the command reads.
type branch struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
	Protected bool `json:"protected"`
}

// pull is one pull request, reduced to what the command reads.
type pull struct {
	Number   int     `json:"number"`
	State    string  `json:"state"`
	MergedAt *string `json:"merged_at"`
	Head     struct {
		Ref  string `json:"ref"`
		SHA  string `json:"sha"`
		Repo *struct {
			FullName string `json:"full_name"`
		} `json:"repo"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

// branches lists every branch of the repository.
func (c client) branches() ([]branch, error) {
	return list[branch](c, "can't list the branches", "/repos/"+c.repo+"/branches?")
}

// pulls lists every pull request of the repository, open and closed.
func (c client) pulls() ([]pull, error) {
	return list[pull](c, "can't list the pull requests", "/repos/"+c.repo+"/pulls?state=all&")
}

// list reads every page of the list at path (which ends in ? or &).
func list[T any](c client, what, path string) ([]T, error) {
	var all []T
	for n := 1; ; n++ {
		resp, err := c.do(http.MethodGet, path+"per_page="+strconv.Itoa(perPage)+"&page="+strconv.Itoa(n))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", what, err)
		}
		var page []T
		if resp.StatusCode != http.StatusOK {
			err = refused(what, resp)
		} else if derr := json.NewDecoder(resp.Body).Decode(&page); derr != nil {
			err = fmt.Errorf("%s: GitHub's answer can't be read: %w", what, derr)
		}
		resp.Body.Close()
		if err != nil {
			return nil, err
		}
		all = append(all, page...)
		if len(page) < perPage {
			return all, nil
		}
	}
}

// remove asks GitHub to delete the branch name.
func (c client) remove(name string) error {
	what := "can't delete branch " + name
	resp, err := c.do(http.MethodDelete, "/repos/"+c.repo+"/git/refs/heads/"+escape(name))
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		return refused(what, resp)
	}
	return nil
}

// escape escapes each segment of a branch name for a path, keeping its slashes.
func escape(name string) string {
	parts := strings.Split(name, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p)
	}
	return strings.Join(parts, "/")
}

// refused is GitHub's error answer resp, with what couldn't be done.
func refused(what string, resp *http.Response) error {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
	return fmt.Errorf("%s: GitHub answered %s", what, ghanswer.Message(resp.StatusCode, body))
}

func (c client) do(method, path string) (*http.Response, error) {
	req, err := http.NewRequest(method, c.api+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	return c.http.Do(req)
}
