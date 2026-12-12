// Behaviour tests for stage 2's DNS at Gandi, one per scenario of the dns-records spec
// (openspec/changes/stage-2-dns-records/specs/dns-records/spec.md). Each runs the scenario's
// .tftest.hcl in tests/behaviour/stages/2-workloads/ with stand-in providers, as stages_test.go
// describes.
package stages_test

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/githubapi"
)

// Requirement: Stage 2 makes each listed record set

// Scenario: A record set without a lifetime gets an hour
func TestARecordSetWithoutALifetimeGetsAnHour(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A record set without a lifetime gets an hour",
		stage: "2-workloads",
		file:  "default-lifetime.tftest.hcl",
		dns:   "test-zones.dns.yaml",
	})
}

// Scenario: Main's configuration manages no zone
// (The plan succeeds, and the one object it adds is the repository's label: no record set, no
// marker.)
func TestMainsConfigurationManagesNoZone(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "Main's configuration manages no zone",
		stage:   "2-workloads",
		file:    "main-dns-no-zone.tftest.hcl",
		planRun: "mains_configuration_manages_no_zone",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be created`,
			"Plan: 1 to add, 0 to change, 0 to destroy.",
		},
	})
}

// recordSet matches a record set's creation in a plan as `tofu test -verbose` prints it
// (whitespace runs made one space): an object of the dns module, its attributes listed by name,
// with the given lifetime (any, when 0), exactly the values in order (each printed as a quoted
// string after the plan's +; a set's elements are sorted) and zone.
func recordSet(zone, name, typ string, ttl int, values ...string) string {
	quoted := ""
	for _, v := range values {
		quoted += `\+ ` + regexp.QuoteMeta(`"`+strings.ReplaceAll(v, `"`, `\"`)+`"`) + `, `
	}
	lifetime := `\d+`
	if ttl != 0 {
		lifetime = strconv.Itoa(ttl)
	}
	return `# module\.dns\.\S*gandi_livedns_record\S* will be created [^#]*? name = "` + regexp.QuoteMeta(name) +
		`" [^#]*? ttl = ` + lifetime + ` [^#]*? type = "` + regexp.QuoteMeta(typ) +
		`" [^#]*? values = \[ ` + quoted + `\] [^#]*? zone = "` + regexp.QuoteMeta(zone) + `"`
}

// Scenario: Each listed record set is planned
// (The plan adds the repository's smoke label and five record sets, and changes and destroys
// nothing: so no other record set, and nothing deleted or replaced. The two markers are told
// apart by their zone. `@` TXT's lifetime is left to "A record set without a lifetime gets an
// hour".)
func TestEachListedRecordSetIsPlanned(t *testing.T) {
	t.Parallel()
	const marker = `"managed-by=tackler repo=tunnel49/tackler"`
	runScenario(t, scenario{
		name:    "Each listed record set is planned",
		stage:   "2-workloads",
		file:    "record-sets-planned.tftest.hcl",
		dns:     "test-zones.dns.yaml",
		planRun: "each_listed_record_set_is_planned",
		want: []string{
			`# module.labels.github_label.this["tackler/tackler:smoke"] will be created`,
			"Plan: 6 to add, 0 to change, 0 to destroy.",
		},
		wantRE: []string{
			recordSet("example.net", "www", "A", 300, "192.0.2.10", "192.0.2.11"),
			recordSet("example.net", "@", "TXT", 0, `"v=spf1 -all"`),
			recordSet("example.org", "www", "CNAME", 600, "www.example.net."),
			recordSet("example.net", "_tackler", "TXT", 3600, marker),
			recordSet("example.org", "_tackler", "TXT", 3600, marker),
		},
	})
}

// Requirement: A changed record set is corrected in place

// Scenario: A new value updates the record set in place
// (Stage 2 reads its zones with file(), so the scenario file's helper module set-dns/ writes the
// stage copy's dns.yaml between the apply and the plan; see new-value.tftest.hcl. The plan is
// read as `tofu test -verbose` prints it: an update in place of www A in example.net whose
// values gain 192.0.2.12 and keep the other two, and nothing else.)
func TestANewValueUpdatesTheRecordSetInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A new value updates the record set in place",
		stage:   "2-workloads",
		file:    "new-value.tftest.hcl",
		dns:     "test-zones.dns.yaml",
		planRun: "plan_with_the_new_value",
		want: []string{
			`# module.dns.gandi_livedns_record.this["example.net/www/A"] will be updated in-place`,
			"Plan: 0 to add, 1 to change, 0 to destroy.",
		},
		wantRE: []string{
			`~ values = \[ \+ "192\.0\.2\.12", # \(2 unchanged elements hidden\) \]`,
		},
	})
}

