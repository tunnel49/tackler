// Behaviour tests for Apply's push of the sign-in image (openspec/changes/signin-deploy/specs/
// stage-apply/spec.md, "Apply pushes the image the agreed plan deploys, before applying", and
// object-writes' "A manifest is pushed by digest, never by tag"). They call stage.Main
// in-process as the other Apply tests do, with a stand-in Artifact Registry
// (internal/testsupport/registry) as the registry every image request goes to.
package behaviour_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/registry"
)

// image is a built sign-in image: an OCI image layout as build-signin-image leaves it.
type image struct {
	layout   string            // the layout's directory (absolute)
	digest   string            // the manifest's digest, as SIGNIN_IMAGE gives it
	manifest []byte            // the manifest's content
	blobs    map[string][]byte // the configuration and the layers, by digest
	base     []string          // the base image's layers' digests
}

const manifestType = "application/vnd.oci.image.manifest.v1+json"

// builtImage writes a built image's layout: a base layer, the program's layer and their
// configuration, the manifest and the index that names it.
func builtImage(t *testing.T) image {
	t.Helper()
	img := image{layout: t.TempDir(), blobs: map[string][]byte{}}
	write := func(content []byte) map[string]any {
		d := registry.Digest(content)
		path := filepath.Join(img.layout, "blobs", "sha256", strings.TrimPrefix(d, "sha256:"))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
		return map[string]any{"digest": d, "size": len(content)}
	}
	blob := func(mediaType string, content []byte) map[string]any {
		desc := write(content)
		desc["mediaType"] = mediaType
		img.blobs[desc["digest"].(string)] = content
		return desc
	}
	const layerType = "application/vnd.oci.image.layer.v1.tar+gzip"
	base := blob(layerType, []byte("base layer of the sign-in image"))
	program := blob(layerType, []byte("program layer of the sign-in image"))
	config := blob("application/vnd.oci.image.config.v1+json", []byte(`{"architecture":"amd64","os":"linux","config":{"Entrypoint":["/signin"]}}`))
	img.base = []string{base["digest"].(string)}
	manifest, _ := json.Marshal(map[string]any{
		"schemaVersion": 2, "mediaType": manifestType, "config": config,
		"layers": []any{base, program},
	})
	m := write(manifest)
	m["mediaType"] = manifestType
	img.manifest, img.digest = manifest, m["digest"].(string)
	index, _ := json.Marshal(map[string]any{"schemaVersion": 2, "manifests": []any{m}})
	if err := os.WriteFile(filepath.Join(img.layout, "index.json"), index, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(img.layout, "oci-layout"), []byte(`{"imageLayoutVersion":"1.0.0"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	return img
}

// noRegistryRequests checks that the stand-in registry got no request.
func noRegistryRequests(t *testing.T, reg *registry.Server) {
	t.Helper()
	if rs := reg.Requests(); len(rs) > 0 {
		t.Errorf("the registry got %d requests, want none: %v", len(rs), rs)
	}
}

// Scenario: A plan that deploys no image pushes nothing
func TestAPlanThatDeploysNoImagePushesNothing(t *testing.T) {
	t.Run("stage 2, a label only", func(t *testing.T) {
		res := startStage2(t, stage2{})
		wantStage2Applied(t, res)
		noRegistryRequests(t, res.reg)
	})
	t.Run("stage 1", func(t *testing.T) {
		reg := registry.New(t)
		res := startApply(t, apply{registry: reg.URL()})
		wantApplied(t, res)
		noRegistryRequests(t, reg)
	})
}

// layoutNaming is a layout whose index names the image digest, whose manifest it holds under
// that name (for runs that give SIGNIN_IMAGE a value of their own).
func layoutNaming(t *testing.T, digest string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "blobs", "sha256", strings.TrimPrefix(digest, "sha256:"))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"schemaVersion":2}`), 0o644); err != nil {
		t.Fatal(err)
	}
	index := `{"schemaVersion":2,"manifests":[{"mediaType":"` + manifestType + `","digest":"` + digest + `"}]}`
	if err := os.WriteFile(filepath.Join(dir, "index.json"), []byte(index), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// --- Requirement: Stage 2's settings are checked before anything is called (modified) ---

// Scenario: The built image is missing
func TestTheBuiltImageIsMissing(t *testing.T) {
	for name, tc := range map[string]struct {
		s    stage2
		want []string
	}{
		"unset":               {stage2{unset: []string{"SIGNIN_IMAGE_LAYOUT"}}, []string{"SIGNIN_IMAGE_LAYOUT"}},
		"a layout without it": {stage2{env: map[string]string{"SIGNIN_IMAGE": digestA, "SIGNIN_IMAGE_LAYOUT": builtImage(t).layout}}, []string{"SIGNIN_IMAGE_LAYOUT", digestA}},
	} {
		t.Run(name, func(t *testing.T) {
			res := startStage2(t, tc.s)
			msg := stopped(t, res.Result, wlFresh)
			nothingApplied(t, res.Result)
			mentions(t, msg, tc.want...)
			noExternalCalls(t, res.Result)
			noRequests(t, res.api)
			noRegistryRequests(t, res.reg)
		})
	}
}
