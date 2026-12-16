package gcpbootstrap_test

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

// wantMinimal checks that the three read-only identities and the plan environment hold
// exactly their minimal access in o.
func wantMinimal(t *testing.T, o org) {
	t.Helper()
	for _, member := range managed {
		got, want := o.of(member), wantedOf(member)
		if strings.Join(got, "\n") != strings.Join(want, "\n") {
			t.Errorf("afterwards %s holds:\n  %s\nwant:\n  %s", member,
				strings.Join(got, "\n  "), strings.Join(want, "\n  "))
		}
	}
}

func sortedCopy(s []string) []string {
	c := append([]string(nil), s...)
	sort.Strings(c)
	return c
}

// mayList reports whether g lets its member list the bucket's object names: an unconditional
// grant on the bucket, or a condition with the bucket-level clause.
func mayList(g grant) bool {
	return g.expr == "" || strings.Contains(g.expr, bucketClause)
}

// listsOnlyThroughOwnRead checks that a read-only identity may list the state bucket's object
// names in o only through its read of its own prefix, as stage 0 gives it.
func listsOnlyThroughOwnRead(t *testing.T, o org) {
	t.Helper()
	for _, s := range stages {
		for _, g := range o[objBucket] {
			if g.member == sa(s.name+"-ro") && mayList(g) && g != wantROBucket(s.name) {
				t.Errorf("afterwards tackler-%s-ro may still list the state bucket's object names through %s", s.name, g)
			}
		}
	}
}

// stageAccess checks that each read-only identity reads its own prefix and uses its own state
// key in o, that tackler-resman-ro reads outputs/0-bootstrap.json and that tackler-workloads-ro
// reads outputs/.
func stageAccess(t *testing.T, o org) {
	t.Helper()
	for _, s := range stages {
		if !o.holds(objBucket, wantROBucket(s.name)) {
			t.Errorf("afterwards tackler-%s-ro may not read the objects under %s/ (%s)", s.name, s.prefix, wantROBucket(s.name))
		}
		if !o.holds(objKey(s.key), wantROKey(s.name)) {
			t.Errorf("afterwards tackler-%s-ro may not encrypt and decrypt with %s (labelled tackler-role=state-%s)", s.name, s.key, s.prefix)
		}
	}
	if !o.holds(objBucket, wantHandedOn) {
		t.Errorf("afterwards tackler-resman-ro may not read the object outputs/0-bootstrap.json (%s)", wantHandedOn)
	}
	if !o.holds(objBucket, wantOutputs) {
		t.Errorf("afterwards tackler-workloads-ro may not read the objects under outputs/ (%s)", wantOutputs)
	}
}

// Requirement: Each read-only identity ends with its stage access and no more.

// Scenario: An organization set up from main loses the read-only identities' extra access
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
	for _, g := range o[objFolder] {
		if g.member == roResman {
			t.Errorf("afterwards tackler-resman-ro still holds %s on the units folder", g.role)
		}
	}
	for _, s := range stages {
		for _, g := range o[objBucket] {
			if g.member != sa(s.name+"-ro") {
				continue
			}
			if g.role == "roles/storage.objectCreator" || g.role == "roles/storage.objectUser" ||
				strings.Contains(g.expr, "default.tfstate") || strings.Contains(g.expr, "default.tflock") {
				t.Errorf("afterwards tackler-%s-ro may still create its first state or use its lock: %s", s.name, g)
			}
		}
	}
	listsOnlyThroughOwnRead(t, o)
	for _, g := range o[objBucket] {
		if g.member == roResman && strings.Contains(g.expr, bucketObject+"outputs/") && g != wantHandedOn {
			t.Errorf("afterwards tackler-resman-ro may still read the objects under outputs/ other than outputs/0-bootstrap.json: %s", g)
		}
	}
	stageAccess(t, o)
	wantMinimal(t, o)
}

// Scenario: Missing stage access is given
func TestMissingStageAccessIsGiven(t *testing.T) {
	before := minimalOrg().withoutMember(ro, roResman, roWorkloads)
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	stageAccess(t, o)
	listsOnlyThroughOwnRead(t, o)
	wantMinimal(t, o)
}

