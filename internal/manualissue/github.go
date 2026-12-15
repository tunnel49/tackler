package manualissue

import (
	"bytes"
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

// Title is the issue's title; Label its label; Author who opens it (the job's own token).
const (
	Title  = "Tackler: steps to take by hand"
	Label  = "tackler:manual"
	Author = "github-actions[bot]"
)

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

// issue is one issue, reduced to what the command reads.
type issue struct {
	Number  int    `json:"number"`
	Title   string `json:"title"`
	HTMLURL string `json:"html_url"`
	User    struct {
		Login string `json:"login"`
	} `json:"user"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

// hasLabel reports whether the issue carries name.
func (i issue) hasLabel(name string) bool {
	for _, l := range i.Labels {
		if strings.EqualFold(l.Name, name) {
			return true
		}
	}
	return false
}

// find is the open issue with the title opened by Author, if any.
func (c client) find() (*issue, error) {
	const what = "can't list the open issues"
	for page := 1; ; page++ {
		var issues []issue
		q := url.Values{"state": {"open"}, "creator": {Author}, "per_page": {"100"}, "page": {strconv.Itoa(page)}}
		if err := c.call(http.MethodGet, "/repos/"+c.repo+"/issues?"+q.Encode(), nil, http.StatusOK, what, &issues); err != nil {
			return nil, err
		}
		for _, i := range issues {
			if i.Title == Title && i.User.Login == Author {
				return &i, nil
			}
		}
		if len(issues) < 100 {
			return nil, nil
		}
	}
}

// labelExists reports whether the repository has Label.
func (c client) labelExists() (bool, error) {
	err := c.call(http.MethodGet, "/repos/"+c.repo+"/labels/"+url.PathEscape(Label), nil, http.StatusOK, "can't read the label "+Label, nil)
	if e, ok := err.(answerError); ok && e.status == http.StatusNotFound {
		return false, nil
	}
	return err == nil, err
}

// open opens the issue with body, labelled when label.
func (c client) open(body string, label bool) (issue, error) {
	req := map[string]any{"title": Title, "body": body}
	if label {
		req["labels"] = []string{Label}
	}
	var i issue
	err := c.call(http.MethodPost, "/repos/"+c.repo+"/issues", req, http.StatusCreated, "can't open the steps issue", &i)
	return i, err
}

// edit changes issue n as fields say.
func (c client) edit(n int, fields map[string]any, what string) error {
	return c.call(http.MethodPatch, "/repos/"+c.repo+"/issues/"+strconv.Itoa(n), fields, http.StatusOK, what, nil)
}

// answerError is GitHub's error answer, with what couldn't be done.
type answerError struct {
	status int
	msg    string
}

func (e answerError) Error() string { return e.msg }

// call sends a request with the JSON of in (none when nil), wants status, and decodes the
// answer into out (none when nil). Any other answer is an error holding GitHub's message.
func (c client) call(method, path string, in any, status int, what string, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("%s: %w", what, err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.api+path, body)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", what, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != status {
		return answerError{resp.StatusCode, fmt.Sprintf("%s: GitHub answered %s", what, ghanswer.Message(resp.StatusCode, data))}
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("%s: GitHub's answer can't be read: %w", what, err)
		}
	}
	return nil
}
