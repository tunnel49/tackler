// Behaviour tests for the object-writes spec
// (openspec/specs/object-writes/spec.md), one per scenario
// that is about the code itself: the code Tackler runs is read as text (design.md, Decision 3).
// Each check takes a repository root: the scenario tests pass this repository, and the
// planted-violation tests a copy with one violation (design.md, Decision 5). The third
// scenario, "A whole-policy call fails under test", is tested next to the stand-in gcloud, in
// internal/testsupport/fakecli.
package objectwrites_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// root is the repository, seen from this package's directory.
var root = filepath.Join("..", "..", "..")

// Requirement: Tackler never replaces a whole policy or object

// Scenario: No program holds a whole-policy call
func TestNoProgramHoldsAWholePolicyCall(t *testing.T) {
	t.Parallel()
	for _, problem := range wholePolicyCalls(root) {
		t.Error(problem)
	}
}

// Scenario: No program replaces a whole object over the GitHub API
func TestNoProgramReplacesAWholeObjectOverTheGitHubAPI(t *testing.T) {
	t.Parallel()
	for _, problem := range githubPuts(root) {
		t.Error(problem)
	}
}

// Scenario: No stage code writes to Gandi
// (stage 2's DNS module is dropped until it is needed: no Gandi resource at all, record sets
// included.)
func TestNoStageCodeWritesToGandi(t *testing.T) {
	t.Parallel()
	for _, problem := range gandiWrites(root) {
		t.Error(problem)
	}
}

// Scenario: No stage code writes to Gandi
// (The check fails on a copy with one planted Gandi resource.)
func TestNoStageCodeWritesToGandiRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []planted{
		{"a record set in a stage's module", "tofu/2-github/modules/planted/main.tf",
			"resource \"gandi_livedns_record\" \"planted\" {\n  zone = \"example.net\"\n}\n", "tofu/2-github/modules/planted/main.tf"},
		{"a zone's whole record list in a stage's module", "tofu/2-github/modules/planted/main.tf",
			"resource \"gandi_livedns_domain\" \"planted\" {\n  name = \"example.net\"\n}\n", "tofu/2-github/modules/planted/main.tf"},
		{"a domain's settings in stage code", "tofu/2-github/planted.tf",
			"resource   \"gandi_domain\"   \"planted\" {\n  name = \"example.net\"\n}\n", "tofu/2-github/planted.tf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := copyRepo(t)
			plant(t, copied, c.file, c.text)
			problems := gandiWrites(copied)
			if !mentions(problems, c.want) {
				t.Errorf("planted a Gandi resource in %s; the check found %q, want a problem naming the file", c.file, problems)
			}
		})
	}
}

// Scenario: Organization policies are written one rule per object
func TestOrganizationPoliciesAreWrittenOneRulePerObject(t *testing.T) {
	t.Parallel()
	for _, problem := range orgPolicyWrites(root) {
		t.Error(problem)
	}
}

// Scenario: Organization policies are written one rule per object
// (The check fails on a copy with one planted organization policy resource of another kind.)
func TestOrganizationPoliciesAreWrittenOneRulePerObjectRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []planted{
		{"an organization's policy through the older API in stage code", "tofu/0-org-setup/planted.tf",
			"resource \"google_organization_policy\" \"planted\" {\n  org_id     = \"100000000001\"\n  constraint = \"compute.requireOsLogin\"\n}\n", "tofu/0-org-setup/planted.tf"},
		{"a folder's policy through the older API in a stage's module", "tofu/2-github/modules/planted/main.tf",
			"resource   \"google_folder_organization_policy\"   \"planted\" {\n  folder     = \"folders/1\"\n  constraint = \"compute.requireOsLogin\"\n}\n", "tofu/2-github/modules/planted/main.tf"},
		{"a project's policy through the older API in stage code", "tofu/2-project-factory/planted.tf",
			"resource \"google_project_organization_policy\" \"planted\" {\n  project    = \"t49-aaaaaa\"\n  constraint = \"compute.requireOsLogin\"\n}\n", "tofu/2-project-factory/planted.tf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := copyRepo(t)
			plant(t, copied, c.file, c.text)
			problems := orgPolicyWrites(copied)
			if !mentions(problems, c.want) {
				t.Errorf("planted an organization policy resource in %s; the check found %q, want a problem naming the file", c.file, problems)
			}
		})
	}
}

