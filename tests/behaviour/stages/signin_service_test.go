// Behaviour tests for where and how the sign-in service runs, one per scenario of the
// signin-service spec (openspec/changes/signin-deploy/specs/signin-service/spec.md). Each runs
// the scenario's .tftest.hcl with stand-in providers, as stages_test.go describes.
package stages_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// signinService is the sign-in service's address in stage 2: every whole plan of stage 2 holds
// it, so the scenarios of other specs that read a whole plan leave it out.
const signinService = "google_cloud_run_v2_service.tackler"

// Requirement: Stage 0 makes the image repository

// Scenario: The image repository is planned
func TestTheImageRepositoryIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The image repository is planned",
		stage: "0-bootstrap",
		file:  "signin-repository.tftest.hcl",
	})
}

// Scenario: The repository waits for stage 0's own Artifact Registry role
// (Read from `tofu graph`, whose nodes are whole resources: the repository and every
// google_artifact_registry_repository_iam_* must reach google_project_iam_member.stage, the seed
// project's configured grants. That those hold "bootstrap-rw roles/artifactregistry.admin" is
// scenario "The bootstrap read-write identity manages Artifact Registry".)
func TestTheRepositoryWaitsForStage0sOwnArtifactRegistryRole(t *testing.T) {
	t.Parallel()
	const grant = "google_project_iam_member.stage"
	edges := graphEdges(newLiveStage(t, "0-bootstrap", nil, "").must("graph"))
	waiting := []string{"google_artifact_registry_repository.tackler"}
	for from := range edges {
		if strings.HasPrefix(from, "google_artifact_registry_repository_iam_") {
			waiting = append(waiting, from)
		}
	}
	if len(waiting) < 2 {
		t.Fatalf("stage 0's graph has no grant on the repository; nodes: %v", edges)
	}
	for _, from := range waiting {
		if !reaches(edges, from, grant) {
			t.Errorf("%s does not come after %s (the grant of roles/artifactregistry.admin to tackler-bootstrap-rw)", from, grant)
		}
	}
}

// graphEdgeRE is one edge of `tofu graph`: "[root] <from> (expand)" -> "[root] <to> (expand)".
var graphEdgeRE = regexp.MustCompile(`"\[root\] ([^" ]+)[^"]*" -> "\[root\] ([^" ]+)[^"]*"`)

// graphEdges maps each node of a `tofu graph` output to the nodes it depends on.
func graphEdges(dot string) map[string][]string {
	edges := map[string][]string{}
	for _, m := range graphEdgeRE.FindAllStringSubmatch(dot, -1) {
		edges[m[1]] = append(edges[m[1]], m[2])
	}
	return edges
}

// reaches reports whether from depends on to, directly or through other nodes.
func reaches(edges map[string][]string, from, to string) bool {
	seen := map[string]bool{}
	next := []string{from}
	for len(next) > 0 {
		n := next[0]
		next = next[1:]
		for _, d := range edges[n] {
			if d == to {
				return true
			}
			if !seen[d] {
				seen[d] = true
				next = append(next, d)
			}
		}
	}
	return false
}

// Requirement: Stage 0 makes the service's own account

// Scenario: The service's account is planned
func TestTheServicesAccountIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service's account is planned",
		stage: "0-bootstrap",
		file:  "signin-account.tftest.hcl",
	})
}

// Requirement: Stage 2 runs the sign-in service from the built image

// Scenario: The service is planned
func TestTheServiceIsPlanned(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service is planned",
		stage: "2-workloads",
		file:  "service-planned.tftest.hcl",
	})
}

// Scenario: An image not named by digest is refused
// (one case per file: signin_image = latest, then sha256:abc. A plan that fails plans nothing.)
func TestAnImageNotNamedByDigestIsRefused(t *testing.T) {
	t.Parallel()
	for _, file := range []string{"image-tag-refused.tftest.hcl", "image-short-digest-refused.tftest.hcl"} {
		t.Run(file, func(t *testing.T) {
			t.Parallel()
			runScenario(t, scenario{
				name:       "An image not named by digest is refused",
				stage:      "2-workloads",
				file:       file,
				failingRun: "an_image_not_named_by_digest_is_refused",
				want:       []string{"signin_image"},
			})
		})
	}
}

// Requirement: The service runs at most one instance

// Scenario: One instance at most
func TestOneInstanceAtMost(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "One instance at most",
		stage: "2-workloads",
		file:  "one-instance.tftest.hcl",
	})
}

// Requirement: The service keeps its CPU while it runs (change signin-deploy-review-fixes)

