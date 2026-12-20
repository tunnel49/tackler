// Behaviour tests for Apply's push of the sign-in image (openspec/changes/signin-deploy/specs/
// stage-apply/spec.md, "Apply pushes the image the agreed plan deploys, before applying", and
// object-writes' "A manifest is pushed by digest, never by tag"). They call stage.Main
// in-process as the other Apply tests do, with a stand-in Artifact Registry
// (internal/testsupport/registry) as the registry every image request goes to.
package behaviour_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	cmdrun "github.com/tunnel49/tackler/internal/run"
	"github.com/tunnel49/tackler/internal/testsupport/registry"
	"github.com/tunnel49/tackler/internal/testsupport/tofuplan"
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
	t.Run("2-project-factory", func(t *testing.T) {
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

// --- Requirement: Apply pushes the image the agreed plan deploys, before applying ---

// signinRepository is the seed project's image repository the sign-in image is pushed to, and
// signinRegistry the host stage 2's code names it by.
const (
	signinRegistry   = "europe-north1-docker.pkg.dev"
	signinRepository = "example-seed/tackler/signin"
)

// serviceCreate is a plan's creation of the sign-in service, deploying image.
func serviceCreate(image string) tofuplan.Change {
	return tofuplan.Change{
		Address: "google_cloud_run_v2_service.tackler",
		Actions: createAction,
		After: map[string]any{
			"name":     "tackler",
			"location": "europe-north1",
			"template": []any{map[string]any{
				"containers": []any{map[string]any{"image": image}},
			}},
		},
	}
}

// deploying is a valid stage 2 apply in which both plans create the sign-in service from
// image, the stand-in registry accepting pushes with the read-write access, and snapshot
// (when not nil) called just before OpenTofu applies.
func deploying(image string, snapshot func()) stage2 {
	p := planOf(labelsBug(), serviceCreate(image))
	return stage2{
		approved: p, fresh: p,
		registry: func(reg *registry.Server) { reg.AcceptPushes(rwToken) },
		observe: func(c cmdrun.Command) {
			if snapshot != nil && c.Name == "tofu" && len(c.Args) > 0 && c.Args[0] == "apply" {
				snapshot()
			}
		},
	}
}

// writes are the requests that would write to a registry (anything but GET and HEAD).
func writes(reg *registry.Server) []registry.Request {
	var out []registry.Request
	for _, r := range reg.Requests() {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			out = append(out, r)
		}
	}
	return out
}

// Scenario: The image is pushed before the stage is applied
func TestTheImageIsPushedBeforeTheStageIsApplied(t *testing.T) {
	img := builtImage(t)
	var reg *registry.Server
	var heldAtApply map[string][]byte // what the repository held when OpenTofu applied
	s := deploying(signinRegistry+"/"+signinRepository+"@"+img.digest, func() {
		heldAtApply = map[string][]byte{}
		if m, ok := reg.Manifest(signinRepository, img.digest); ok {
			heldAtApply[img.digest] = m
		}
		for d := range img.blobs {
			if b, ok := reg.Blob(signinRepository, d); ok {
				heldAtApply[d] = b
			}
		}
	})
	setUp := s.registry
	s.registry = func(r *registry.Server) { reg = r; setUp(r) }
	res := startStage2(t, s)
	wantStage2Applied(t, res)
	if heldAtApply == nil {
		t.Fatal("OpenTofu never applied")
	}
	if got := heldAtApply[img.digest]; !bytes.Equal(got, img.manifest) {
		t.Errorf("when OpenTofu applied, %s held manifest %s = %q, want the layout's %q", signinRepository, img.digest, got, img.manifest)
	}
	for d, want := range img.blobs {
		if got := heldAtApply[d]; !bytes.Equal(got, want) {
			t.Errorf("when OpenTofu applied, %s held blob %s = %q, want the layout's %q", signinRepository, d, got, want)
		}
	}
	// AND every request carries the read-write access as its credential, and none names a tag.
	auth := "Basic " + base64.StdEncoding.EncodeToString([]byte("oauth2accesstoken:"+rwToken))
	for _, r := range reg.Requests() {
		if r.Authorization != auth {
			t.Errorf("%s %s carries %q, want the read-write access", r.Method, r.Path, r.Authorization)
		}
		if strings.Contains(r.Path, "/manifests/") && !strings.HasSuffix(r.Path, "/manifests/"+img.digest) {
			t.Errorf("%s %s names a manifest by something other than its digest", r.Method, r.Path)
		}
		if strings.Contains(r.Query, "tag=") {
			t.Errorf("%s %s?%s names a tag", r.Method, r.Path, r.Query)
		}
	}
}

// --- Requirement: Only the image push writes whole objects to a registry
// (openspec/changes/signin-deploy/specs/object-writes/spec.md) ---

// Scenario: A manifest is pushed by digest, never by tag
func TestAManifestIsPushedByDigestNeverByTag(t *testing.T) {
	img := builtImage(t)
	var reg *registry.Server
	s := deploying(signinRegistry+"/"+signinRepository+"@"+img.digest, nil)
	setUp := s.registry
	s.registry = func(r *registry.Server) { reg = r; setUp(r) }
	res := startStage2(t, s)
	wantStage2Applied(t, res)
	puts := 0
	for _, r := range reg.Requests() {
		if r.Method != http.MethodPut || !strings.Contains(r.Path, "/manifests/") {
			continue
		}
		puts++
		if r.Path != "/v2/"+signinRepository+"/manifests/"+img.digest {
			t.Errorf("PUT %s names the manifest by something other than its digest %s", r.Path, img.digest)
		}
	}
	if puts == 0 {
		t.Errorf("no manifest was put; requests: %v", reg.Requests())
	}
}

// Scenario: What the repository holds is not uploaded again
func TestWhatTheRepositoryHoldsIsNotUploadedAgain(t *testing.T) {
	img := builtImage(t)
	var reg *registry.Server
	s := deploying(signinRegistry+"/"+signinRepository+"@"+img.digest, nil)
	setUp := s.registry
	s.registry = func(r *registry.Server) {
		reg = r
		setUp(r)
		for _, d := range img.base {
			r.AddBlob(signinRepository, img.blobs[d])
		}
	}
	res := startStage2(t, s)
	wantStage2Applied(t, res)
	uploads := 0
	for _, r := range writes(reg) {
		if r.Method == http.MethodPost {
			uploads++
		}
		for _, d := range img.base {
			if strings.Contains(r.Query, strings.TrimPrefix(d, "sha256:")) {
				t.Errorf("%s %s?%s uploads the base layer %s, which the repository holds", r.Method, r.Path, r.Query, d)
			}
		}
	}
	if want := len(img.blobs) - len(img.base); uploads != want {
		t.Errorf("%d uploads started, want %d (the blobs the repository doesn't hold)", uploads, want)
	}
}

// Scenario: Plans that differ push nothing
func TestPlansThatDifferPushNothing(t *testing.T) {
	img := builtImage(t)
	s := deploying(signinRegistry+"/"+signinRepository+"@"+img.digest, nil)
	s.fresh = planOf(append(s.fresh.Changes, reposLoom())...)
	res := startStage2(t, s)
	stage2Refused(t, res)
	if w := writes(res.reg); len(w) > 0 {
		t.Errorf("the registry got %d writes, want none: %v", len(w), w)
	}
}

// Scenario: The plan deploys another image
func TestThePlanDeploysAnotherImage(t *testing.T) {
	img := builtImage(t)
	for name, image := range map[string]string{
		"another digest":                        signinRegistry + "/" + signinRepository + "@" + digestB,
		"a repository outside the seed project": signinRegistry + "/other-project/tackler/signin@" + img.digest,
		"a path holding ..":                     signinRegistry + "/example-seed/tackler/../../other-project/tackler/signin@" + img.digest,
		"a path with an empty segment":          signinRegistry + "/example-seed/tackler//signin@" + img.digest,
	} {
		t.Run(name, func(t *testing.T) {
			want := []string{"nothing was applied to stage 2-workloads", image}
			if name == "another digest" {
				want = append(want, img.digest)
			}
			res := startStage2(t, deploying(image, nil))
			msg := stopped(t, res.Result, "")
			nothingApplied(t, res.Result)
			mentions(t, msg, want...)
			if w := writes(res.reg); len(w) > 0 {
				t.Errorf("the registry got %d writes, want none: %v", len(w), w)
			}
		})
	}
}

// Scenario: The plan makes another Cloud Run resource (change signin-deploy-review-fixes)
// (each other type runs the built image too, so only its type stops Apply.)
func TestThePlanMakesAnotherCloudRunResource(t *testing.T) {
	img := builtImage(t)
	image := signinRegistry + "/" + signinRepository + "@" + img.digest
	containers := []any{map[string]any{"image": image}}
	for _, c := range []tofuplan.Change{
		{Address: "google_cloud_run_v2_job.planted", Actions: createAction, After: map[string]any{
			"name": "planted", "template": []any{map[string]any{"template": []any{map[string]any{"containers": containers}}}}}},
		{Address: "google_cloud_run_service.planted", Actions: createAction, After: map[string]any{
			"name": "planted", "template": []any{map[string]any{"spec": []any{map[string]any{"containers": containers}}}}}},
		{Address: "module.planted.google_cloud_run_v2_worker_pool.planted", Actions: createAction, After: map[string]any{
			"name": "planted", "template": []any{map[string]any{"containers": containers}}}},
	} {
		t.Run(c.Address, func(t *testing.T) {
			s := deploying(image, nil)
			p := planOf(append(s.fresh.Changes, c)...)
			s.approved, s.fresh = p, p
			res := startStage2(t, s)
			msg := stopped(t, res.Result, "")
			nothingApplied(t, res.Result)
			mentions(t, msg, "nothing was applied to stage 2-workloads", c.Address)
			if w := writes(res.reg); len(w) > 0 {
				t.Errorf("the registry got %d writes, want none: %v", len(w), w)
			}
		})
	}
}

// Scenario: The plan's image is known only after apply (change signin-deploy-review-fixes)
// (tofu leaves an unknown value out of "after" and marks it true in "after_unknown".)
func TestThePlansImageIsKnownOnlyAfterApply(t *testing.T) {
	builtImage(t)
	unknown := tofuplan.Change{
		Address: "google_cloud_run_v2_service.tackler",
		Actions: createAction,
		After: map[string]any{
			"name": "tackler", "location": "europe-north1",
			"template": []any{map[string]any{"containers": []any{map[string]any{}}}},
		},
		AfterUnknown: map[string]any{
			"template": []any{map[string]any{"containers": []any{map[string]any{"image": true}}}},
		},
	}
	s := deploying("", nil)
	p := planOf(labelsBug(), unknown)
	s.approved, s.fresh = p, p
	res := startStage2(t, s)
	msg := stopped(t, res.Result, "")
	nothingApplied(t, res.Result)
	mentions(t, msg, "nothing was applied to stage 2-workloads", "google_cloud_run_v2_service.tackler", "not known")
	if w := writes(res.reg); len(w) > 0 {
		t.Errorf("the registry got %d writes, want none: %v", len(w), w)
	}
}

// Scenario: The push fails
func TestThePushFails(t *testing.T) {
	img := builtImage(t)
	const refusal = `{"errors":[{"code":"DENIED","message":"Permission 'artifactregistry.repositories.uploadArtifacts' denied on resource (or it may not exist)."}]}`
	s := deploying(signinRegistry+"/"+signinRepository+"@"+img.digest, nil)
	setUp := s.registry
	s.registry = func(r *registry.Server) {
		setUp(r)
		r.RefusePushes(http.StatusForbidden, refusal)
	}
	res := startStage2(t, s)
	msg := stopped(t, res.Result, "")
	nothingApplied(t, res.Result)
	mentions(t, msg, "nothing was applied to stage 2-workloads", "Permission 'artifactregistry.repositories.uploadArtifacts' denied")
	notShown(t, res, []string{rwToken})
}

// Requirement "Apply pushes the image the agreed plan deploys, before applying": the read-write
// access goes to the plan's registry only, also when the registry gives an upload address on
// another host.
func TestAnUploadAddressOnAnotherHostIsRefused(t *testing.T) {
	img := builtImage(t)
	elsewhere := registry.New(t)
	s := deploying(signinRegistry+"/"+signinRepository+"@"+img.digest, nil)
	setUp := s.registry
	s.registry = func(r *registry.Server) {
		setUp(r)
		r.SendUploadsTo(elsewhere.URL())
	}
	res := startStage2(t, s)
	msg := stopped(t, res.Result, "")
	nothingApplied(t, res.Result)
	mentions(t, msg, "nothing was applied to stage 2-workloads", strings.TrimPrefix(elsewhere.URL(), "http://"))
	noRegistryRequests(t, elsewhere)
}