// planted is one violation planted in a copy of the repository.
type planted struct {
	name string
	file string // slash-separated, relative to the repository
	text string
	want string // what the problem names
}

// Scenario: No program holds a whole-policy call
// (design.md, Decision 5: the check fails on a copy with one planted violation of each kind.)
func TestNoProgramHoldsAWholePolicyCallRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []planted{
		{"gcloud set-iam-policy in a command's logic", "internal/planted/planted.go",
			"package planted\n\nvar args = []string{\"projects\", \"set-iam-policy\", \"p\", \"policy.json\"}\n", "internal/planted/planted.go"},
		{"setIamPolicy in a command's logic", "internal/planted/planted.go",
			"package planted\n\nconst method = \":setIamPolicy\"\n", "internal/planted/planted.go"},
		{"set-iam-policy in a command", "cmd/planted/main.go",
			"package main\n\nfunc main() { _ = \"gcloud kms keys set-iam-policy\" }\n", "cmd/planted/main.go"},
		{"set-iam-policy in a workflow", ".github/workflows/planted.yaml",
			"jobs:\n  x:\n    steps:\n      - run: gcloud organizations set-iam-policy 1 policy.json\n", ".github/workflows/planted.yaml"},
		{"set-iam-policy in an action", ".github/actions/planted/action.yaml",
			"runs:\n  using: composite\n  steps:\n    - run: gcloud storage buckets set-iam-policy gs://b p.json\n      shell: bash\n", ".github/actions/planted/action.yaml"},
		{"set-iam-policy in stage code", "tofu/0-org-setup/planted.tf",
			"resource \"terraform_data\" \"planted\" {\n  provisioner \"local-exec\" {\n    command = \"gcloud projects set-iam-policy p policy.json\"\n  }\n}\n", "tofu/0-org-setup/planted.tf"},
		{"set-iam-policy in a stage's module", "tofu/0-org-setup/modules/planted/main.tf",
			"locals {\n  call = \"gcloud folders set-iam-policy 1 p.json\"\n}\n", "tofu/0-org-setup/modules/planted/main.tf"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := copyRepo(t)
			plant(t, copied, c.file, c.text)
			problems := wholePolicyCalls(copied)
			if !mentions(problems, c.want) {
				t.Errorf("planted a whole-policy call in %s; the check found %q, want a problem naming the file", c.file, problems)
			}
		})
	}
}

// Scenario: No program holds a whole-policy call
// (design.md, Decision 3: test code and the fakes name the refused calls on purpose.)
func TestNoProgramHoldsAWholePolicyCallLeavesOutTestCode(t *testing.T) {
	t.Parallel()
	copied := copyRepo(t)
	plant(t, copied, "internal/planted/planted_test.go", "package planted_test\n\nconst call = \"set-iam-policy\"\n")
	plant(t, copied, "internal/testsupport/planted/planted.go", "package planted\n\nconst call = \"setIamPolicy\"\n")
	if problems := wholePolicyCalls(copied); len(problems) != 0 {
		t.Errorf("the check found %q in test code, want nothing", problems)
	}
}

// Scenario: No program holds a whole-policy call
// (change signin-deploy, design.md Decision 7: a custom role's permission, such as
// run.services.setIamPolicy, which Cloud Run's invoker setting needs, is no call; the API method
// is still refused, as the planted cases show.)
func TestNoProgramHoldsAWholePolicyCallLeavesOutAPermissionName(t *testing.T) {
	t.Parallel()
	copied := copyRepo(t)
	plant(t, copied, "tofu/0-org-setup/planted.tf", "resource \"google_project_iam_custom_role\" \"planted\" {\n  permissions = [\"run.services.setIamPolicy\", \"run.services.get\"]\n}\n")
	for _, p := range wholePolicyCalls(copied) {
		if strings.Contains(p, "tofu/0-org-setup/planted.tf") {
			t.Errorf("the check found %q, a permission name, want nothing", p)
		}
	}
}

