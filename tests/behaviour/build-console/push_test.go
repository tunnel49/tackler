package buildconsole_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/consoleimage"
	"github.com/tunnel49/tackler/internal/testsupport/registry"
)

const (
	pushToken = "ya29.read-write-example"
	repoName  = "t49-seedaa/tackler/console"
)

// pushed builds the image once and pushes it to reg as Apply does.
func push(t *testing.T, img built, reg *registry.Server, reference string) error {
	t.Helper()
	return consoleimage.Push(img.settings["CONSOLE_IMAGE_DIR"], reference, pushToken, reg.URL())
}

// Scenario: The image is pushed
// (with Scenario: Blobs already there are not sent again)
func TestTheImageIsPushed(t *testing.T) {
	img := mustBuild(t, workspace(t))
	d := img.settings["CONSOLE_IMAGE"]
	ref := "europe-north1-docker.pkg.dev/" + repoName + "@" + d
	t.Run("to an empty registry", func(t *testing.T) {
		reg := registry.New(t, pushToken)
		if err := push(t, img, reg, ref); err != nil {
			t.Fatal(err)
		}
		manifests := reg.Manifests(repoName)
		if len(manifests) != 1 || manifests[d] == nil {
			t.Fatalf("the registry holds manifests %v, want only %s", keys(manifests), d)
		}
		var m struct {
			Config struct{ Digest string }   `json:"config"`
			Layers []struct{ Digest string } `json:"layers"`
		}
		if err := json.Unmarshal(manifests[d], &m); err != nil {
			t.Fatal(err)
		}
		for _, b := range []string{m.Config.Digest, m.Layers[0].Digest} {
			if _, ok := reg.Blob(repoName, b); !ok {
				t.Errorf("blob %s was not pushed", b)
			}
		}
	})
	t.Run("with the layer there already", func(t *testing.T) {
		reg := registry.New(t, pushToken)
		all := blobs(t, img.settings["CONSOLE_IMAGE_DIR"])
		var m struct {
			Layers []struct{ Digest string } `json:"layers"`
		}
		_ = json.Unmarshal(all[d], &m)
		reg.PutBlob(repoName, all[m.Layers[0].Digest])
		if err := push(t, img, reg, ref); err != nil {
			t.Fatal(err)
		}
		uploads := 0
		for _, r := range reg.Requests() {
			if r.Method == "PUT" && strings.Contains(r.Path, "/blobs/uploads/") {
				uploads++
				if strings.Contains(r.Query, strings.TrimPrefix(m.Layers[0].Digest, "sha256:")) {
					t.Errorf("the layer was uploaded again")
				}
			}
		}
		if uploads != 1 || len(reg.Manifests(repoName)) != 1 {
			t.Errorf("%d uploads and manifests %v, want the config alone and the manifest", uploads, keys(reg.Manifests(repoName)))
		}
	})
}

func keys(m map[string][]byte) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// Scenario: Another digest is not pushed
func TestAnotherDigestIsNotPushed(t *testing.T) {
	img := mustBuild(t, workspace(t))
	reg := registry.New(t, pushToken)
	other := "sha256:" + strings.Repeat("f", 64)
	err := push(t, img, reg, "europe-north1-docker.pkg.dev/"+repoName+"@"+other)
	if err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), img.settings["CONSOLE_IMAGE"]) {
		t.Errorf("push of another digest = %v, want an error naming both digests", err)
	}
	if n := len(reg.Requests()); n != 0 {
		t.Errorf("%d requests reached the registry", n)
	}
}

// Scenario: The registry refuses
func TestTheRegistryRefuses(t *testing.T) {
	img := mustBuild(t, workspace(t))
	reg := registry.New(t, pushToken)
	reg.Refuse(403, `{"errors":[{"code":"DENIED","message":"Permission \"artifactregistry.repositories.uploadArtifacts\" denied"}]}`)
	err := push(t, img, reg, "europe-north1-docker.pkg.dev/"+repoName+"@"+img.settings["CONSOLE_IMAGE"])
	if err == nil || !strings.Contains(err.Error(), "403") || !strings.Contains(err.Error(), "artifactregistry.repositories.uploadArtifacts") {
		t.Errorf("push = %v, want the registry's status and message", err)
	}
}
