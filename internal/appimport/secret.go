package appimport

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// clientSecret is the secret in the key ring's project that holds the sign-in App's client
// secret (stage 0 makes it, without a value).
const clientSecret = "console-github-client-secret"

func (k kms) secrets(args ...string) (run.Result, error) {
	args = append(args, "--project="+k.project)
	return k.r.Run(run.Command{Name: "gcloud", Args: args, Dir: k.dir, Env: k.env})
}

// addSecretVersion stores value as a new version of the client secret and returns the version's
// number. The value is in a private file only while gcloud reads it.
func (k kms) addSecretVersion(value string) (string, error) {
	tmp, err := os.MkdirTemp("", "app-import-")
	if err != nil {
		return "", fmt.Errorf("no private directory for the client secret: %w", err)
	}
	defer os.RemoveAll(tmp)
	file := filepath.Join(tmp, "client-secret")
	if err := os.WriteFile(file, []byte(value), 0o600); err != nil {
		return "", fmt.Errorf("the client secret can't be written to a private file: %w", err)
	}
	res, err := k.secrets("secrets", "versions", "add", clientSecret, "--data-file="+file, "--format=value(name)")
	if f := res.Failed(err); f != nil {
		return "", fmt.Errorf("Secret Manager did not store the client secret in %s: %w", clientSecret, f)
	}
	name := strings.TrimSpace(res.Stdout)
	return name[strings.LastIndex(name, "/")+1:], nil
}

// checkSecret checks, when the checkout has the sign-in App's manifest, that the client secret
// exists and can be seen, before the code is used.
func (k kms) checkSecret(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(appsDir), signinRole+".json")); err != nil {
		return nil
	}
	res, err := k.secrets("secrets", "describe", clientSecret, "--format=value(name)")
	if f := res.Failed(err); f != nil {
		return fmt.Errorf("the secret %s of project %s can't be read (stage 0 makes it, and lets app-import add versions to it): %w", clientSecret, k.project, f)
	}
	return nil
}