// Scenario: No program holds a whole-policy call
// (design.md, Decision 3: the check fails when it read no file of a kind it expects.)
func TestNoProgramHoldsAWholePolicyCallFailsWhenItReadsNothing(t *testing.T) {
	t.Parallel()
	for _, kind := range readKinds {
		t.Run("no "+kind.name, func(t *testing.T) {
			t.Parallel()
			copied := copyRepo(t)
			kind.remove(t, copied)
			problems := wholePolicyCalls(copied)
			if !mentions(problems, kind.name) {
				t.Errorf("removed every %s; the check found %q, want a problem saying it read no %s", kind.name, problems, kind.name)
			}
		})
	}
}

// Scenario: No program replaces a whole object over the GitHub API
// (design.md, Decision 5: the check fails on a copy with one planted PUT of each form.)
func TestNoProgramReplacesAWholeObjectOverTheGitHubAPIRefusesAPlantedOne(t *testing.T) {
	t.Parallel()
	for _, c := range []planted{
		{"http.MethodPut in a command's logic", "internal/planted/planted.go",
			"package planted\n\nimport \"net/http\"\n\nvar method = http.MethodPut\n", "internal/planted/planted.go"},
		{`"PUT" in a command's logic`, "internal/planted/planted.go",
			"package planted\n\nconst method = \"PUT\"\n", "internal/planted/planted.go"},
		{`"PUT" in a command`, "cmd/planted/main.go",
			"package main\n\nfunc main() { _ = \"PUT\" }\n", "cmd/planted/main.go"},
		{"gh api -X PUT in a workflow", ".github/workflows/planted.yaml",
			"jobs:\n  x:\n    steps:\n      - run: gh api -X PUT repos/o/r/topics -f names[]=x\n", ".github/workflows/planted.yaml"},
		{"gh api --method=PUT in a workflow", ".github/workflows/planted.yaml",
			"jobs:\n  x:\n    steps:\n      - run: gh api --method=PUT repos/o/r/topics\n", ".github/workflows/planted.yaml"},
		{"gh api --method put in an action", ".github/actions/planted/action.yaml",
			"runs:\n  using: composite\n  steps:\n    - run: gh api --method put repos/o/r/branches/main/protection\n      shell: bash\n", ".github/actions/planted/action.yaml"},
		{"curl --request PUT in an action", ".github/actions/planted/action.yaml",
			"runs:\n  using: composite\n  steps:\n    - run: curl --request PUT https://api.github.com/repos/o/r/topics\n      shell: bash\n", ".github/actions/planted/action.yaml"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			copied := copyRepo(t)
			plant(t, copied, c.file, c.text)
			problems := githubPuts(copied)
			if !mentions(problems, c.want) {
				t.Errorf("planted a PUT in %s; the check found %q, want a problem naming the file", c.file, problems)
			}
		})
	}
}

// Scenario: No program replaces a whole object over the GitHub API
// (design.md, Decision 3: test code and the fakes are left out.)
func TestNoProgramReplacesAWholeObjectOverTheGitHubAPILeavesOutTestCode(t *testing.T) {
	t.Parallel()
	copied := copyRepo(t)
	plant(t, copied, "internal/planted/planted_test.go", "package planted_test\n\nimport \"net/http\"\n\nvar method = http.MethodPut\n")
	plant(t, copied, "internal/testsupport/planted/planted.go", "package planted\n\nconst method = \"PUT\"\n")
	if problems := githubPuts(copied); len(problems) != 0 {
		t.Errorf("the check found %q in test code, want nothing", problems)
	}
}

