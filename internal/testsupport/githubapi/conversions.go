package githubapi

import (
	"encoding/json"
	"net/http"
	"regexp"
)

// Conversion is what GitHub answers for one manifest code: the created App's details, its
// private key (PEM) and secrets, as POST /app-manifests/{code}/conversions returns them. A code
// is answered once; a second use gets 404, as GitHub answers a used or expired code.
type Conversion struct {
	Slug          string            `json:"slug"`
	Name          string            `json:"name"`
	ClientID      string            `json:"client_id"`
	Owner         string            `json:"-"`
	Permissions   map[string]string `json:"permissions"`
	Events        []string          `json:"events"`
	PEM           string            `json:"pem"`
	ClientSecret  string            `json:"client_secret"`
	WebhookSecret string            `json:"webhook_secret"`
	// Public, HookAttributes, CallbackURLs and RedirectURL are sent only when set: GitHub's
	// documented answer holds none of them (manifest-conversion checks, review finding M3).
	Public         *bool           `json:"public,omitempty"`
	HookAttributes *HookAttributes `json:"hook_attributes,omitempty"`
	CallbackURLs   []string        `json:"callback_urls,omitempty"`
	RedirectURL    string          `json:"redirect_url,omitempty"`
}

// HookAttributes is an App's webhook, as a manifest names it.
type HookAttributes struct {
	URL string `json:"url"`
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
