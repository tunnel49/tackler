// Behaviour tests for the sign-in web service, one per scenario of the web-sign-in spec and the
// sign-in requirement of upstream-errors (openspec/changes/signin-web-service/specs/). They build
// the service in-process with signin.New, its settings and everything it depends on passed in,
// against fakes of GitHub (internal/testsupport/githubapi), the metadata server
// (internal/testsupport/metadataserver) and Secret Manager (internal/testsupport/secretmanager).
// Setting names are design.md's (Decision 2).
package signin_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/signin"
	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
	"github.com/tunnel49/tackler/internal/testsupport/metadataserver"
	"github.com/tunnel49/tackler/internal/testsupport/secretmanager"
)

// fakes are the upstreams one service talks to.
type fakes struct {
	github   *githubapi.Server
	metadata *metadataserver.Server
	secrets  *secretmanager.Server
}

func newFakes(t *testing.T) fakes {
	return fakes{githubapi.New(t), metadataserver.New(t), secretmanager.New(t)}
}

// requests counts the requests that reached any fake.
func (f fakes) requests() int {
	return len(f.github.Requests()) + len(f.metadata.Requests()) + len(f.secrets.Requests())
}

// settings are the spec's conventions, as the environment names them.
func settings() map[string]string {
	return map[string]string{
		"APPROVER_GITHUB_ID": "1001",
		"GITHUB_ORG":         "tunnel49",
		"SERVICE_URL":        "https://tackler.example",
		"SIGNIN_SECRET":      "projects/seed/secrets/signin",
	}
}

func environ(m map[string]string) []string {
	var env []string
	for k, v := range m {
		env = append(env, k+"="+v)
	}
	return env
}

// config is the service's configuration against f with env, logging to log.
func config(f fakes, env map[string]string, log *bytes.Buffer) signin.Config {
	return signin.Config{
		Env:              environ(env),
		GitHubURL:        f.github.URL(),
		GitHubAPIURL:     f.github.URL(),
		MetadataURL:      f.metadata.URL(),
		SecretManagerURL: f.secrets.URL(),
		Log:              log,
	}
}

// Scenario: A setting is missing
func TestASettingIsMissing(t *testing.T) {
	for _, missing := range []string{"GITHUB_ORG", "APPROVER_GITHUB_ID"} {
		t.Run(missing, func(t *testing.T) {
			f := newFakes(t)
			env := settings()
			delete(env, missing)
			var log bytes.Buffer
			svc, err := signin.New(config(f, env, &log))
			if err == nil || svc != nil {
				t.Fatalf("New without %s = %v, %v; want an error and no service", missing, svc, err)
			}
			if !strings.Contains(log.String(), missing) {
				t.Errorf("the log doesn't name %s:\n%s", missing, log.String())
			}
			if n := f.requests(); n != 0 {
				t.Errorf("%d requests reached the fakes, want none", n)
			}
		})
	}
}