// Scenario: No program replaces a whole object over the GitHub API
// (design.md, Decision 3: the check fails when it read no file of a kind it expects.)
func TestNoProgramReplacesAWholeObjectOverTheGitHubAPIFailsWhenItReadsNothing(t *testing.T) {
	t.Parallel()
	for _, kind := range readKinds {
		if kind.name == stageKind {
			continue // the GitHub check doesn't read stage code
		}
		t.Run("no "+kind.name, func(t *testing.T) {
			t.Parallel()
			copied := copyRepo(t)
			kind.remove(t, copied)
			problems := githubPuts(copied)
			if !mentions(problems, kind.name) {
				t.Errorf("removed every %s; the check found %q, want a problem saying it read no %s", kind.name, problems, kind.name)
			}
		})
	}
}

// The kinds of file the checks read, by the name their problems use.
const (
	goKind       = "Go file"
	workflowKind = "workflow"
	actionKind   = "action file"
	stageKind    = "stage .tf file"
)

// readKinds are the kinds of file a check must read, each with how to remove them from a copy.
var readKinds = []struct {
	name   string
	remove func(t *testing.T, repo string)
}{
	{goKind, func(t *testing.T, repo string) { removeAll(t, repo, "cmd", "internal") }},
	{workflowKind, func(t *testing.T, repo string) { removeAll(t, repo, ".github/workflows") }},
	{actionKind, func(t *testing.T, repo string) { removeAll(t, repo, ".github/actions") }},
	{stageKind, func(t *testing.T, repo string) { removeAll(t, repo, "tofu") }},
}

// sourceFile is one file a check reads.
type sourceFile struct {
	path string // relative to the repository, with forward slashes
	kind string
	text string
}

// wholePolicyCallRE is a call that sets a whole access policy: gcloud's verb or the API method.
// A permission name (`<service>.<resource>.setIamPolicy`, in a custom role) is no call.
var wholePolicyCallRE = regexp.MustCompile(`set-iam-policy|(?:^|[^.\w])setIamPolicy`)

// wholePolicyCalls reads the code Tackler runs under repo (Go commands and logic, workflows,
// actions, stage code) and returns a problem for each line holding a whole-policy call, plus
// one for each kind of file it read none of.
func wholePolicyCalls(repo string) []string {
	files, problems := readSources(repo, goKind, workflowKind, actionKind, stageKind)
	for _, f := range files {
		problems = append(problems, matching(f, wholePolicyCallRE, "sets a whole access policy")...)
	}
	return problems
}

// goPutRE is a PUT request in Go code; shellPutRE one in a workflow or action (gh api, curl).
var (
	goPutRE    = regexp.MustCompile(`http\.MethodPut\b|"PUT"`)
	shellPutRE = regexp.MustCompile(`(?i)(-X\s*|--method[=\s]\s*|--request[=\s]\s*)['"]?PUT\b`)
)

// githubPuts reads the Go commands and logic, workflows and actions under repo and returns a
// problem for each line sending a PUT request, plus one for each kind of file it read none of.
func githubPuts(repo string) []string {
	files, problems := readSources(repo, goKind, workflowKind, actionKind)
	for _, f := range files {
		re := shellPutRE
		if f.kind == goKind {
			re = goPutRE
		}
		if f.kind == goKind && f.path == imagePushFile {
			// The image push's PUTs write content-addressed objects to a registry, never to
			// the GitHub API (spec object-writes, "Only the image push writes whole objects to
			// a registry"); any other PUT there is still a problem.
			problems = append(problems, matching(f, githubAPIRE, "names the GitHub API in the image push")...)
			f.text = imagePutRE.ReplaceAllString(f.text, "")
		}
		problems = append(problems, matching(f, re, "sends a PUT request: replaces a whole object over the GitHub API")...)
	}
	return problems
}

// gandiResourceRE is a Gandi resource declared in stage code.
var gandiResourceRE = regexp.MustCompile(`resource\s+"(gandi_[a-z0-9_]+)"`)

