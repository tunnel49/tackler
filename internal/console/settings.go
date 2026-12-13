package console

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

// settings are the console's, from its environment and the image's /config (design.md of
// console-sign-in, Decision 3).
type settings struct {
	url        string // the console's own address, no trailing slash
	approver   string // the approver's GitHub user ID
	org        string // the organization whose Apps are shown
	secret     string // the client secret's resource name, projects/<p>/secrets/<s>
	clientID   string // "" until the client ID is committed
	manifest   []byte // the sign-in App's manifest
	github     string // GitHub's web address
	api        string // GitHub's API
	metadata   string // the metadata server
	secrets    string // Secret Manager's API
	repository string // owner/name of Tackler's repository, for the import link
}

func readSettings(env []string) (settings, error) {
	get := lookup(env)
	or := func(name, def string) string {
		if v := get(name); v != "" {
			return strings.TrimSuffix(v, "/")
		}
		return def
	}
	s := settings{
		url: strings.TrimSuffix(get("CONSOLE_URL"), "/"), approver: get("APPROVER_GITHUB_ID"),
		org: get("GITHUB_ORG"), secret: get("CLIENT_SECRET"),
		github: or("GITHUB_URL", "https://github.com"), api: or("GITHUB_API_URL", "https://api.github.com"),
		metadata: or("METADATA_URL", "http://metadata.google.internal"),
		secrets:  or("SECRET_MANAGER_URL", "https://secretmanager.googleapis.com"),
	}
	s.repository = or("TACKLER_REPOSITORY", s.org+"/tackler")
	var missing []string
	for _, v := range []struct{ name, value string }{{"CONSOLE_URL", s.url}, {"APPROVER_GITHUB_ID", s.approver},
		{"GITHUB_ORG", s.org}, {"CLIENT_SECRET", s.secret}} {
		if v.value == "" {
			missing = append(missing, v.name)
		}
	}
	if len(missing) > 0 {
		return s, errors.New("missing settings: " + strings.Join(missing, ", "))
	}
	dir := or("CONFIG_DIR", "/config")
	var err error
	if s.manifest, err = os.ReadFile(filepath.Join(dir, "signin.json")); err != nil {
		return s, errors.New("the sign-in App's manifest can't be read: " + err.Error())
	}
	if id, err := os.ReadFile(filepath.Join(dir, "signin.client-id")); err == nil {
		s.clientID = strings.TrimSpace(string(id))
	}
	return s, nil
}

func lookup(env []string) func(string) string {
	m := map[string]string{}
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		m[k] = v
	}
	return func(k string) string { return m[k] }
}
