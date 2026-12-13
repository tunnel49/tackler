package githubapi

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"regexp"
	"strings"
)

// Conversion is what GitHub answers for one manifest code: the created App's details, its
// private key (PEM) and secrets, as POST /app-manifests/{code}/conversions returns them. A code
// is answered once; a second use gets 404, as GitHub answers a used or expired code.
type Conversion struct {
	Slug          string            `json:"slug"`
	Name          string            `json:"name"`
	Description   string            `json:"description"`
	ExternalURL   string            `json:"external_url"`
	ClientID      string            `json:"client_id"`
	Owner         string            `json:"-"`
	Permissions   map[string]string `json:"permissions"`
	Events        []string          `json:"events"`
	PEM           string            `json:"pem"`
	ClientSecret  string            `json:"client_secret"`
	WebhookSecret string            `json:"webhook_secret"`
	// HookURL is the created App's webhook address ("" for none: GET /app/hook/config answers
	// 404), and Public whether anyone may see it (GET /apps/{slug} without credentials).
	HookURL string `json:"-"`
	Public  bool   `json:"-"`
	// HookStatus and HookBody, when set, answer GET /app/hook/config instead; PublicStatus and
	// PublicBody GET /apps/{slug}.
	HookStatus   int    `json:"-"`
	HookBody     string `json:"-"`
	PublicStatus int    `json:"-"`
	PublicBody   string `json:"-"`
}

var conversionPath = regexp.MustCompile(`^/app-manifests/([^/]+)/conversions$`)

// SetConversion makes code convert, once, into c.
func (s *Server) SetConversion(code string, c Conversion) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conversions == nil {
		s.conversions = map[string]Conversion{}
	}
	s.conversions[code] = c
}

func (s *Server) serveConversions(w http.ResponseWriter, r *http.Request) bool {
	m := conversionPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		return false
	}
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return true
	}
	s.mu.Lock()
	c, ok := s.conversions[m[1]]
	delete(s.conversions, m[1])
	if ok {
		if s.created == nil {
			s.created = map[string]Conversion{}
		}
		s.created[c.Slug] = c
	}
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return true
	}
	type owner struct {
		Login string `json:"login"`
	}
	body, _ := json.Marshal(struct {
		Conversion
		Owner owner `json:"owner"`
	}{c, owner{c.Owner}})
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_, _ = w.Write(body)
	return true
}

var publicAppPath = regexp.MustCompile(`^/apps/([^/]+)$`)

// serveCreated answers, for the Apps a conversion created, GET /app/hook/config (with a login
// signed by the App's own key, iss its client ID) and GET /apps/{slug} without credentials
// (only a public App is found).
func (s *Server) serveCreated(w http.ResponseWriter, r *http.Request, token string) bool {
	switch {
	case r.URL.Path == "/app/hook/config":
		if !allow(w, r, http.MethodGet) {
			return true
		}
		c, ok := s.createdBy(token)
		switch {
		case !ok:
			unauthorized(w)
		case c.HookStatus != 0:
			w.WriteHeader(c.HookStatus)
			_, _ = w.Write([]byte(c.HookBody))
		case c.HookURL == "":
			notFound(w)
		default:
			writeJSON(w, http.StatusOK, map[string]string{"url": c.HookURL, "content_type": "json", "insecure_ssl": "0"})
		}
		return true
	case publicAppPath.MatchString(r.URL.Path) && r.Method == http.MethodGet:
		s.mu.Lock()
		c, ok := s.created[publicAppPath.FindStringSubmatch(r.URL.Path)[1]]
		s.mu.Unlock()
		switch {
		case ok && c.PublicStatus != 0:
			w.WriteHeader(c.PublicStatus)
			_, _ = w.Write([]byte(c.PublicBody))
		case ok && c.Public && r.Header.Get("Authorization") == "":
			writeJSON(w, http.StatusOK, map[string]any{"slug": c.Slug, "name": c.Name})
		default:
			notFound(w)
		}
		return true
	}
	return false
}

// createdBy is the created App whose own key signed jwt, with its client ID as iss.
func (s *Server) createdBy(jwt string) (Conversion, bool) {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return Conversion{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Conversion{}, false
	}
	var claims struct {
		Iss string `json:"iss"`
	}
	if json.Unmarshal(payload, &claims) != nil {
		return Conversion{}, false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Conversion{}, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, c := range s.created {
		if c.ClientID != claims.Iss {
			continue
		}
		block, _ := pem.Decode([]byte(c.PEM))
		if block == nil {
			return Conversion{}, false
		}
		k, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return Conversion{}, false
		}
		sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
		if rsa.VerifyPKCS1v15(&k.PublicKey, crypto.SHA256, sum[:], sig) != nil {
			return Conversion{}, false
		}
		return c, true
	}
	return Conversion{}, false
}
