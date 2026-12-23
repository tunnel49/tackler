package bootstrap

import (
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Location is where the key ring is (main's constant).
const Location = "europe-north1"

// gcloud runs gcloud with the program's environment plus CLOUDSDK_CORE_PROJECT, so the
// operator's own gcloud configuration is left alone (design.md Decision 2).
type gcloud struct {
	r   run.Runner
	dir string
	env []string
}

func newGcloud(r run.Runner, dir string, environ []string, project string) gcloud {
	env := append([]string{}, environ...)
	return gcloud{r: r, dir: dir, env: append(env, "CLOUDSDK_CORE_PROJECT="+project)}
}

// call runs gcloud with args; a non-zero exit is a gcloudError carrying gcloud's error output.
func (g gcloud) call(args ...string) (string, error) {
	res, err := g.r.Run(run.Command{Name: "gcloud", Args: args, Dir: g.dir, Env: g.env})
	if err != nil {
		return "", err
	}
	if res.Code != 0 {
		return "", gcloudError{strings.TrimSpace(res.Stderr)}
	}
	return res.Stdout, nil
}

type gcloudError struct{ stderr string }

func (e gcloudError) Error() string { return e.stderr }
