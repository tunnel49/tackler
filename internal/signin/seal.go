package signin

// The sign-in under way, sealed in the pre-sign-in cookie (design.md Decision 1 of
// signin-review-fixes): nothing about it is kept on the server before its callback.

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"io"
	"strconv"
	"strings"
	"time"
)

// newSealer is AES-256-GCM under a 32-byte key read from random.
func newSealer(random io.Reader) (cipher.AEAD, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(random, key); err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// seal is start sealed under the service's key with a new nonce, for the cookie named cookie
// (its additional data, so that a cookie's value doesn't open as another's), base64url.
func (s *Service) seal(cookie string, start signInStart) (string, error) {
	nonce := make([]byte, s.sealer.NonceSize())
	if _, err := io.ReadFull(s.cfg.Random, nonce); err != nil {
		return "", err
	}
	plain := start.state + " " + start.verifier + " " + strconv.FormatInt(start.at.UnixNano(), 10)
	return base64.RawURLEncoding.EncodeToString(s.sealer.Seal(nonce, nonce, []byte(plain), []byte(cookie))), nil
}

// errNotSealed is a cookie value this run of the service didn't seal for that cookie.
var errNotSealed = errors.New("the pre-sign-in cookie wasn't sealed by this service")

// open is what value, the cookie named cookie, seals, or errNotSealed.
func (s *Service) open(cookie, value string) (signInStart, error) {
	sealed, err := base64.RawURLEncoding.DecodeString(value)
	n := s.sealer.NonceSize()
	if err != nil || len(sealed) < n {
		return signInStart{}, errNotSealed
	}
	plain, err := s.sealer.Open(nil, sealed[:n], sealed[n:], []byte(cookie))
	if err != nil {
		return signInStart{}, errNotSealed
	}
	parts := strings.Split(string(plain), " ")
	if len(parts) != 3 {
		return signInStart{}, errNotSealed
	}
	at, err := strconv.ParseInt(parts[2], 10, 64)
	if err != nil {
		return signInStart{}, errNotSealed
	}
	return signInStart{parts[0], parts[1], time.Unix(0, at)}, nil
}