// Scenario: CPU is kept between requests
func TestCPUIsKeptBetweenRequests(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "CPU is kept between requests",
		stage: "2-workloads",
		file:  "cpu-kept.tftest.hcl",
	})
}

// Requirement: The App's callback is the service's own address (change signin-deploy-review-fixes)

// Scenario: A manifest whose callback is the service's address
func TestAManifestWhoseCallbackIsTheServicesAddress(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A manifest whose callback is the service's address",
		stage: "2-workloads",
		file:  "callback-matches.tftest.hcl",
	})
}

// Scenario: A manifest whose callback is another address
func TestAManifestWhoseCallbackIsAnotherAddress(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "A manifest whose callback is another address",
		stage:      "2-workloads",
		file:       "callback-drift-refused.tftest.hcl",
		failingRun: "a_manifest_whose_callback_is_another_address",
		want: []string{
			"config/github/apps/signin.json",
			"https://tackler-123456789012.europe-north1.run.app/callback",
			"https://tackler-999999999999.europe-north1.run.app/callback",
		},
	})
}

// Requirement: Anyone can reach the service without an access grant

// Scenario: The invoker check is off and ingress is open
func TestTheInvokerCheckIsOffAndIngressIsOpen(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The invoker check is off and ingress is open",
		stage: "2-workloads",
		file:  "invoker-check-off.tftest.hcl",
	})
}

// Scenario: No public grant
// (read from the code of every tofu/<n>-<name>/, modules included, comments blanked out; seen
// failing on a copy with a planted allUsers member, a planted allAuthenticatedUsers member and a
// planted Cloud Run IAM resource, so it can't rot into reading nothing.)
func TestNoPublicGrant(t *testing.T) {
	t.Parallel()
	for _, problem := range publicAccess(root) {
		t.Errorf("Scenario %q: %s", "No public grant", problem)
	}
}

// Scenario: No public grant
func TestNoPublicGrantRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, file, code, want string }{
		{"an allUsers member", "0-bootstrap/planted.tf",
			`resource "google_project_iam_member" "planted" {
  project = "p"
  role    = "roles/viewer"
  member  = "allUsers"
}`, "allUsers"},
		{"an allAuthenticatedUsers member in a module", "2-workloads/modules/planted/main.tf",
			`resource "google_storage_bucket_iam_member" "planted" {
  bucket = "b"
  role   = "roles/storage.objectViewer"
  member = "allAuthenticatedUsers"
}`, "allAuthenticatedUsers"},
		{"a Cloud Run IAM resource", "2-workloads/planted.tf",
			`resource "google_cloud_run_v2_service_iam_member" "planted" {}`, "google_cloud_run_v2_service_iam_member"},
		{"a Cloud Run IAM resource, google-beta", "2-project-factory/planted.tf",
			`resource "google-beta_cloud_run_service_iam_binding" "planted" {}`, "google-beta_cloud_run_service_iam_binding"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := t.TempDir()
			copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
			plant(t, filepath.Join(copied, "tofu", filepath.FromSlash(c.file)), "\n"+c.code+"\n")
			if problems := publicAccess(copied); !mentions(problems, c.want) || !mentions(problems, c.file) {
				t.Errorf("planted %s in tofu/%s; the check found %q, want a problem naming %s in that file", c.name, c.file, problems, c.want)
			}
		})
	}
	t.Run("a commented-out member is not code", func(t *testing.T) {
		t.Parallel()
		copied := t.TempDir()
		copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
		plant(t, filepath.Join(copied, "tofu", "2-workloads", "planted.tf"), "# member = \"allUsers\"\n")
		if problems := publicAccess(copied); len(problems) != 0 {
			t.Errorf("the check found %q in a comment, want nothing", problems)
		}
	})
}

// cloudRunIAM is a Cloud Run IAM resource type (a service's or a job's member, binding or
// policy), from either Google provider.
var cloudRunIAM = regexp.MustCompile(`^google(-beta)?_cloud_run(_v2)?_\w+_iam_\w+$`)

