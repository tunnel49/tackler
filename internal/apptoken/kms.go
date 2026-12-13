package apptoken

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// App is a GitHub App: its role (readonly, repos, …), its name and its client ID, the login's
// issuer.
type App struct {
	Role, Name, ClientID string
}

// KMS is a Cloud KMS key ring holding the Apps' keys, used through gcloud with Env (the job's
// own sign-in). No operation reads a key: keys are found by label and sign.
type KMS struct {
	Keyring string // projects/<p>/locations/<l>/keyRings/<r>
	Env     []string
	// Runner runs gcloud (nil: run.Exec{}, the real program), in the working directory Dir
	// ("" is the current directory).
	Runner run.Runner
	Dir    string
}

// Key is the enabled version of an App's key that signs its logins.
type Key struct {
	kms           KMS
	app           App
	name, version string // the key's own ID (last segment of its name), the version's number
}

// Key finds the one key labelled tackler-role=app-<role> in the ring and its highest enabled
// version.
func (k KMS) Key(app App) (Key, error) {
	label := "tackler-role=app-" + app.Role
	res, err := k.gcloud("kms", "keys", "list", "--project="+k.part(1), "--location="+k.part(3), "--keyring="+k.part(5),
		"--filter=labels."+label, "--format=value(name)")
	if f := res.Failed(err); f != nil {
		return Key{}, fmt.Errorf("the keys of %s can't be listed: %w", k.Keyring, f)
	}
	names := strings.Fields(res.Stdout)
	switch len(names) {
	case 0:
		return Key{}, fmt.Errorf("no key labelled %s in %s", label, k.Keyring)
	case 1:
	default:
		return Key{}, fmt.Errorf("%d keys labelled %s", len(names), label)
	}
	// The listing gives the key's full name; the calls below take the key's own ID, which
	// asymmetric-sign puts straight into the request's address beside --keyring, --location
	// and --project (a full name there is answered 404).
	key := Key{kms: k, app: app, name: names[0][strings.LastIndex(names[0], "/")+1:]}
	res, err = k.gcloud("kms", "keys", "versions", "list", "--key="+key.name, "--keyring="+k.part(5),
		"--location="+k.part(3), "--project="+k.part(1), "--filter=state=ENABLED", "--format=value(name)")
	if f := res.Failed(err); f != nil {
		return Key{}, fmt.Errorf("the versions of the key labelled %s can't be listed: %w", label, f)
	}
	highest := 0
	{
		for _, v := range strings.Fields(res.Stdout) {
			n, err := strconv.Atoi(v[strings.LastIndex(v, "/")+1:])
			if err == nil && n > highest {
				highest = n
			}
		}
	}
	if highest == 0 {
		return Key{}, fmt.Errorf("no enabled version of the key labelled %s", label)
	}
	key.version = strconv.Itoa(highest)
	return key, nil
}

// Sign has Cloud KMS sign input (SHA-256 digest) with the key. The input goes through a file in
// a fresh private directory, removed afterwards.
func (k Key) Sign(input []byte) ([]byte, error) {
	refused := fmt.Errorf("Cloud KMS did not sign for %s", k.app.Name)
	dir, err := os.MkdirTemp("", "apptoken-")
	if err != nil {
		return nil, fmt.Errorf("%w: %w", refused, err)
	}
	defer os.RemoveAll(dir) // MkdirTemp makes it 0700
	in, out := filepath.Join(dir, "input"), filepath.Join(dir, "signature")
	if err := os.WriteFile(in, input, 0o600); err != nil {
		return nil, fmt.Errorf("%w: %w", refused, err)
	}
	r := k.kms
	res, err := r.gcloud("kms", "asymmetric-sign", "--key="+k.name, "--version="+k.version, "--keyring="+r.part(5),
		"--location="+r.part(3), "--project="+r.part(1), "--digest-algorithm=sha256", "--input-file="+in, "--signature-file="+out)
	if f := res.Failed(err); f != nil {
		return nil, fmt.Errorf("%w: %w", refused, f)
	}
	sig, err := os.ReadFile(out)
	if err != nil || len(sig) == 0 {
		return nil, fmt.Errorf("%w: no signature in %s (%v)", refused, out, err)
	}
	return sig, nil
}

// part is the i-th slash-separated part of the key ring's name.
func (k KMS) part(i int) string {
	parts := strings.Split(k.Keyring, "/")
	if i < len(parts) {
		return parts[i]
	}
	return ""
}

func (k KMS) gcloud(args ...string) (run.Result, error) {
	r := k.Runner
	if r == nil {
		r = run.Exec{}
	}
	return r.Run(run.Command{Name: "gcloud", Args: args, Dir: k.Dir, Env: k.Env})
}
