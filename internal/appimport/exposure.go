package appimport

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/tunnel49/tackler/internal/ghanswer"
)

// recreate ends every refusal of an App that GitHub has created.
const recreate = "Delete the App and create it again from the bootstrap page"

// exposure refuses an App that has a webhook address or that anyone may see (design.md of
// console-sign-in, Decision 9): GitHub's conversion answer says neither, so they are asked for,
// the webhook as the App itself (a login signed in memory with its new key), the visibility
// without credentials (GitHub shows only a public App then).
func (a app) exposure(api string) error {
	login, err := a.login()
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	get := func(path, auth string) (int, []byte, error) {
		req, err := http.NewRequest(http.MethodGet, api+path, nil)
		if err != nil {
			return 0, nil, err
		}
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
		}
		res, err := client.Do(req)
		if err != nil {
			return 0, nil, fmt.Errorf("GitHub can't be reached to check App %s: %w", a.Slug, err)
		}
		defer res.Body.Close()
		body, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
		return res.StatusCode, body, nil
	}
	status, body, err := get("/app/hook/config", login)
	if err != nil {
		return err
	}
	switch status {
	case http.StatusNotFound: // no webhook configured
	case http.StatusOK:
		var hook struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal(body, &hook); err != nil {
			return fmt.Errorf("GitHub's webhook configuration of App %s is not JSON: %v", a.Slug, err)
		}
		if hook.URL != "" {
			return fmt.Errorf("App %s has a webhook address (%s), which Tackler's manifests never set. %s", a.Slug, hook.URL, recreate)
		}
	default:
		return fmt.Errorf("GitHub can't tell whether App %s has a webhook: %s. %s", a.Slug, ghanswer.Message(status, body), recreate)
	}
	status, body, err = get("/apps/"+url.PathEscape(a.Slug), "")
	if err != nil {
		return err
	}
	switch status {
	case http.StatusNotFound: // private: GitHub shows it to no one without credentials
	case http.StatusOK:
		return fmt.Errorf("App %s is public: anyone may install it, though its manifest says public false. %s", a.Slug, recreate)
	default:
		return fmt.Errorf("GitHub can't tell whether App %s is public: %s. %s", a.Slug, ghanswer.Message(status, body), recreate)
	}
	return nil
}

// login is a short GitHub App login (a JWT) signed with the App's own key, in memory.
func (a app) login() (string, error) {
	block, _ := pem.Decode([]byte(a.PEM))
	if block == nil {
		return "", fmt.Errorf("GitHub's key for %s is not an RSA private key", a.Slug)
	}
	var key *rsa.PrivateKey
	if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		key = k
	} else if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		key, _ = k.(*rsa.PrivateKey)
	}
	if key == nil {
		return "", fmt.Errorf("GitHub's key for %s is not an RSA private key", a.Slug)
	}
	now := time.Now().Unix()
	enc := base64.RawURLEncoding
	header := enc.EncodeToString([]byte(`{"alg":"RS256","typ":"JWT"}`))
	claims, _ := json.Marshal(map[string]any{"iat": now - 60, "exp": now + 300, "iss": a.ClientID})
	signed := header + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, sum[:])
	if err != nil {
		return "", fmt.Errorf("a login for App %s can't be signed: %v", a.Slug, err)
	}
	return signed + "." + enc.EncodeToString(sig), nil
}
