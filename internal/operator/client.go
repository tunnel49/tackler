// Package operator is the logic of the require-operator command
// (openspec/specs/require-operator): it lets a run go on only when the person who started it
// is an Admin or Maintainer of the repository.
package operator

import (
	"encoding/json"
	"errors"
	"fmt"
	"github.com/tunnel49/tackler/internal/ghanswer"
	"io"
	"net/http"
	"strings"
	"time"
)

// Timeout bounds the read of a role.
const Timeout = 30 * time.Second

// Client reads roles from GitHub's REST API at APIURL with Token.
type Client struct {
	APIURL, Token string
	// Timeout bounds the request; zero means the package's Timeout.
	Timeout time.Duration
}

// Role reads login's role on repo: role_name, which tells maintain from write (permission
// doesn't), or "none" for someone GitHub doesn't know as a collaborator. It follows no
// redirect, and its errors carry the status or the cause, never the answer's body.
func (c Client) Role(repo, login string) (string, error) {
	cantRead := func(cause string) (string, error) {
		return "", fmt.Errorf("can't read the role of %s on %s (%s)", login, repo, cause)
	}
	timeout := c.Timeout
	if timeout == 0 {
		timeout = Timeout
	}
	client := &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimSuffix(c.APIURL, "/")+"/repos/"+repo+"/collaborators/"+login+"/permission", nil)
	if err != nil {
		return cantRead(oneLine(err))
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	resp, err := client.Do(req)
	if err != nil {
		return cantRead(oneLine(err))
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return "none", nil
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return cantRead("GitHub answered " + ghanswer.Message(resp.StatusCode, body))
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return cantRead(oneLine(err))
	}
	var answer map[string]any
	if err := json.Unmarshal(body, &answer); err != nil {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			return cantRead("not JSON")
		}
		return cantRead("no role_name in the answer")
	}
	role, _ := answer["role_name"].(string)
	if role == "" {
		return cantRead("no role_name in the answer")
	}
	return role, nil
}

// oneLine is err's message on one line.
func oneLine(err error) string {
	return strings.Join(strings.Fields(err.Error()), " ")
}
