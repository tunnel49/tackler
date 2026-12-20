package stage_test

// Unit tests of stage 2's settings and config checks (design.md of
// apply-credentials-for-stage-2, Decision 10).

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const ring = "projects/example-seed/locations/europe-north1/keyRings/example-ring"

var appRoles = []string{"readonly", "repos", "labels", "planning"}

// manifest is main's App manifest of role, from config/github/apps/.
func manifest(t *testing.T, role string) string {
	t.Helper()
	root, err := fakecli.ModuleRoot()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "config", "github", "apps", role+".json"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// appFiles are the Apps' manifests and client IDs of a valid stage 2 run.
func appFiles(t *testing.T) map[string]string {
	files := map[string]string{}
	for _, role := range appRoles {
		files["config/github/apps/"+role+".json"] = manifest(t, role)
		files["config/github/apps/"+role+".client-id"] = "Iv-" + role + "\n"
	}
	return files
}

// stage2Config adds stage 2's settings and the Apps' manifests and client IDs.
func stage2Config(t *testing.T) func(*options) {
	return func(o *options) {
		o.Env["KEYRING"] = ring
		o.Env["GITHUB_API_URL"] = "http://127.0.0.1:9"
		o.Env["GITHUB_REPOSITORY_OWNER"] = "tunnel49"
		// The built sign-in image: a layout whose index names its one manifest.
		image := `{"schemaVersion":2}`
		sum := sha256.Sum256([]byte(image))
		digest := "sha256:" + hex.EncodeToString(sum[:])
		o.Env["SIGNIN_IMAGE"] = digest
		o.Env["SIGNIN_IMAGE_LAYOUT"] = "signin-image"
		o.Files["signin-image/index.json"] = `{"schemaVersion":2,"manifests":[{"digest":"` + digest + `"}]}`
		o.Files["signin-image/blobs/sha256/"+hex.EncodeToString(sum[:])] = image
		for _, role := range appRoles {
			o.Files["config/github/apps/"+role+".json"] = manifest(t, role)
			o.Files["config/github/apps/"+role+".client-id"] = "Iv-" + role + "\n"
		}
	}
}

func TestStage2sSettingsAreCheckedWithTheOthers(t *testing.T) {
	for name, tc := range map[string]struct {
		env   map[string]string
		unset []string
		want  string
	}{
		"missing": {unset: []string{"KEYRING", "GITHUB_API_URL", "GITHUB_REPOSITORY_OWNER", "STATE_BUCKET"},
			want: "missing settings: STATE_BUCKET, KEYRING, GITHUB_API_URL, GITHUB_REPOSITORY_OWNER"},
		"malformed": {env: map[string]string{"KEYRING": ring + "/cryptoKeys/k", "GITHUB_API_URL": "ftp://example", "GITHUB_REPOSITORY_OWNER": "tunnel49/tackler"},
			want: "KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>; " +
				`GITHUB_API_URL is not an http or https URL: "ftp://example"; GITHUB_REPOSITORY_OWNER is not a GitHub login: "tunnel49/tackler"`},
		"key ring name only": {env: map[string]string{"KEYRING": "example-ring"},
			want: "KEYRING must be projects/<project>/locations/<location>/keyRings/<ring>"},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyFactory(t, applyFake(t), workloads, stage2Config(t), func(o *options) {
				for k, v := range tc.env {
					o.Env[k] = v
				}
				o.Unset = tc.unset
			})
			wantStop(t, res, tc.want)
			noCalls(t, res)
		})
	}
}

func TestTheAppsConfigIsChecked(t *testing.T) {
	for name, tc := range map[string]struct {
		files  map[string]string
		remove []string
		want   string
	}{
		"client ID missing": {remove: []string{"config/github/apps/labels.client-id"},
			want: "config/github/apps/labels.client-id can't be read"},
		"manifest missing": {remove: []string{"config/github/apps/repos.json"},
			want: "config/github/apps/repos.json can't be read"},
		"not a manifest": {files: map[string]string{"config/github/apps/readonly.json": "not a manifest\n"},
			want: "config/github/apps/readonly.json is not an App manifest (a name t49-tackler-<name> and permissions read or write)"},
		"another name": {files: map[string]string{"config/github/apps/repos.json": `{"name":"tunnel49-repos","default_permissions":{"issues":"write"}}`},
			want: "config/github/apps/repos.json is not an App manifest (a name t49-tackler-<name> and permissions read or write)"},
		"no permissions": {files: map[string]string{"config/github/apps/repos.json": `{"name":"t49-tackler-repos","default_permissions":{}}`},
			want: "config/github/apps/repos.json is not an App manifest (a name t49-tackler-<name> and permissions read or write)"},
		"admin permission": {files: map[string]string{"config/github/apps/repos.json": `{"name":"t49-tackler-repos","default_permissions":{"administration":"admin"}}`},
			want: "config/github/apps/repos.json is not an App manifest (a name t49-tackler-<name> and permissions read or write)"},
		"two client IDs": {files: map[string]string{"config/github/apps/planning.client-id": "Iv-a Iv-b\n", "config/github/apps/repos.client-id": " \n"},
			want: "config/github/apps/repos.client-id does not hold a client ID; config/github/apps/planning.client-id does not hold a client ID"},
	} {
		t.Run(name, func(t *testing.T) {
			res := applyFactory(t, applyFake(t), workloads, stage2Config(t), func(o *options) {
				for k, v := range tc.files {
					o.Files[k] = v
				}
				for _, f := range tc.remove {
					delete(o.Files, f)
				}
			})
			wantStop(t, res, tc.want)
			noCalls(t, res)
		})
	}
}

// KEYRING is every stage's setting (plan-finds-keys-by-label), not stage 2's.
func TestOtherStagesNeedNoneOfStage2sSettings(t *testing.T) {
	res := applyFactory(t, applyFake(t), func(o *options) {
		o.Env["GITHUB_API_URL"] = "not a URL"
		o.Files["config/github/apps/readonly.json"] = "not a manifest"
	})
	if res.Code != 0 {
		t.Errorf("exit %d, stderr %s", res.Code, res.Stderr)
	}
}
