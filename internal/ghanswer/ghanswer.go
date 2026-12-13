// Package ghanswer turns a GitHub API error answer into a message that carries GitHub's own
// words, so that callers pass the upstream reason on instead of only a status code.
package ghanswer

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Message is an error answer's status with GitHub's own message: the body's "message" (with
// "documentation_url"), or the body itself, cut short. Pass only error answers: they never hold
// a token.
func Message(status int, body []byte) string {
	var e struct {
		Message string `json:"message"`
		Doc     string `json:"documentation_url"`
	}
	if json.Unmarshal(body, &e) == nil && e.Message != "" {
		if e.Doc != "" {
			return fmt.Sprintf("%d: %s (%s)", status, e.Message, e.Doc)
		}
		return fmt.Sprintf("%d: %s", status, e.Message)
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		text = text[:300] + "…"
	}
	if text == "" {
		return fmt.Sprintf("%d with an empty body", status)
	}
	return fmt.Sprintf("%d: %s", status, text)
}
