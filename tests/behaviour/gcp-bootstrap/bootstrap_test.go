package gcpbootstrap_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// wantMinimal checks that tackler-bootstrap-ro and the plan environment hold exactly their
// minimal access in o.
func wantMinimal(t *testing.T, o org) {
	t.Helper()
	want := map[string][]string{
		ro: {
			objBucket + ": " + wantROBucket.String(),
			objKey(st0Key) + ": " + wantROKey.String(),
		},
		plan: {objROSA + ": " + wantPlanSA.String()},
	}
	for member, w := range want {
		got := o.of(member)
		if strings.Join(got, "\n") != strings.Join(sortedCopy(w), "\n") {
			t.Errorf("afterwards %s holds:\n  %s\nwant:\n  %s", member,
				strings.Join(got, "\n  "), strings.Join(sortedCopy(w), "\n  "))
		}
	}
}

func sortedCopy(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

// Requirement: The first stage's read-only identity ends with its stage access and no more.

// Scenario: An organization set up from main loses the read-only identity's extra access
func TestMainLosesReadOnlyExtraAccess(t *testing.T) {
	before := mainOrg()
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	for _, obj := range []string{objProject, objOrg, objBilling} {
		for _, g := range o[obj] {
			if g.member == ro {
				t.Errorf("afterwards tackler-bootstrap-ro still holds %s on %s", g.role, obj)
			}
		}
	}
	for _, g := range o[objBucket] {
		if g.member != ro {
			continue
		}
		if g.role == "roles/storage.objectCreator" || g.role == "roles/storage.objectUser" ||
			strings.Contains(g.expr, "default.tfstate") || strings.Contains(g.expr, "default.tflock") {
			t.Errorf("afterwards tackler-bootstrap-ro may still create the first state or use the lock: %s", g)
		}
	}
	if !o.holds(objBucket, wantROBucket) {
		t.Errorf("afterwards tackler-bootstrap-ro no longer reads the objects under 0-bootstrap/ (%s)", wantROBucket)
	}
	if !o.holds(objKey(st0Key), wantROKey) {
		t.Errorf("afterwards tackler-bootstrap-ro no longer encrypts and decrypts with %s", st0Key)
	}
	wantMinimal(t, o)
}

// Scenario: Missing stage access is given
func TestMissingStageAccessIsGiven(t *testing.T) {
	before := minimalOrg().withoutMember(ro)
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	if !o.holds(objBucket, wantROBucket) {
		t.Errorf("afterwards tackler-bootstrap-ro may not read the objects under 0-bootstrap/ and list object names (%s on %s)", wantROBucket, objBucket)
	}
	if !o.holds(objKey(st0Key), wantROKey) {
		t.Errorf("afterwards tackler-bootstrap-ro may not encrypt and decrypt with the key labelled tackler-role=state-0-bootstrap")
	}
	wantMinimal(t, o)
}

// Scenario: Any other grant naming the read-only identity is removed
func TestAnyOtherReadOnlyGrantIsRemoved(t *testing.T) {
	others := map[string]grant{
		objKey(appReadonly): {role: "roles/cloudkms.signer", member: ro},
		objGWrite:           {role: "roles/secretmanager.secretAccessor", member: ro},
		objRing:             {role: "roles/cloudkms.viewer", member: ro},
		objBucket:           prefixGrant("roles/storage.objectViewer", ro, "1-resman/"),
	}
	before := minimalOrg()
	for obj, g := range others {
		before = before.with(obj, g)
	}
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	for obj, g := range others {
		if o.holds(obj, g) {
			t.Errorf("afterwards tackler-bootstrap-ro still holds %s on %s", g, obj)
		}
	}
	wantMinimal(t, o)
}

// Scenario: Minimal access is left as it is
func TestMinimalAccessIsLeftAsItIs(t *testing.T) {
	res := runOn(t, minimalOrg(), run{})
	exitZero(t, res)
	noUnscripted(t, res)
	changesNothing(t, res)
	if lines := changeLines(res); len(lines) > 0 {
		t.Errorf("printed change lines for minimal access:\n%s", strings.Join(lines, "\n"))
	}
	mentions(t, res, "No changes")
}

// Requirement: The plan environment ends able to act as the first stage's read-only identity
// and holding nothing else.

// Scenario: Main's extra grants to the plan environment are removed
func TestMainPlanExtraGrantsRemoved(t *testing.T) {
	before := mainOrg()
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	for obj, gs := range planExtras {
		for _, g := range gs {
			if o.holds(obj, g) {
				t.Errorf("afterwards the plan environment still holds %s on %s", g.role, obj)
			}
		}
	}
	if !o.holds(objROSA, wantPlanSA) {
		t.Errorf("afterwards the plan environment may no longer act as tackler-bootstrap-ro")
	}
	wantMinimal(t, o)
}

// Scenario: The plan environment is let act as the first stage's read-only identity
func TestPlanIsLetActAsReadOnly(t *testing.T) {
	before := minimalOrg().without(objROSA, wantPlanSA)
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	if !o.holds(objROSA, wantPlanSA) {
		t.Errorf("afterwards the plan environment may not act as tackler-bootstrap-ro (%s on %s)", wantPlanSA, objROSA)
	}
	wantMinimal(t, o)
}

// Requirement: The bootstrap program leaves other access alone.

// Scenario: Other identities and principals keep their grants
func TestOtherPrincipalsKeepTheirGrants(t *testing.T) {
	before := mainOrg()
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	sameExcept(t, before, o, ro, plan)
	// The plan environment's right to act as the other two read-only identities: the program
	// changes no other service account's policy (after() fails on any object outside the
	// fixture); check by name too.
	for _, c := range changingCalls(res) {
		for _, other := range []string{"resman", "workloads"} {
			for _, mode := range []string{"ro", "rw"} {
				if strings.Contains(c.Line(), "service-accounts") && strings.Contains(c.Line(), saEmail(other+"-"+mode)) {
					t.Errorf("changed the policy of %s: %s", saEmail(other+"-"+mode), c.Line())
				}
			}
		}
	}
}

// Scenario: The plan environment of another repository is not touched
func TestOtherRepositoryPlanIsNotTouched(t *testing.T) {
	other := grant{role: "roles/cloudkms.viewer", member: otherPlan}
	before := mainOrg().with(objRing, other)
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	if !o.holds(objRing, other) {
		t.Errorf("the plan environment of example/other no longer lists the key ring")
	}
	for _, c := range changingCalls(res) {
		if strings.Contains(c.Line(), "example/other") {
			t.Errorf("a change names example/other: %s", c.Line())
		}
	}
	sameExcept(t, before, o, ro, plan)
}

// Requirement: The preview shows the changes and makes none.

// Scenario: The preview lists the removals
func TestPreviewListsRemovals(t *testing.T) {
	res := runOn(t, mainOrg(), run{preview: true})
	exitZero(t, res)
	changesNothing(t, res)
	noUnscripted(t, res)
	wantChangeLines(t, res, removalsOf(roExtras, planExtras))
	// Among them, the ones the scenario names.
	named := []change{
		{obj: objProject, g: grant{role: "roles/viewer", member: ro}},
		{obj: objOrg, g: grant{role: "roles/browser", member: ro}},
		{obj: objBilling, g: grant{role: "roles/billing.viewer", member: ro}},
		{obj: objRing, g: grant{role: "roles/cloudkms.viewer", member: plan}},
		{obj: objKey(appReadonly), g: grant{role: "roles/cloudkms.signer", member: plan}},
		{obj: objGRead, g: grant{role: "roles/secretmanager.secretAccessor", member: plan}},
	}
	named = append(named, removalsOf(map[string][]grant{objBucket: roExtras[objBucket]})...)
	for _, n := range named {
		found := false
		for _, l := range changeLines(res) {
			found = found || lineFor(l, false, n.obj, n.g)
		}
		if !found {
			t.Errorf("the preview doesn't list the removal of %s on %s", n.g, n.obj)
		}
	}
	mentions(t, res, fmt.Sprintf("%d changes to make", extraCount()))
}

// Scenario: The preview lists the additions
func TestPreviewListsAdditions(t *testing.T) {
	res := runOn(t, minimalOrg().withoutMember(ro), run{preview: true})
	exitZero(t, res)
	changesNothing(t, res)
	noUnscripted(t, res)
	wantChangeLines(t, res, []change{
		{add: true, obj: objBucket, g: wantROBucket},
		{add: true, obj: objKey(st0Key), g: wantROKey},
	})
	mentions(t, res, "2 changes to make")
}

// Scenario: The preview of minimal access shows no changes
func TestPreviewOfMinimalShowsNoChanges(t *testing.T) {
	res := runOn(t, minimalOrg(), run{preview: true})
	exitZero(t, res)
	changesNothing(t, res)
	noUnscripted(t, res)
	if lines := changeLines(res); len(lines) > 0 {
		t.Errorf("the preview of minimal access printed change lines:\n%s", strings.Join(lines, "\n"))
	}
	mentions(t, res, "No changes")
}

// Scenario: A run prints what the preview showed
func TestRunPrintsWhatPreviewShowed(t *testing.T) {
	preview := runOn(t, mainOrg(), run{preview: true})
	exitZero(t, preview)
	res := runOn(t, mainOrg(), run{})
	exitZero(t, res)
	noUnscripted(t, res)
	p, r := changeLines(preview), changeLines(res)
	if strings.Join(p, "\n") != strings.Join(r, "\n") {
		t.Errorf("the run's change lines differ from the preview's\npreview:\n%s\nrun:\n%s",
			strings.Join(p, "\n"), strings.Join(r, "\n"))
	}
	if len(r) != extraCount() {
		t.Errorf("the run printed %d change lines, want %d", len(r), extraCount())
	}
	if got := len(changingCalls(res)); got != len(r) {
		t.Errorf("the run made %d changes but printed %d change lines", got, len(r))
	}
	want := fmt.Sprintf("%d changes made", len(r))
	if !strings.Contains(lastLine(res), want) {
		t.Errorf("the run ends with %q, want it to say %q\noutput:\n%s", lastLine(res), want, output(res))
	}
}

// Requirement: The bootstrap program stops rather than guess.

// Scenario: A missing setting stops it before any call
func TestMissingSettingStopsBeforeAnyCall(t *testing.T) {
	for _, missing := range [][]string{{"PROJECT"}, {"ORG"}, {"BILLING"}, {"PROJECT", "ORG", "BILLING"}} {
		t.Run(strings.Join(missing, "+"), func(t *testing.T) {
			res := runOn(t, mainOrg(), run{unset: missing})
			exitNonZero(t, res)
			for _, c := range res.Calls {
				t.Errorf("a program was run: %s", c.Line())
			}
			mentions(t, res, missing...)
			for _, name := range []string{"PROJECT", "ORG", "BILLING"} {
				isMissing := false
				for _, m := range missing {
					isMissing = isMissing || m == name
				}
				if !isMissing && strings.Contains(output(res), name+" (") {
					t.Errorf("the message names %s, which is set:\n%s", name, output(res))
				}
			}
		})
	}
}

// Scenario: A kept object that can't be found stops it
func TestMissingKeptObjectStops(t *testing.T) {
	var withoutSt0 []struct{ name, role string }
	for _, k := range keys {
		if k.role != "state-0-bootstrap" {
			withoutSt0 = append(withoutSt0, k)
		}
	}
	notFound := fakecli.Answer{
		Stderr: "ERROR: (gcloud.iam.service-accounts.get-iam-policy) NOT_FOUND: Service account projects/" + seed +
			"/serviceAccounts/" + saEmail("bootstrap-ro") + " does not exist.\n",
		Exit: 1,
	}
	cases := []struct {
		name  string
		first []fakecli.Rule
		names string
	}{
		{"the key ring", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{}, "gcloud", "kms", "keyrings", "list")}, "key ring"},
		{"the state-0 key", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: keysJSON(withoutSt0)}, "gcloud", "kms", "keys", "list")}, "state-0-bootstrap"},
		{"the state bucket", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{}, "gcloud", "storage", "buckets", "list")}, "bucket"},
		{"tackler-bootstrap-ro", []fakecli.Rule{fakecli.Prefix(notFound, "gcloud", readsOf()[objROSA]...)}, "tackler-bootstrap-ro"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := runOn(t, mainOrg(), run{first: c.first})
			exitNonZero(t, res)
			mentions(t, res, c.names)
			changesNothing(t, res)
			noUnscripted(t, res)
		})
	}
}

