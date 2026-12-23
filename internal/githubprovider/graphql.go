package githubprovider

import (
	"context"
	"net/http"
	"strings"
)

// graphQL sends query with variables to GitHub's GraphQL API, at graphql under the API's
// address, puts the answer's data in data (nil when it isn't needed) and returns a problem: ""
// when GitHub took it. GitHub answers a request it refuses
// as a whole (a token not accepted) with an HTTP error, and one it can't carry out with errors
// in a 200 answer; either is given with GitHub's own message, a refusal saying which (what is
// as describe's).
func (c *client) graphQL(ctx context.Context, what, query string, variables map[string]any, data any) string {
	req, err := c.gh.NewRequest(ctx, http.MethodPost, "graphql", map[string]any{"query": query, "variables": variables})
	if err != nil {
		return err.Error()
	}
	answer := struct {
		Data   any `json:"data"`
		Errors []struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"errors"`
	}{Data: data}
	if _, err := c.gh.Do(req, &answer); err != nil {
		return describe(what, err)
	}
	if len(answer.Errors) == 0 {
		return ""
	}
	var messages []string
	forbidden := false
	for _, e := range answer.Errors {
		messages = append(messages, e.Message)
		forbidden = forbidden || e.Type == "FORBIDDEN"
	}
	message := "GitHub couldn't " + what + ": " + strings.Join(messages, "; ")
	if forbidden {
		return "A permission was refused: the token may not " + what + ". " + strings.Join(messages, "; ")
	}
	return message
}