// gandiWrites reads the stage code under repo and returns a problem for each line declaring a
// Gandi resource, plus one if it read no stage code.
func gandiWrites(repo string) []string {
	files, problems := readSources(repo, stageKind)
	for _, f := range files {
		for i, l := range strings.Split(f.text, "\n") {
			if m := gandiResourceRE.FindStringSubmatch(l); m != nil {
				problems = append(problems, fmt.Sprintf("%s:%d: %q writes to Gandi", f.path, i+1, m[1]))
			}
		}
	}
	return problems
}

// orgPolicyResourceRE is an organization policy resource declared in stage code: the
// google_org_policy_* resources and the older API's google_*_organization_policy;
// orgPolicyType the one allowed, which holds one rule (constraint) of one organization, folder
// or project.
var orgPolicyResourceRE = regexp.MustCompile(`resource\s+"(google_org_policy_[a-z0-9_]+|google_[a-z0-9_]*organization_policy)"`)

const orgPolicyType = "google_org_policy_policy"

// customConstraintType defines a rule of our own. It sets no policy: a google_org_policy_policy does.
const customConstraintType = "google_org_policy_custom_constraint"

// orgPolicyWrites reads the stage code under repo and returns a problem for each line declaring
// an organization policy resource other than one rule's policy or the definition of a rule of our
// own, plus one if it read no stage code.
func orgPolicyWrites(repo string) []string {
	files, problems := readSources(repo, stageKind)
	for _, f := range files {
		for i, l := range strings.Split(f.text, "\n") {
			if m := orgPolicyResourceRE.FindStringSubmatch(l); m != nil && m[1] != orgPolicyType && m[1] != customConstraintType {
				problems = append(problems, fmt.Sprintf("%s:%d: %q writes organization policies other than one rule per object (%s)", f.path, i+1, m[1], orgPolicyType))
			}
		}
	}
	return problems
}

// matching returns a problem for each line of f that re matches.
func matching(f sourceFile, re *regexp.Regexp, what string) []string {
	var problems []string
	for i, l := range strings.Split(f.text, "\n") {
		if m := re.FindString(l); m != "" {
			problems = append(problems, fmt.Sprintf("%s:%d: %q %s", f.path, i+1, m, what))
		}
	}
	return problems
}

// readSources reads the files of the given kinds under repo:
//   - Go file: every .go file under cmd/ and internal/, except _test.go files and
//     internal/testsupport/;
//   - workflow: .github/workflows/*.yaml;
//   - action file: every file under .github/actions/;
//   - stage .tf file: every .tf file under tofu/ (.terraform/ left out).
//
// It returns a problem for each kind it read no file of.
func readSources(repo string, kinds ...string) ([]sourceFile, []string) {
	var files []sourceFile
	var problems []string
	add := func(kind, path string) {
		data, err := os.ReadFile(path)
		if err != nil {
			problems = append(problems, fmt.Sprintf("read %s: %v", path, err))
			return
		}
		rel, _ := filepath.Rel(repo, path)
		files = append(files, sourceFile{path: filepath.ToSlash(rel), kind: kind, text: string(data)})
	}
	walk := func(dir string, take func(rel string, d fs.DirEntry) bool, kind string) {
		base := filepath.Join(repo, filepath.FromSlash(dir))
		if _, err := os.Stat(base); err != nil {
			return
		}
		err := filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			rel, _ := filepath.Rel(repo, path)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if d.Name() == ".terraform" || rel == "internal/testsupport" {
					return filepath.SkipDir
				}
				return nil
			}
			if take(rel, d) {
				add(kind, path)
			}
			return nil
		})
		if err != nil {
			problems = append(problems, fmt.Sprintf("read %s/: %v", dir, err))
		}
	}
	for _, kind := range kinds {
		before := len(files)
		switch kind {
		case goKind:
			goFile := func(rel string, d fs.DirEntry) bool {
				return strings.HasSuffix(d.Name(), ".go") && !strings.HasSuffix(d.Name(), "_test.go")
			}
			walk("cmd", goFile, kind)
			walk("internal", goFile, kind)
		case workflowKind:
			walk(".github/workflows", func(rel string, d fs.DirEntry) bool {
				return strings.HasSuffix(d.Name(), ".yaml") && filepath.ToSlash(filepath.Dir(rel)) == ".github/workflows"
			}, kind)
		case actionKind:
			walk(".github/actions", func(string, fs.DirEntry) bool { return true }, kind)
		case stageKind:
			walk("tofu", func(rel string, d fs.DirEntry) bool { return strings.HasSuffix(d.Name(), ".tf") }, kind)
		}
		if len(files) == before {
			problems = append(problems, fmt.Sprintf("read no %s: the check read nothing of that kind", kind))
		}
	}
	return files, problems
}