// Scenario: A new lifetime updates the record set in place
// (As "A new value updates the record set in place": set-dns/ writes the stage copy's dns.yaml
// with www CNAME in example.org given lifetime 1800 between the apply and the plan; see
// new-lifetime.tftest.hcl. The plan updates that record set in place, its lifetime the one
// attribute that changes, and nothing else.)
func TestANewLifetimeUpdatesTheRecordSetInPlace(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A new lifetime updates the record set in place",
		stage:   "2-workloads",
		file:    "new-lifetime.tftest.hcl",
		dns:     "test-zones.dns.yaml",
		planRun: "plan_with_the_new_lifetime",
		want:    []string{"Plan: 0 to add, 1 to change, 0 to destroy."},
		wantRE: []string{
			`# module\.dns\.gandi_livedns_record\.this\["example\.org/www/CNAME"\] will be updated in-place ~ resource "gandi_livedns_record" "this" \{ [^~{}]*~ ttl = 600 -> 1800 [^~{}]*\}`,
		},
	})
}

// Requirement: Only a record set stage 2 made and that left the configuration is deleted

// Scenario: A record set taken out is deleted, the others kept
// (As "A new value updates the record set in place": set-dns/ writes the stage copy's dns.yaml
// without example.net's `@` TXT between the apply and the plan; see
// dns-record-set-taken-out.tftest.hcl. The plan is read as `tofu test -verbose` prints it: the
// dns module's object for `@` TXT in example.net is destroyed, its attributes listed by name,
// and nothing is added or changed.)
func TestARecordSetTakenOutIsDeletedTheOthersKept(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A record set taken out is deleted, the others kept",
		stage:   "2-workloads",
		file:    "dns-record-set-taken-out.tftest.hcl",
		dns:     "test-zones.dns.yaml",
		planRun: "plan_without_the_spf_record_set",
		want:    []string{"Plan: 0 to add, 0 to change, 1 to destroy."},
		wantRE: []string{
			destroyedRecordSet("example.net", "@", "TXT"),
		},
	})
}

// Scenario: A zone taken out loses what stage 2 made in it
// (As "A record set taken out is deleted, the others kept": set-dns/ writes the stage copy's
// dns.yaml without zone example.org between the apply and the plan; see
// zone-taken-out.tftest.hcl. The plan destroys www CNAME and the marker in example.org, and adds
// and changes nothing.)
func TestAZoneTakenOutLosesWhatStage2MadeInIt(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:    "A zone taken out loses what stage 2 made in it",
		stage:   "2-workloads",
		file:    "zone-taken-out.tftest.hcl",
		dns:     "test-zones.dns.yaml",
		planRun: "plan_without_example_org",
		want:    []string{"Plan: 0 to add, 0 to change, 2 to destroy."},
		wantRE: []string{
			destroyedRecordSet("example.org", "www", "CNAME"),
			destroyedRecordSet("example.org", "_tackler", "TXT"),
		},
	})
}

// destroyedRecordSet matches a record set's deletion in a plan as `tofu test -verbose` prints it
// (whitespace runs made one space): an object of the dns module, its attributes listed by name.
func destroyedRecordSet(zone, name, typ string) string {
	return `# module\.dns\.\S*gandi_livedns_record\S* will be destroyed [^}]*? name = "` + regexp.QuoteMeta(name) +
		`" -> null [^}]*? type = "` + regexp.QuoteMeta(typ) + `" -> null [^}]*? zone = "` + regexp.QuoteMeta(zone) + `" -> null`
}

// Requirement: Each managed zone carries the marker

// Scenario: Each listed zone gets the marker
func TestEachListedZoneGetsTheMarker(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "Each listed zone gets the marker",
		stage: "2-workloads",
		file:  "zone-markers.tftest.hcl",
		dns:   "test-zones.dns.yaml",
	})
}

// Scenario: A zone listed with no record set still gets the marker
func TestAZoneListedWithNoRecordSetStillGetsTheMarker(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A zone listed with no record set still gets the marker",
		stage: "2-workloads",
		file:  "bare-zone-marker.tftest.hcl",
		dns:   "bare-zone.dns.yaml",
	})
}

// Scenario: A zone written with nothing after it is a zone with no record set
func TestAZoneWrittenWithNothingAfterItIsAZoneWithNoRecordSet(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:  "A zone written with nothing after it is a zone with no record set",
		stage: "2-workloads",
		file:  "null-zone-marker.tftest.hcl",
		dns:   "null-zone.dns.yaml",
	})
}

// Requirement: A record set listed twice is refused