// Scenario: Any other grant naming a read-only identity is removed
func TestAnyOtherReadOnlyGrantIsRemoved(t *testing.T) {
	others := map[string][]grant{
		objKey(appReadonly): {{role: "roles/cloudkms.signer", member: ro}},
		objGWrite:           {{role: "roles/secretmanager.secretAccessor", member: ro}},
		objRing:             {{role: "roles/cloudkms.viewer", member: ro}},
		objBucket:           {{"roles/storage.objectViewer", ro, "1-resman only", startsWith("1-resman/")}},
		objKey(st0Key):      {{role: "roles/cloudkms.cryptoKeyEncrypterDecrypter", member: roResman}},
		objFolder:           {{role: "roles/viewer", member: roWorkloads}},
	}
	before := minimalOrg().withAll(others)
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	for obj, gs := range others {
		for _, g := range gs {
			if o.holds(obj, g) {
				t.Errorf("afterwards %s still holds %s on %s", g.member, g.role, obj)
			}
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

// Requirement: The plan environment ends able to act as the read-only identities and list the
// keys, and holding nothing else.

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
	if !o.holds(objRing, wantPlanRing) {
		t.Errorf("afterwards the plan environment doesn't hold %s on the key ring", keyLister)
	}
	for _, s := range stages {
		if !o.holds(objSA(s.name+"-ro"), wantPlanSA) {
			t.Errorf("afterwards the plan environment may no longer act as tackler-%s-ro", s.name)
		}
	}
	// The key listing is granted before main's listing goes (design.md, Decision 3), so the
	// plan environment never loses it.
	added, removed := -1, -1
	for i, c := range changingCalls(res) {
		ch, err := parseChange(c)
		if err != nil || ch.obj != objRing || ch.g.member != plan {
			continue
		}
		if ch.add && ch.g == wantPlanRing && added < 0 {
			added = i
		}
		if !ch.add && ch.g.role == "roles/cloudkms.viewer" && removed < 0 {
			removed = i
		}
	}
	if added >= 0 && removed >= 0 && added > removed {
		t.Errorf("roles/cloudkms.viewer was removed from the plan environment (change %d) before %s was added (change %d)", removed, keyLister, added)
	}
	wantMinimal(t, o)
}

// Scenario: The plan environment is let act as the read-only identities
func TestPlanIsLetActAsReadOnly(t *testing.T) {
	before := minimalOrg()
	for _, s := range stages {
		before = before.without(objSA(s.name+"-ro"), wantPlanSA)
	}
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	for _, s := range stages {
		if !o.holds(objSA(s.name+"-ro"), wantPlanSA) {
			t.Errorf("afterwards the plan environment may not act as tackler-%s-ro (%s on %s)", s.name, wantPlanSA, objSA(s.name+"-ro"))
		}
	}
	wantMinimal(t, o)
}

// Scenario: The plan environment is given the key listing
func TestPlanIsGivenKeyListing(t *testing.T) {
	before := minimalOrg().without(objRing, wantPlanRing)
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	o := after(t, before, res)
	var onRing []string
	for _, g := range o[objRing] {
		if g.member == plan {
			onRing = append(onRing, g.String())
		}
	}
	if strings.Join(onRing, "\n") != wantPlanRing.String() {
		t.Errorf("afterwards the plan environment holds on the key ring:\n  %s\nwant only:\n  %s",
			strings.Join(onRing, "\n  "), wantPlanRing)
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
	sameExcept(t, before, o, managed...)
	// No read-write account's policy is changed (after() fails on any object outside the
	// fixture; check by name too).
	for _, c := range changingCalls(res) {
		for _, s := range stages {
			if strings.Contains(c.Line(), "service-accounts") && strings.Contains(c.Line(), saEmail(s.name+"-rw")) {
				t.Errorf("changed the policy of %s: %s", saEmail(s.name+"-rw"), c.Line())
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
	sameExcept(t, before, o, managed...)
}

// Requirement: The preview shows the changes and makes none.

// Scenario: The preview lists the removals
func TestPreviewListsRemovals(t *testing.T) {
	res := runOn(t, mainOrg(), run{preview: true})
	exitZero(t, res)
	changesNothing(t, res)
	noUnscripted(t, res)
	wantChangeLines(t, res, mainChanges())
	// Among them, the ones the scenario names.
	named := []change{
		{obj: objProject, g: grant{role: "roles/viewer", member: ro}},
		{obj: objOrg, g: grant{role: "roles/browser", member: ro}},
		{obj: objBilling, g: grant{role: "roles/billing.viewer", member: ro}},
		{obj: objFolder, g: grant{role: "roles/browser", member: roResman}},
		{obj: objFolder, g: grant{role: "roles/iam.securityReviewer", member: roResman}},
		{obj: objBucket, g: outputsGrant(roResman)},
		{obj: objRing, g: grant{role: "roles/cloudkms.viewer", member: plan}},
		{obj: objKey(appReadonly), g: grant{role: "roles/cloudkms.signer", member: plan}},
		{obj: objGRead, g: grant{role: "roles/secretmanager.secretAccessor", member: plan}},
	}
	for _, s := range stages {
		for _, g := range roExtras[objBucket] {
			if g.member == sa(s.name+"-ro") && g.title != "outputs only" {
				named = append(named, change{obj: objBucket, g: g})
			}
		}
	}
	for _, n := range named {
		found := false
		for _, l := range changeLines(res) {
			found = found || lineFor(l, false, n.obj, n.g)
		}
		if !found {
			t.Errorf("the preview doesn't list the removal of %s on %s", n.g, n.obj)
		}
	}
	mentions(t, res, fmt.Sprintf("%d changes to make", len(mainChanges())))
}

// Scenario: The preview lists the additions
func TestPreviewListsAdditions(t *testing.T) {
	res := runOn(t, minimalOrg().withoutMember(ro, roResman, roWorkloads), run{preview: true})
	exitZero(t, res)
	changesNothing(t, res)
	noUnscripted(t, res)
	var want []change
	for _, s := range stages {
		want = append(want,
			change{add: true, obj: objBucket, g: wantROBucket(s.name)},
			change{add: true, obj: objKey(s.key), g: wantROKey(s.name)},
		)
	}
	want = append(want, change{add: true, obj: objBucket, g: wantOutputs}, change{add: true, obj: objBucket, g: wantHandedOn})
	wantChangeLines(t, res, want)
	mentions(t, res, fmt.Sprintf("%d changes to make", len(want)))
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
	if len(r) != len(mainChanges()) {
		t.Errorf("the run printed %d change lines, want %d", len(r), len(mainChanges()))
	}
	if got := len(changingCalls(res)); got != len(r) {
		t.Errorf("the run made %d changes but printed %d change lines", got, len(r))
	}
	want := fmt.Sprintf("%d changes made", len(r))
	if !strings.Contains(lastLine(res), want) {
		t.Errorf("the run ends with %q, want it to say %q\noutput:\n%s", lastLine(res), want, output(res))
	}
}

// Requirement: The bootstrap program changes one grant at a time.

// count is how many times --name is given in args.
func count(args []string, name string) int {
	n := 0
	for _, a := range args {
		if a == "--"+name || strings.HasPrefix(a, "--"+name+"=") {
			n++
		}
	}
	return n
}

// Scenario: A run adds and removes single grants only
func TestRunAddsAndRemovesSingleGrantsOnly(t *testing.T) {
	before := mainOrg()
	res := runOn(t, before, run{})
	exitZero(t, res)
	noUnscripted(t, res)
	for _, c := range res.Calls {
		if strings.Contains(c.Line(), "set-iam-policy") {
			t.Errorf("a call sets a whole access policy: %s", c.Line())
		}
	}
	calls := changingCalls(res)
	for _, c := range calls {
		if _, err := parseChange(c); err != nil {
			t.Errorf("a changing call that isn't an add or remove of one grant: %v", err)
			continue
		}
		for _, f := range []string{"member", "role"} {
			if n := count(c.Args, f); n != 1 {
				t.Errorf("a changing call names %d --%s, want 1: %s", n, f, c.Line())
			}
		}
		if n := count(c.Args, "condition") + count(c.Args, "condition-from-file"); n > 1 {
			t.Errorf("a changing call names %d conditions, want at most 1: %s", n, c.Line())
		}
	}
	if lines := changeLines(res); len(calls) != len(lines) {
		t.Errorf("the run made %d changing calls for %d change lines", len(calls), len(lines))
	}
	if len(calls) != len(mainChanges()) {
		t.Errorf("the run made %d changing calls, want %d (one per change)", len(calls), len(mainChanges()))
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

// saNotFound is gcloud's answer to reading the policy of an account that doesn't exist.
func saNotFound(name string) fakecli.Answer {
	return fakecli.Answer{
		Stderr: "ERROR: (gcloud.iam.service-accounts.get-iam-policy) NOT_FOUND: Service account projects/" + seed +
			"/serviceAccounts/" + saEmail(name) + " does not exist.\n",
		Exit: 1,
	}
}

// Scenario: A kept object that can't be found stops it
func TestMissingKeptObjectStops(t *testing.T) {
	without := func(role string) []struct{ name, role string } {
		var out []struct{ name, role string }
		for _, k := range keys {
			if k.role != role {
				out = append(out, k)
			}
		}
		return out
	}
	type tc struct {
		name  string
		first []fakecli.Rule
		names string
	}
	cases := []tc{
		{"the key ring", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{}, "gcloud", "kms", "keyrings", "list")}, "key ring"},
		{"the state bucket", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{}, "gcloud", "storage", "buckets", "list")}, "bucket"},
		{"the units folder", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{}, "gcloud", foldersList...)}, "units"},
	}
	for _, s := range stages {
		label := "state-" + s.prefix
		cases = append(cases,
			tc{"the " + label + " key", []fakecli.Rule{fakecli.Prefix(fakecli.Answer{Stdout: keysJSON(without(label))}, "gcloud", "kms", "keys", "list")}, label},
			tc{"tackler-" + s.name + "-ro", []fakecli.Rule{fakecli.Prefix(saNotFound(s.name+"-ro"), "gcloud", readsOf()[objSA(s.name+"-ro")]...)}, "tackler-" + s.name + "-ro"},
		)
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
	t.Run("the state bucket", func(t *testing.T) {
		second := "t49-tackler-state-bbbbbb"
		res := runOn(t, mainOrg(), run{first: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: bucket + "\n" + second + "\n"}, "gcloud", "storage", "buckets", "list"),
		}})
		exitNonZero(t, res)
		mentions(t, res, bucket, second)
		changesNothing(t, res)
		noUnscripted(t, res)
	})
	t.Run("the units folder", func(t *testing.T) {
		second := "200000000002"
		res := runOn(t, mainOrg(), run{first: []fakecli.Rule{
			fakecli.Prefix(fakecli.Answer{Stdout: "folders/" + unitsFolder + "\nfolders/" + second + "\n"}, "gcloud", foldersList...),
		}})
		exitNonZero(t, res)
		mentions(t, res, unitsFolder, second)
		changesNothing(t, res)
		noUnscripted(t, res)
	})
}

