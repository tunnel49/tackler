package apptoken_test

// Unit tests of the App login (design.md of apply-credentials-for-stage-2, Decision 6).

import (
	"encoding/base64"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/apptoken"
)

func TestTheLoginCarriesRS256HeaderClaimsAndSignature(t *testing.T) {
	now := time.Unix(1700000000, 0)
	var signed string
	jwt, err := apptoken.NewJWT("Iv-labels", now, func(input []byte) ([]byte, error) {
		signed = string(input)
		return []byte{0xfb, 0xff, 0x01}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		t.Fatalf("%q has %d parts", jwt, len(parts))
	}
	for _, p := range parts {
		if strings.ContainsAny(p, "=+/") {
			t.Errorf("part %q is not base64url without padding", p)
		}
	}
	dec := func(s string) string {
		b, err := base64.RawURLEncoding.DecodeString(s)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := dec(parts[0]); got != `{"alg":"RS256","typ":"JWT"}` {
		t.Errorf("header %s", got)
	}
	if got := dec(parts[1]); got != `{"iat":1699999940,"exp":1700000540,"iss":"Iv-labels"}` {
		t.Errorf("claims %s", got)
	}
	if signed != parts[0]+"."+parts[1] {
		t.Errorf("signed %q, want the header and claims", signed)
	}
	if parts[2] != "-_8B" {
		t.Errorf("signature %q", parts[2])
	}
}

func TestALoginThatCantBeSignedIsAnError(t *testing.T) {
	refused := errors.New("refused")
	jwt, err := apptoken.NewJWT("Iv-labels", time.Unix(1700000000, 0), func([]byte) ([]byte, error) { return nil, refused })
	if !errors.Is(err, refused) || jwt != "" {
		t.Fatalf("%q, %v", jwt, err)
	}
}