// Scenario: The same name and type twice is refused
// (The plan fails, so nothing is planned; its error names the zone, the name and the type, in
// that order. Not `[^!]*` between them, as the unit-projects refusals have: an error may quote
// code holding `!=`.)
func TestTheSameNameAndTypeTwiceIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "The same name and type twice is refused",
		stage:      "2-workloads",
		file:       "same-name-and-type-twice.tftest.hcl",
		dns:        "twice.dns.yaml",
		failingRun: "plan_with_www_a_twice",
		wantRE:     []string{`Error: .*?\bexample\.net\b.*?\bwww\b.*?\bA\b`},
	})
}

// Scenario: An entry for the marker is refused
// (As "The same name and type twice is refused": the plan fails, naming the zone, the name and
// the type.)
func TestAnEntryForTheMarkerIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "An entry for the marker is refused",
		stage:      "2-workloads",
		file:       "marker-entry.tftest.hcl",
		dns:        "marker-entry.dns.yaml",
		failingRun: "plan_with_an_entry_for_the_marker",
		wantRE:     []string{`Error: .*?\bexample\.org\b.*?\b_tackler\b.*?\bTXT\b`},
	})
}

// Scenario: The same name and type in another letter case is refused
// (As "The same name and type twice is refused", in any letter case: DNS compares names and
// types case-insensitively.)
func TestTheSameNameAndTypeInAnotherLetterCaseIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "The same name and type in another letter case is refused",
		stage:      "2-workloads",
		file:       "same-name-and-type-other-case.tftest.hcl",
		dns:        "twice-other-case.dns.yaml",
		failingRun: "plan_with_www_a_twice_in_another_case",
		wantRE:     []string{`(?i)Error: .*?\bexample\.net\b.*?\bwww\b.*?\bA\b`},
	})
}

// Scenario: An entry for the marker in another letter case is refused
// (As "An entry for the marker is refused", in any letter case.)
func TestAnEntryForTheMarkerInAnotherLetterCaseIsRefused(t *testing.T) {
	t.Parallel()
	runScenario(t, scenario{
		name:       "An entry for the marker in another letter case is refused",
		stage:      "2-workloads",
		file:       "marker-entry-other-case.tftest.hcl",
		dns:        "marker-entry-other-case.dns.yaml",
		failingRun: "plan_with_an_entry_for_the_marker_in_another_case",
		wantRE:     []string{`(?i)Error: .*?\bexample\.org\b.*?\b_tackler\b.*?\bTXT\b`},
	})
}

// Requirement: The Gandi provider is pinned

// Scenario: The provider's version is exact and locked
func TestTheProvidersVersionIsExactAndLocked(t *testing.T) {
	t.Parallel()
	// THEN the code requires go-gandi/gandi with the version constraint 2.3.0 and nothing looser.
	var required []string
	for _, f := range readStage(t, "2-workloads") {
		code := strings.Join(f.lines, "\n")
		for _, m := range providerRequirement.FindAllStringSubmatch(code, -1) {
			if attr(m[1], "source") != `"go-gandi/gandi"` {
				continue
			}
			// A module may leave the version to the stage (no constraint); any constraint given
			// is exactly 2.3.0, and the stage's own requirement must give it.
			got := strings.TrimSpace(strings.SplitN(attr(m[1], "version"), "#", 2)[0])
			if got == "" && strings.Contains(f.path, "/modules/") {
				continue
			}
			required = append(required, f.path)
			if got != `"2.3.0"` {
				t.Errorf("%s requires go-gandi/gandi with the version constraint %s, want exactly \"2.3.0\"", f.path, got)
			}
		}
	}
	if len(required) == 0 {
		t.Fatal("tofu/2-workloads/ does not require go-gandi/gandi with a version")
	}

	// AND its dependency lock names registry.opentofu.org/go-gandi/gandi at 2.3.0, with at least
	// one hash.
	lock, err := os.ReadFile(filepath.Join(stageDir(t, "2-workloads"), ".terraform.lock.hcl"))
	if err != nil {
		t.Fatalf("tofu/2-workloads/ has no dependency lock: %v", err)
	}
	m := regexp.MustCompile(`(?s)provider "registry\.opentofu\.org/go-gandi/gandi" \{(.*?)\n\}`).FindSubmatch(lock)
	if m == nil {
		t.Fatalf("the dependency lock does not name registry.opentofu.org/go-gandi/gandi:\n%s", lock)
	}
	if got := attr(string(m[1]), "version"); got != `"2.3.0"` {
		t.Errorf("the dependency lock names go-gandi/gandi at version %s, want \"2.3.0\"", got)
	}
	if !regexp.MustCompile(`"(h1|zh):[^"]+"`).Match(m[1]) {
		t.Errorf("the dependency lock holds no hash for go-gandi/gandi:\n%s", m[0])
	}
}

// providerRequirement is one entry of a required_providers block: its body.
var providerRequirement = regexp.MustCompile(`(?m)^\s*[a-z][a-z0-9_-]*\s*=\s*\{([^{}]*)\}`)

// Requirement: Stage 2 is planned without Gandi

