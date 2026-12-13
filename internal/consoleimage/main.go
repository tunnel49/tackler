package consoleimage

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/run"
)

// Main is build-console's entry point: it builds the console image of the checked-out code
// (GITHUB_WORKSPACE) into RUNNER_TEMP/console-image and hands CONSOLE_IMAGE (its digest) and
// CONSOLE_IMAGE_DIR on to the job's later steps through GITHUB_ENV. r runs the Go toolchain; dir
// is the working directory relative settings are read against; env is the whole environment,
// also the toolchain's.
func Main(r run.Runner, dir string, args, env []string, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		fmt.Fprintln(stderr, "usage: build-console   (settings from the environment)")
		return 2
	}
	get := func(name string) string {
		v := ""
		for _, kv := range env {
			if k, val, ok := strings.Cut(kv, "="); ok && k == name {
				v = val
			}
		}
		if v != "" && !filepath.IsAbs(v) && dir != "" {
			v = filepath.Join(dir, v)
		}
		return v
	}
	repo, temp, githubEnv := get("GITHUB_WORKSPACE"), get("RUNNER_TEMP"), get("GITHUB_ENV")
	var missing []string
	for _, s := range []struct{ name, value string }{{"GITHUB_WORKSPACE", repo}, {"RUNNER_TEMP", temp}, {"GITHUB_ENV", githubEnv}} {
		if s.value == "" {
			missing = append(missing, s.name)
		}
	}
	if len(missing) > 0 {
		annotate.Error(stderr, "missing settings: "+strings.Join(missing, ", "))
		return 1
	}
	img, err := Build(r, repo, filepath.Join(temp, "console-image"), env)
	if err != nil {
		annotate.Error(stderr, err.Error())
		return 1
	}
	f, err := os.OpenFile(githubEnv, os.O_APPEND|os.O_WRONLY, 0)
	if err == nil {
		_, err = fmt.Fprintf(f, "CONSOLE_IMAGE=%s\nCONSOLE_IMAGE_DIR=%s\n", img.Digest, img.Dir)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	if err != nil {
		annotate.Error(stderr, "can't write GITHUB_ENV: "+err.Error())
		return 1
	}
	fmt.Fprintln(stdout, "Built the console image "+img.Digest)
	return 0
}