// publicAccess reads every tofu/<n>-<name>/ under repo (modules included; .terraform/ and the
// stage's own tests/ left out) as text, comments blanked out, and returns a problem for each
// line that names allUsers or allAuthenticatedUsers and each Cloud Run IAM resource, plus one
// when it read no stage.
func publicAccess(repo string) []string {
	var problems []string
	entries, err := os.ReadDir(filepath.Join(repo, "tofu"))
	if err != nil {
		return []string{fmt.Sprintf("read tofu/: %v", err)}
	}
	stages := 0
	for _, e := range entries {
		if !e.IsDir() || !stageDirRE.MatchString(e.Name()) {
			continue
		}
		stages++
		files, err := readStageAt(repo, e.Name())
		if err != nil {
			problems = append(problems, fmt.Sprintf("read tofu/%s/: %v", e.Name(), err))
			continue
		}
		for _, f := range files {
			for i, l := range f.lines {
				for _, public := range []string{"allUsers", "allAuthenticatedUsers"} {
					if strings.Contains(l, public) {
						problems = append(problems, fmt.Sprintf("%s:%d: names %s: no stage grants to everyone", f.path, i+1, public))
					}
				}
			}
		}
		for _, b := range blocks(files) {
			if b.kind == "resource" && cloudRunIAM.MatchString(b.typ) {
				problems = append(problems, fmt.Sprintf("%s:%d: resource %q %q is a Cloud Run IAM resource: the service turns its invoker check off instead", b.file, b.line, b.typ, b.name))
			}
		}
	}
	if stages == 0 {
		problems = append(problems, "tofu/ holds no <n>-<name>/ stage directory")
	}
	return problems
}

// Requirement: The service is given its settings and no secret

// Scenario: The service's settings
// (with the repository's config/gcp/org-setup/)
func TestTheServicesSettings(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service's settings",
		stage: "2-workloads",
		file:  "service-settings.tftest.hcl",
	})
}

// Scenario: The service is given the other Apps' manifests (change setup-creates-every-app)
func TestTheServiceIsGivenTheOtherAppsManifests(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service is given the other Apps' manifests",
		stage: "2-workloads",
		file:  "service-app-manifests.tftest.hcl",
	})
}

// Scenario: The service is given the key ring, the App keys' labels and the import page
// (change app-key-readiness)
func TestTheServiceIsGivenTheKeyRingTheAppKeysLabelsAndTheImportPage(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service is given the key ring, the App keys' labels and the import page",
		stage: "2-workloads",
		file:  "service-key-readiness.tftest.hcl",
	})
}

// Scenario: The service is given the App's manifest (change signin-deploy-review-fixes)
func TestTheServiceIsGivenTheAppsManifest(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service is given the App's manifest",
		stage: "2-workloads",
		file:  "service-manifest.tftest.hcl",
	})
}

// Scenario: No secret reaches the service's configuration
func TestNoSecretReachesTheServicesConfiguration(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "No secret reaches the service's configuration",
		stage: "2-workloads",
		file:  "no-secret-in-service.tftest.hcl",
	})
}

// Requirement: The service is marked as stage 2's

// Scenario: The service's labels
func TestTheServicesLabels(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "The service's labels",
		stage: "2-workloads",
		file:  "service-labels.tftest.hcl",
	})
}

// Scenario: Stage 2 names what stage 0 makes
// (stage 0 planned with its test inputs and stage 2 with the stage 2 test inputs, both seed
// project t49-seedaa; each plan is read as `tofu test -verbose` prints it. Stage 0's repository
// and account are read from what it plans for them, the account's email built as Google builds
// it, from its ID and project; stage 2's image and account from the service it plans.)
func TestStage2NamesWhatStage0Makes(t *testing.T) {
	t.Parallel()
	name := "Stage 2 names what stage 0 makes"
	// planned plans the stage with the scenario file and returns the attributes of each address.
	planned := func(t *testing.T, stage, file, run string, addrs ...string) []map[string]string {
		found := map[string]map[string]string{}
		runScenario(t, scenario{
			name:    name,
			stage:   stage,
			file:    file,
			planRun: run,
			check: func(t *testing.T, plan string) {
				for _, o := range plannedObjects(plan) {
					found[o.addr] = o.attrs
				}
			},
		})
		var out []map[string]string
		for _, addr := range addrs {
			if found[addr] == nil {
				t.Fatalf("Scenario %q: tofu/%s/ plans no %s", name, stage, addr)
			}
			out = append(out, found[addr])
		}
		return out
	}
	stage0 := planned(t, "0-bootstrap", "names-for-stage-2.tftest.hcl", "stage_0_makes_the_services_objects",
		"google_artifact_registry_repository.tackler", "google_service_account.web")
	repo, account := stage0[0], stage0[1]
	service := planned(t, "2-workloads", "names-from-stage-0.tftest.hcl", "stage_2_names_stage_0s_objects", signinService)[0]

	wantRepo := repo["location"] + "-docker.pkg.dev/" + repo["project"] + "/" + repo["repository_id"] + "/"
	if image := service["image"]; !strings.HasPrefix(image, wantRepo) {
		t.Errorf("Scenario %q: stage 2's image is %q, want it in stage 0's repository %s", name, image, wantRepo)
	}
	wantAccount := account["account_id"] + "@" + account["project"] + ".iam.gserviceaccount.com"
	if got := service["service_account"]; got != wantAccount {
		t.Errorf("Scenario %q: stage 2's service runs as %q, want stage 0's account %s", name, got, wantAccount)
	}
}

