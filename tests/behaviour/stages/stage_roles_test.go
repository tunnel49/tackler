// Behaviour tests for stage-access's requirement "Stage 2-project-factory's read-write identity
// holds a role for everything its code makes" (openspec/specs/stage-access/spec.md). The stage
// tests plan against a stand-in Google that allows everything, so a missing role shows only at
// Apply (Apply 50494261166: iam.workloadIdentityPools.create denied in Loom's project). This
// check reads the stage's resource types and the configured roles as text instead.
package stages_test

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// grantPlace is where a configured role is held: the folder units (inherited by every unit
// project) or the billing account.
type grantPlace string

const (
	unitsFolder    grantPlace = "folders/units/.config.yaml"
	billingAccount grantPlace = "billing-accounts/default.yaml"
)

type neededRole struct {
	role  string
	place grantPlace
}

// projectFactoryNeeds is, for each resource type stage 2-project-factory may declare, the roles
// Google documents for making it. A type that reads and writes nothing live needs
// none. Being the creator (and so owner) of a project counts for nothing here.
var projectFactoryNeeds = map[string][]neededRole{
	"random_string":                              nil,
	"google_project":                             {{"roles/resourcemanager.projectCreator", unitsFolder}, {"roles/billing.user", billingAccount}},
	"google_project_service":                     {{"roles/serviceusage.serviceUsageAdmin", unitsFolder}},
	"google_kms_key_ring":                        {{"roles/cloudkms.admin", unitsFolder}},
	"google_kms_crypto_key":                      {{"roles/cloudkms.admin", unitsFolder}},
	"google_kms_crypto_key_iam_member":           {{"roles/cloudkms.admin", unitsFolder}},
	"google_iam_workload_identity_pool":          {{"roles/iam.workloadIdentityPoolAdmin", unitsFolder}},
	"google_iam_workload_identity_pool_provider": {{"roles/iam.workloadIdentityPoolAdmin", unitsFolder}},
	"google_secret_manager_secret":               {{"roles/secretmanager.admin", unitsFolder}},
	"google_secret_manager_secret_iam_member":    {{"roles/secretmanager.admin", unitsFolder}},
}

// Scenario: Every resource type of stage 2-project-factory has its role
func TestEveryResourceTypeOfStage2ProjectFactoryHasItsRole(t *testing.T) {
	t.Parallel()
	for _, p := range missingRoles(resourceTypes(t, "2-project-factory"), configuredRoles(t, "iac-pf-rw"), projectFactoryNeeds) {
		t.Error(p)
	}
}

// Scenario: A resource type without a known role
func TestAResourceTypeWithoutAKnownRole(t *testing.T) {
	t.Parallel()
	problems := missingRoles([]string{"google_example_thing"}, map[grantPlace][]string{}, projectFactoryNeeds)
	if len(problems) != 1 || !strings.Contains(problems[0], "google_example_thing") {
		t.Errorf("want one problem naming google_example_thing, got %q", problems)
	}
}

// missingRoles lists, for each type, a problem when the table doesn't know it or a role it needs
// isn't held where the table says.
func missingRoles(types []string, held map[grantPlace][]string, needs map[string][]neededRole) []string {
	var problems []string
	for _, typ := range types {
		roles, known := needs[typ]
		if !known {
			problems = append(problems, "resource type "+typ+": no known role for making it; add it to projectFactoryNeeds with the role Google documents")
			continue
		}
		for _, r := range roles {
			if !slices.Contains(held[r.place], r.role) {
				problems = append(problems, "resource type "+typ+": iac-pf-rw doesn't hold "+r.role+" in config/gcp/org-setup/"+string(r.place))
			}
		}
	}
	return problems
}

// resourceTypes is every resource type tofu/<stage>/ declares, its modules included.
func resourceTypes(t *testing.T, stage string) []string {
	t.Helper()
	var types []string
	for _, b := range blocks(readStage(t, stage)) {
		if b.kind == "resource" && !slices.Contains(types, b.typ) {
			types = append(types, b.typ)
		}
	}
	slices.Sort(types)
	if len(types) == 0 {
		t.Fatalf("read no resource type in tofu/%s/", stage)
	}
	return types
}

// configuredRoles reads, from each place's file under config/gcp/org-setup/, the roles listed
// under stages: <identity>: (a two-space key, its roles as four-space "- " items).
func configuredRoles(t *testing.T, identity string) map[grantPlace][]string {
	t.Helper()
	held := map[grantPlace][]string{}
	for _, place := range []grantPlace{unitsFolder, billingAccount} {
		f, err := os.Open(filepath.Join(root, "config", "gcp", "org-setup", string(place)))
		if err != nil {
			t.Fatal(err)
		}
		inStages, inIdentity := false, false
		s := bufio.NewScanner(f)
		for s.Scan() {
			line, _, _ := strings.Cut(s.Text(), "#")
			line = strings.TrimRight(line, " ")
			switch {
			case line == "":
			case !strings.HasPrefix(line, " "):
				inStages, inIdentity = line == "stages:", false
			case inStages && strings.HasPrefix(line, "  ") && !strings.HasPrefix(line, "   "):
				inIdentity = strings.TrimSpace(line) == identity+":"
			case inIdentity && strings.HasPrefix(strings.TrimSpace(line), "- "):
				held[place] = append(held[place], strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "- ")))
			}
		}
		f.Close()
		if err := s.Err(); err != nil {
			t.Fatal(err)
		}
	}
	if len(held[unitsFolder]) == 0 {
		t.Fatalf("read no role of %s in config/gcp/org-setup/%s", identity, unitsFolder)
	}
	return held
}
