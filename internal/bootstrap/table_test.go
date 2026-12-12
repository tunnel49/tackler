package bootstrap_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: Missing stage access is given (design.md Decision 1: the stage table, written
// once: name, prefix, state key label, read-only account).
func TestStages(t *testing.T) {
	var got []string
	for _, s := range bootstrap.Stages {
		got = append(got, s.Name+" "+s.Prefix+" "+s.Label()+" "+s.Account("p"))
	}
	want := []string{
		"bootstrap 0-bootstrap state-0-bootstrap tackler-bootstrap-ro@p.iam.gserviceaccount.com",
		"resman 1-resman state-1-resman tackler-resman-ro@p.iam.gserviceaccount.com",
		"workloads 2-workloads state-2-workloads tackler-workloads-ro@p.iam.gserviceaccount.com",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// Scenario: The plan environment is given the key listing (design.md Decision 1: the role's
// full name, as stage 0's google_project_iam_custom_role.key_lister.name).
func TestKeyListerRole(t *testing.T) {
	if got, want := bootstrap.KeyListerRole("p"), "projects/p/roles/tacklerKeyLister"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

// Scenario: A run adds and removes single grants only (design.md Decision 4: every command a
// change builds, on every kind of object, is one add- or remove-iam-policy-binding naming one
// member, one role and at most one condition; never set-iam-policy).
func TestArgsOnlyAddOrRemoveOneBinding(t *testing.T) {
	objects := []bootstrap.Object{
		{Kind: "project", ID: "p", Group: []string{"projects"}, Ref: "p", NoneCondition: true},
		{Kind: "organization", ID: "o", Group: []string{"organizations"}, Ref: "o", NoneCondition: true},
		{Kind: "billing account", ID: "b", Group: []string{"billing", "accounts"}, Ref: "b"},
		bootstrap.Folder("f"),
		{Kind: "key ring", ID: "r", Group: []string{"kms", "keyrings"}, Ref: "r", Flags: []string{"--location=europe-north1"}},
		keyObj,
		bucketObj,
		{Kind: "secret", ID: "s", Group: []string{"secrets"}, Ref: "s"},
		{Kind: "service account", ID: "a", Group: []string{"iam", "service-accounts"}, Ref: "a"},
	}
	for _, o := range objects {
		for _, add := range []bool{true, false} {
			for _, c := range []*bootstrap.Condition{nil, cond, {Title: "a, b", Expression: "true"}} {
				ch := bootstrap.Change{Add: add, Object: o, Binding: bootstrap.Binding{Role: "roles/r", Member: "m", Condition: c}}
				args, cleanup, err := ch.Args()
				if err != nil {
					t.Fatal(err)
				}
				cleanup()
				verbs, members, roles, conds := 0, 0, 0, 0
				for _, a := range args {
					switch {
					case a == "add-iam-policy-binding" || a == "remove-iam-policy-binding":
						verbs++
					case strings.Contains(a, "set-iam-policy") || strings.Contains(a, "create") || strings.Contains(a, "delete"):
						t.Errorf("%s: %q", o.Name(), args)
					case strings.HasPrefix(a, "--member="):
						members++
					case strings.HasPrefix(a, "--role="):
						roles++
					case strings.HasPrefix(a, "--condition"):
						conds++
					}
				}
				if verbs != 1 || members != 1 || roles != 1 || conds > 1 {
					t.Errorf("%s: %q", o.Name(), args)
				}
			}
		}
	}
}