// Scenario: The repository's manifest names the seed project's service
// (change signin-deploy-review-fixes: the stage tests' copy names the test inputs' callback, so
// this reads the repository's own manifest.)
func TestTheRepositorysManifestNamesTheSeedProjectsService(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(root, "config", "github", "apps", "signin.json"))
	if err != nil {
		t.Fatalf("config/github/apps/signin.json: %v", err)
	}
	var manifest struct {
		CallbackURLs []string `json:"callback_urls"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatalf("config/github/apps/signin.json: %v", err)
	}
	form := regexp.MustCompile(`^https://tackler-[0-9]{12}\.europe-north1\.run\.app/callback$`)
	if len(manifest.CallbackURLs) != 1 || !form.MatchString(manifest.CallbackURLs[0]) {
		t.Errorf("config/github/apps/signin.json names the callbacks %q, want one of the form https://tackler-<12 digits>.europe-north1.run.app/callback", manifest.CallbackURLs)
	}
}

// Requirement: No other Cloud Run resource (change signin-deploy-review-fixes)

// Scenario: Stage code declares no other Cloud Run resource
// (read from the code of every tofu/<n>-<name>/, modules included, comments blanked out.)
func TestStageCodeDeclaresNoOtherCloudRunResource(t *testing.T) {
	t.Parallel()
	for _, problem := range otherCloudRun(root) {
		t.Errorf("Scenario %q: %s", "Stage code declares no other Cloud Run resource", problem)
	}
}

// Scenario: Stage code declares no other Cloud Run resource
// (seen failing on a copy with each planted type, so it can't rot into reading nothing.)
func TestStageCodeDeclaresNoOtherCloudRunResourceRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ typ, file string }{
		{"google_cloud_run_service", "2-workloads/planted.tf"},
		{"google_cloud_run_v2_job", "2-workloads/modules/planted/main.tf"},
		{"google_cloud_run_v2_worker_pool", "0-bootstrap/planted.tf"},
		{"google_cloud_run_domain_mapping", "2-project-factory/planted.tf"},
		{"google-beta_cloud_run_v2_job", "2-workloads/planted.tf"},
	} {
		t.Run(c.typ, func(t *testing.T) {
			t.Parallel()
			copied := t.TempDir()
			copyTree(t, filepath.Join(root, "tofu"), filepath.Join(copied, "tofu"))
			plant(t, filepath.Join(copied, "tofu", filepath.FromSlash(c.file)), "\nresource \""+c.typ+"\" \"planted\" {}\n")
			if problems := otherCloudRun(copied); !mentions(problems, c.typ) || !mentions(problems, c.file) {
				t.Errorf("planted %s in tofu/%s; the check found %q, want a problem naming it in that file", c.typ, c.file, problems)
			}
		})
	}
}

// cloudRunType is a Cloud Run resource type of either Google provider; cloudRunService the one
// stage code may declare (Apply checks its image; openspec/specs/stage-apply).
var (
	cloudRunType    = regexp.MustCompile(`^google(-beta)?_cloud_run_`)
	cloudRunService = "google_cloud_run_v2_service"
)

// otherCloudRun reads every tofu/<n>-<name>/ under repo as publicAccess does and returns a
// problem for each declared Cloud Run resource that isn't a google_cloud_run_v2_service, plus
// one when it read no stage.
func otherCloudRun(repo string) []string {
	var problems []string
	entries, err := os.ReadDir(filepath.Join(repo, "tofu"))
	if err != nil {
		return []string{fmt.Sprintf("read tofu/: %v", err)}
	}
	stages := 0
	for _, e := range entries {
		if !e.IsDir() || !stageDirRE.MatchString(e.Name()) {
			continue
		}
		stages++
		files, err := readStageAt(repo, e.Name())
		if err != nil {
			problems = append(problems, fmt.Sprintf("read tofu/%s/: %v", e.Name(), err))
			continue
		}
		for _, b := range blocks(files) {
			if b.kind == "resource" && cloudRunType.MatchString(b.typ) && b.typ != cloudRunService {
				problems = append(problems, fmt.Sprintf("%s:%d: resource %q %q is a Cloud Run resource other than %s, whose image Apply wouldn't check", b.file, b.line, b.typ, b.name, cloudRunService))
			}
		}
	}
	if stages == 0 {
		problems = append(problems, "tofu/ holds no <n>-<name>/ stage directory")
	}
	return problems
}
