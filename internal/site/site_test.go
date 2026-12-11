package site_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/site"
)

func write(t *testing.T, dir, module, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, module+".json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadonlyComesFirst(t *testing.T) {
	dir := t.TempDir()
	for _, m := range []string{"repos", "labels", "readonly"} {
		write(t, dir, m, `{"name": "tunnel49-tackler-`+m+`"}`)
	}
	ms, err := site.Manifests(dir)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range ms {
		got = append(got, m.Module)
	}
	if strings.Join(got, ",") != "readonly,labels,repos" {
		t.Errorf("order %v", got)
	}
}

func TestNameMustMatchModule(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "labels", `{"name": "tunnel49-tackler-repos"}`)
	if _, err := site.Manifests(dir); err == nil || !strings.Contains(err.Error(), "want \"tunnel49-tackler-labels\"") {
		t.Fatalf("got %v", err)
	}
}

// The manifests are built into the page as JSON that no manifest text can break out of.
func TestManifestsAreEmbeddedSafely(t *testing.T) {
	page, err := site.Apps([]site.Manifest{{Module: "labels", JSON: json.RawMessage(`{"name":"tunnel49-tackler-labels","description":"</script><script>alert(1)</script>"}`)}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(page), "</script>") != 2 {
		t.Error("a manifest closed its script element")
	}
	m := regexp.MustCompile(`id="manifests">(.*)</script>`).FindSubmatch(page)
	var data struct {
		Order []string
		Apps  map[string]struct{ Description string }
	}
	if m == nil || json.Unmarshal(m[1], &data) != nil {
		t.Fatalf("no manifests block in the page")
	}
	if data.Order[0] != "labels" || data.Apps["labels"].Description != "</script><script>alert(1)</script>" {
		t.Errorf("manifests: %+v", data)
	}
}