// Scenario: A missing key listing role stops it
func TestMissingKeyListingRoleStops(t *testing.T) {
	cases := []struct {
		name   string
		answer fakecli.Answer
	}{
		{"not found", fakecli.Answer{
			Stderr: "ERROR: (gcloud.iam.roles.describe) NOT_FOUND: The role named " + keyLister + " was not found.\n",
			Exit:   1,
		}},
		{"deleted", fakecli.Answer{Stdout: roleJSON(true, "cloudkms.cryptoKeys.list")}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := runOn(t, mainOrg(), run{first: []fakecli.Rule{fakecli.Prefix(c.answer, "gcloud", roleDescribe...)}})
			exitNonZero(t, res)
			mentions(t, res, "tacklerKeyLister", "stage 0")
			changesNothing(t, res)
			noUnscripted(t, res)
		})
	}
}

// Scenario: A key listing role that allows more stops it (also one that lacks one of its two
// permissions, named as the one missing)
func TestKeyListingRoleThatAllowsMoreStops(t *testing.T) {
	extra := "cloudkms.cryptoKeyVersions.useToDecrypt"
	versions := "cloudkms.cryptoKeyVersions.list"
	cases := []struct {
		name  string
		perms []string
		named string
	}{
		{"listing and more", []string{"cloudkms.cryptoKeys.list", versions, extra}, extra},
		{"another permission only", []string{extra}, extra},
		{"no versions' listing", []string{"cloudkms.cryptoKeys.list"}, versions},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := runOn(t, mainOrg(), run{first: []fakecli.Rule{
				fakecli.Prefix(fakecli.Answer{Stdout: roleJSON(false, c.perms...)}, "gcloud", roleDescribe...),
			}})
			exitNonZero(t, res)
			mentions(t, res, c.named)
			changesNothing(t, res)
			noUnscripted(t, res)
		})
	}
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