// copyRepo copies the parts of the repository the checks read (cmd/, internal/, .github/,
// tofu/) to a temporary directory and returns it.
func copyRepo(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	for _, dir := range []string{"cmd", "internal", ".github", "tofu"} {
		src := filepath.Join(root, dir)
		err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == ".terraform" {
				return filepath.SkipDir
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			target := filepath.Join(dst, rel)
			if d.IsDir() {
				return os.MkdirAll(target, 0o755)
			}
			if !d.Type().IsRegular() {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			return os.WriteFile(target, data, 0o644)
		})
		if err != nil {
			t.Fatalf("copy %s/: %v", dir, err)
		}
	}
	return dst
}

// plant appends text to repo/file (slash-separated), creating it and its directories.
func plant(t *testing.T, repo, file, text string) {
	t.Helper()
	path := filepath.Join(repo, filepath.FromSlash(file))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

// removeAll removes repo/dir (slash-separated) for each dir.
func removeAll(t *testing.T, repo string, dirs ...string) {
	t.Helper()
	for _, dir := range dirs {
		if err := os.RemoveAll(filepath.Join(repo, filepath.FromSlash(dir))); err != nil {
			t.Fatal(err)
		}
	}
}

// mentions reports whether any problem holds s.
func mentions(problems []string, s string) bool {
	for _, p := range problems {
		if strings.Contains(p, s) {
			return true
		}
	}
	return false
}

// Requirement: Only the image push writes whole objects to a registry
// (openspec/changes/signin-deploy/specs/object-writes/spec.md)

// Scenario: The image push is the only PUT
// (with a planted PUT outside the image push failing the check.)
func TestTheImagePushIsTheOnlyPUT(t *testing.T) {
	t.Parallel()
	push, problems := putRequests(root)
	for _, problem := range problems {
		t.Error(problem)
	}
	if len(push) != 2 {
		t.Errorf("the check found %d PUT requests of the image push (%q), want 2: a blob and a manifest by digest", len(push), push)
	}
	copied := copyRepo(t)
	plant(t, copied, "internal/planted/planted.go", "package planted\n\nimport \"net/http\"\n\nvar method = http.MethodPut\n")
	if _, problems := putRequests(copied); !mentions(problems, "internal/planted/planted.go") {
		t.Errorf("planted a PUT in internal/planted/planted.go; the check found %q, want a problem naming the file", problems)
	}
}

// putRequests reads the code under repo as githubPuts does and returns the image push's PUT
// requests, and a problem for every other PUT.
func putRequests(repo string) (push, problems []string) {
	files, problems := readSources(repo, goKind, workflowKind, actionKind)
	for _, f := range files {
		if f.kind == goKind && f.path == imagePushFile {
			push = append(push, matching(f, imagePutRE, "")...)
		}
	}
	return push, githubPuts(repo)
}

// imagePushFile is the sign-in image's push, and imagePutRE its two PUT requests: the upload
// of a blob to the address the registry gave, with ?digest= added, and the manifest by its
// digest.
const imagePushFile = "internal/signinimage/push.go"

var imagePutRE = regexp.MustCompile(`p\.do\(http\.MethodPut, (loc\.String\(\)|p\.base\+"/manifests/"\+d),`)

// githubAPIRE names the GitHub API.
var githubAPIRE = regexp.MustCompile(`(?i)api\.github\.com|GITHUB_API_URL`)