// Scenario: A kept object found twice stops it
func TestKeptObjectFoundTwiceStops(t *testing.T) {
	second := "t49-tackler-state-bbbbbb"
	res := runOn(t, mainOrg(), run{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stdout: bucket + "\n" + second + "\n"}, "gcloud", "storage", "buckets", "list"),
	}})
	exitNonZero(t, res)
	mentions(t, res, bucket, second)
	changesNothing(t, res)
	noUnscripted(t, res)
}

// Scenario: A failed read stops it before any change
func TestFailedReadStopsBeforeAnyChange(t *testing.T) {
	cause := "PERMISSION_DENIED: The caller does not have permission (organization read refused)"
	res := runOn(t, mainOrg(), run{first: []fakecli.Rule{
		fakecli.Prefix(fakecli.Answer{Stderr: "ERROR: (gcloud.organizations.get-iam-policy) " + cause + "\n", Exit: 1},
			"gcloud", readsOf()[objOrg]...),
	}})
	exitNonZero(t, res)
	mentions(t, res, cause)
	changesNothing(t, res)
	noUnscripted(t, res)
}

// Scenario: A failed change stops it
func TestFailedChangeStops(t *testing.T) {
	failing := fakecli.Prefix(fakecli.Answer{
		Stderr: "ERROR: (gcloud.projects.remove-iam-policy-binding) PERMISSION_DENIED: removal refused\n",
		Exit:   1,
	}, "gcloud", "projects", "remove-iam-policy-binding")
	res := runOn(t, mainOrg(), run{first: []fakecli.Rule{failing}})
	exitNonZero(t, res)
	noUnscripted(t, res)
	calls := changingCalls(res)
	failed := -1
	for i, c := range calls {
		if failing.Matches(c.Program, c.Args, c.Dir) {
			failed = i
			break
		}
	}
	if failed < 0 {
		t.Fatalf("no removal on the seed project was tried; changing calls:\n%s", lines(calls))
	}
	if failed != len(calls)-1 {
		t.Errorf("changes were made after the failed one:\n%s", lines(calls[failed+1:]))
	}
	role, _ := flag(calls[failed].Args, "role")
	member, _ := flag(calls[failed].Args, "member")
	mentions(t, res, role, member)
}

func lines(calls []fakecli.Call) string {
	var out []string
	for _, c := range calls {
		out = append(out, "  "+c.Line())
	}
	return strings.Join(out, "\n")
}

// Requirement: The bootstrap program is tested without Google Cloud.

// Scenario: The bootstrap tests run without credentials
func TestBootstrapTestsRunWithoutCredentials(t *testing.T) {
	before := mainOrg()
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	after(t, before, res)
	for _, c := range res.Calls {
		if c.Program != "gcloud" {
			t.Errorf("ran %s, not the fake gcloud: %s", c.Program, c.Line())
		}
		for _, kv := range c.Env {
			k, _, _ := strings.Cut(kv, "=")
			if strings.HasPrefix(k, "GOOGLE_") || (strings.HasPrefix(k, "CLOUDSDK_") && k != "CLOUDSDK_CORE_PROJECT") {
				t.Errorf("a gcloud call got %s in its environment: %s", k, c.Line())
			}
		}
	}
}