// Scenario: Stage 2 is planned with the Gandi provider and no network
func TestStage2IsPlannedWithTheGandiProviderAndNoNetwork(t *testing.T) {
	t.Parallel()
	// The pinned Gandi provider and Tackler's provider built from this repository, from the
	// harness's mirror or the registry (newLiveStage initialises the copy), a stand-in Google
	// handing on weave, on an empty local state, the test zones as config/gandi/dns.yaml, the
	// proxies at a closed port (Gandi's API is reached only through them) and GITHUB_API_URL
	// naming the fake, which serves no repository: any request to it would be recorded.
	api := githubapi.New(t)
	s := newLiveStage(t, "2-workloads", api, handedOnWeave)
	s.plant("2-workloads", "test-zones.dns.yaml", "config/gandi/dns.yaml")
	s.must(append([]string{"plan", "-refresh=false", "-input=false", "-out=plan"}, stage2Inputs...)...)

	// THEN the plan proposes creating exactly the five record sets of "Each listed record set
	// is planned" (and the repository's smoke label, which labels.yaml holds), nothing else.
	const marker = `"managed-by=tackler repo=tunnel49/tackler"`
	type recordSet struct {
		zone, name, typ string
		ttl             float64 // 0: any lifetime
		values          []string
	}
	want := []recordSet{
		{"example.net", "www", "A", 300, []string{"192.0.2.10", "192.0.2.11"}},
		{"example.net", "@", "TXT", 0, []string{`"v=spf1 -all"`}},
		{"example.org", "www", "CNAME", 600, []string{"www.example.net."}},
		{"example.net", "_tackler", "TXT", 3600, []string{marker}},
		{"example.org", "_tackler", "TXT", 3600, []string{marker}},
	}
	const smoke = `module.labels.github_label.this["tackler/tackler:smoke"]`
	var got []recordSet
	for _, c := range s.changes("plan") {
		created := slices.Equal(c.Change.Actions, []string{"create"})
		switch {
		case c.Address == smoke && created:
		case strings.HasPrefix(c.Address, "module.dns.") && created:
			a := c.Change.After
			r := recordSet{zone: fmt.Sprint(a["zone"]), name: fmt.Sprint(a["name"]), typ: fmt.Sprint(a["type"])}
			r.ttl, _ = a["ttl"].(float64)
			vals, _ := a["values"].([]any)
			for _, v := range vals {
				r.values = append(r.values, fmt.Sprint(v))
			}
			got = append(got, r)
		default:
			t.Errorf("the plan proposes %v for %s, want only the five record sets (and tackler:smoke) created", c.Change.Actions, c.Address)
		}
	}
	for _, w := range want {
		i := slices.IndexFunc(got, func(g recordSet) bool {
			return g.zone == w.zone && g.name == w.name && g.typ == w.typ &&
				(w.ttl == 0 || g.ttl == w.ttl) && slices.Equal(g.values, w.values)
		})
		if i < 0 {
			t.Errorf("the plan does not create %s %s in %s with lifetime %v and values %q: it creates %+v", w.name, w.typ, w.zone, w.ttl, w.values, got)
			continue
		}
		got = slices.Delete(got, i, i+1)
	}
	for _, g := range got {
		t.Errorf("the plan creates %s %s in %s, which is not one of the five record sets", g.name, g.typ, g.zone)
	}
	if reqs := api.Requests(); len(reqs) != 0 {
		t.Errorf("the fake GitHub API received %d requests, want none: %+v", len(reqs), reqs)
	}
}

// Requirement: The configuration says what may be listed

// Scenario: The configuration warns about existing records
func TestTheConfigurationWarnsAboutExistingRecords(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile(filepath.Join(root, "config", "gandi", "dns.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	// Its comment lines, as one lower-case text with whitespace runs made one space.
	var comment []string
	for _, line := range strings.Split(string(data), "\n") {
		if c, ok := strings.CutPrefix(strings.TrimSpace(line), "#"); ok {
			comment = append(comment, c)
		}
	}
	text := strings.ToLower(strings.Join(strings.Fields(strings.Join(comment, " ")), " "))
	for _, says := range []struct{ what, pattern string }{
		{"that one entry holds all values of a name and type", `one entry holds all (the )?values of (its|a|that) name and type`},
		{"that listing only a new value removes the others", `listing only (a|the) new value (would remove|removes) the others`},
		{"not to list a name that already has records at Gandi", `(do not|don't|never) list a name that already has records at gandi`},
		{"that those records would be replaced", `already has records at gandi[^.]*replace`},
	} {
		if !regexp.MustCompile(says.pattern).MatchString(text) {
			t.Errorf("config/gandi/dns.yaml does not say %s (/%s/ in its comment: %q)", says.what, says.pattern, text)
		}
	}
}
