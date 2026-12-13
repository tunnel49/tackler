package console

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

// secretCache keeps the client secret once Secret Manager gave it (design.md, Decision 7).
type secretCache struct {
	mu    sync.Mutex
	value string
}

// clientSecret is the sign-in App's client secret: the latest version of its secret, read with
// a token of the service's own identity from the metadata server.
func (c *console) clientSecret() (string, error) {
	c.secret.mu.Lock()
	defer c.secret.mu.Unlock()
	if c.secret.value != "" {
		return c.secret.value, nil
	}
	req, _ := http.NewRequest(http.MethodGet, c.s.metadata+"/computeMetadata/v1/instance/service-accounts/default/token", nil)
	req.Header.Set("Metadata-Flavor", "Google")
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := c.googleJSON(req, &tok, "the metadata server"); err != nil {
		return "", err
	}
	req, _ = http.NewRequest(http.MethodGet, c.s.secrets+"/v1/"+c.s.secret+"/versions/latest:access", nil)
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	var v struct {
		Payload struct {
			Data string `json:"data"`
		} `json:"payload"`
	}
	if err := c.googleJSON(req, &v, "Secret Manager ("+c.s.secret+")"); err != nil {
		return "", err
	}
	data, err := base64.StdEncoding.DecodeString(v.Payload.Data)
	if err != nil || len(data) == 0 {
		return "", fmt.Errorf("Secret Manager (%s) gave no client secret", c.s.secret)
	}
	c.secret.value = strings.TrimSpace(string(data))
	return c.secret.value, nil
}

// googleJSON does req and decodes its JSON answer into v; an error holds Google's own message.
func (c *console) googleJSON(req *http.Request, v any, what string) error {
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s can't be reached: %v", what, err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("%s answered %s", what, googleMessage(res.StatusCode, body))
	}
	if err := json.Unmarshal(body, v); err != nil {
		return fmt.Errorf("%s's answer is not JSON: %v", what, err)
	}
	return nil
}

// googleMessage is Google's own message in an error answer.
func googleMessage(status int, body []byte) string {
	var e struct {
		Error struct {
			Message string `json:"message"`
			Status  string `json:"status"`
		} `json:"error"`
	}
	if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
		return fmt.Sprintf("%d %s: %s", status, e.Error.Status, e.Error.Message)
	}
	text := strings.TrimSpace(string(body))
	if len(text) > 300 {
		text = text[:300] + "…"
	}
	return fmt.Sprintf("%d: %s", status, text)
}
