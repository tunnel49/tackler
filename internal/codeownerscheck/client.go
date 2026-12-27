package codeownerscheck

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

// timeout bounds each request to GitHub.
const timeout = 30 * time.Second

// client calls GitHub's REST API at api with token.
type client struct {
	api, token string
	http       *http.Client
}

func newClient(api, token string) client {
	return client{
		api: strings.TrimSuffix(api, "/"), token: token,
		http: &http.Client{
			Timeout:       timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// answerError is GitHub's error answer, or the reason it couldn't be reached; msg is what the
// issue and the stops show.
type answerError struct {
	status int // 0 when GitHub wasn't reached
	msg    string
}

func (e answerError) Error() string { return e.msg }

// call sends a request with the JSON of in (none when nil), wants status, and decodes the answer
// into out (none when nil). Any other answer is an answerError holding GitHub's message.
func (c client) call(method, path string, in any, status int, out any) error {
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return answerError{msg: err.Error()}
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.api+path, body)
	if err != nil {
		return answerError{msg: err.Error()}
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return answerError{msg: reason(err)}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if resp.StatusCode != status {
		return answerError{resp.StatusCode, "GitHub answered " + ghanswer.Message(resp.StatusCode, data)}
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return answerError{msg: "GitHub's answer can't be read: " + err.Error()}
		}
	}
	return nil
}

// reason is why GitHub wasn't reached, without the request's address (the error holds it).
func reason(err error) string {
	if e, ok := err.(*url.Error); ok {
		return "GitHub can't be reached: " + e.Err.Error()
	}
	return "GitHub can't be reached: " + err.Error()
}

// get reads path and decodes the answer into out.
func (c client) get(path string, out any) error {
	return c.call(http.MethodGet, path, nil, http.StatusOK, out)
}

// pages reads every page of a list at path.
func pages[T any](c client, path string) ([]T, error) {
	var all []T
	for page := 1; ; page++ {
		var got []T
		sep := "?"
		if strings.Contains(path, "?") {
			sep = "&"
		}
		if err := c.get(fmt.Sprintf("%s%sper_page=100&page=%d", path, sep, page), &got); err != nil {
			return nil, err
		}
		all = append(all, got...)
		if len(got) < 100 {
			return all, nil
		}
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
}

// find is the open issue of repo with the title opened by author, if any.
func (c client) find(repo string) (*issue, error) {
	for page := 1; ; page++ {
		var issues []issue
		q := url.Values{"state": {"open"}, "creator": {author}, "per_page": {"100"}, "page": {strconv.Itoa(page)}}
		if err := c.get("/repos/"+repo+"/issues?"+q.Encode(), &issues); err != nil {
			return nil, fmt.Errorf("can't list the open issues: %w", err)
		}
		for _, i := range issues {
			if i.Title == title && i.User.Login == author {
				return &i, nil
			}
		}
		if len(issues) < 100 {
			return nil, nil
		}
	}
}
