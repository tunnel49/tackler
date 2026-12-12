package githubprovider_test

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Scenario: A saved plan is applied with the apply's token
func TestASavedPlanIsAppliedWithTheApplysToken(t *testing.T) {
	api := newAPI(t)
	w := newWorkDir(t, labelConfiguration).at(api)
	w.must("init", "-input=false")
	w.must("plan", "-input=false", "-out=tfplan", "-var=token=read-token")
	w.must("apply", "-input=false", "-var=token=write-token", "tfplan")

	want := githubapi.Label{Name: "tackler:smoke", Color: "0e8a16", Description: "Proves the path"}
	if got := api.Labels("tunnel49/tackler"); !slices.Contains(got, want) {
		t.Errorf("tunnel49/tackler holds %+v, want %+v among them", got, want)
	}
	written := writes(api.Requests())
	if len(written) == 0 {
		t.Fatal("no write was made, want the label's creation")
	}
	for _, r := range written {
		if r.Token != "write-token" {
			t.Errorf("%s %s carried Authorization %q, want the bearer token write-token", r.Method, r.Path, r.Authorization)
		}
	}

	for name, text := range map[string]string{
		"the saved plan": savedPlanText(t, filepath.Join(w.dir, "tfplan")),
		"the state":      readFile(t, filepath.Join(w.dir, "terraform.tfstate")),
	} {
		for _, token := range []string{"read-token", "write-token"} {
			if strings.Contains(text, token) {
				t.Errorf("%s holds %s", name, token)
			}
		}
	}
}

// savedPlanText is a saved plan's file as it is on disk followed by every entry of the zip
// archive it is, uncompressed, so a token is found whether stored or compressed.
func savedPlanText(t *testing.T, path string) string {
	t.Helper()
	var b strings.Builder
	b.WriteString(readFile(t, path))
	z, err := zip.OpenReader(path)
	if err != nil {
		t.Fatalf("the saved plan %s is not a zip archive: %v", path, err)
	}
	defer z.Close()
	for _, f := range z.File {
		r, err := f.Open()
		if err != nil {
			t.Fatalf("opening %s in the saved plan: %v", f.Name, err)
		}
		data, err := io.ReadAll(r)
		r.Close()
		if err != nil {
			t.Fatalf("reading %s in the saved plan: %v", f.Name, err)
		}
		b.Write(data)
	}
	return b.String()
}

// readFile is a file's content; the test fails when it can't be read.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading %s: %v", path, err)
	}
	return string(data)
}
