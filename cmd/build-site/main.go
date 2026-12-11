// build-site — write the App bootstrap page site/apps/index.html from config/github/apps/*.json
// (internal/site). With -check it only compares and fails if the page is out of date (ci).
//
//	go run ./cmd/build-site [-check]   (from the repository root)
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/tunnel49/tackler/internal/site"
)

func main() {
	os.Exit(cli(os.Args[1:], os.Stdout))
}

// cli is the whole command, run from the repository root.
func cli(args []string, out io.Writer) int {
	check := len(args) == 1 && args[0] == "-check"
	if len(args) > 0 && !check {
		fmt.Fprintln(out, "usage: build-site [-check]")
		return 2
	}
	fail := func(err error) int {
		fmt.Fprintln(out, "::error title=build-site::"+err.Error())
		return 1
	}
	ms, err := site.Manifests(filepath.Join("config", "github", "apps"))
	if err != nil {
		return fail(err)
	}
	page, err := site.Apps(ms)
	if err != nil {
		return fail(err)
	}
	path := filepath.Join("site", "apps", "index.html")
	if check {
		have, _ := os.ReadFile(path)
		if !bytes.Equal(have, page) {
			return fail(fmt.Errorf("%s doesn't match config/github/apps: run go run ./cmd/build-site and commit it", path))
		}
		fmt.Fprintln(out, path, "is up to date")
		return 0
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fail(err)
	}
	if err := os.WriteFile(path, page, 0o644); err != nil {
		return fail(err)
	}
	fmt.Fprintln(out, "wrote", path)
	return 0
}
