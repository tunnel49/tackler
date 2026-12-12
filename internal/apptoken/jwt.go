// Package apptoken gets GitHub App installation tokens without the App's private key: Cloud
// KMS signs each App's login (a JWT), found in a key ring by its label, and GitHub exchanges
// the login for a token with the permissions asked, which is revoked when no longer needed
// (openspec/specs/stage-apply; design.md of apply-credentials-for-stage-2, Decision 6).
package apptoken

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// header is the login's JOSE header.
const header = `{"alg":"RS256","typ":"JWT"}`

// NewJWT is an App's login for clientID, issued 60 seconds before now and valid until 9
// minutes after it, signed by sign (RS256 over the header and claims).
func NewJWT(clientID string, now time.Time, sign func(input []byte) ([]byte, error)) (string, error) {
	claims, err := json.Marshal(struct {
		Iat int64  `json:"iat"`
		Exp int64  `json:"exp"`
		Iss string `json:"iss"`
	}{now.Unix() - 60, now.Unix() + 540, clientID})
	if err != nil {
		return "", err
	}
	input := b64(header) + "." + b64(string(claims))
	sig, err := sign([]byte(input))
	if err != nil {
		return "", err
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig), nil
}

func b64(s string) string { return base64.RawURLEncoding.EncodeToString([]byte(s)) }
