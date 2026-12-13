package bootstrap_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: Missing stage access is given (this change's design.md Decision 1: each
// read-only identity's read of its prefix is stage 0's text character for character, with the
// bucket-level listing clause first, as change ro-lists-state-bucket gives it;
// tofu/0-bootstrap/access.tf, google_storage_bucket_iam_member.state).
func TestReadOnlyBucketConditionIsStageZeros(t *testing.T) {
	for _, c := range []struct{ prefix, expr string }{
		{"0-bootstrap", `resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/")`},
		{"1-resman", `resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/t49-tackler-state-aaaaaa/objects/1-resman/")`},
		{"2-workloads", `resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/t49-tackler-state-aaaaaa/objects/2-workloads/")`},
	} {
		got := bootstrap.ReadOnlyBucketCondition("t49-tackler-state-aaaaaa", c.prefix)
		want := bootstrap.Condition{Title: c.prefix + " only", Expression: c.expr}
		if got != want {
			t.Errorf("got %+v\nwant %+v", got, want)
		}
	}
}

// Scenario: Missing stage access is given (design.md Decision 1: tackler-workloads-ro's read
// of outputs/, stage 0's google_storage_bucket_iam_member.outputs).
func TestOutputsConditionIsStageZeros(t *testing.T) {
	got := bootstrap.OutputsCondition("t49-tackler-state-aaaaaa")
	want := bootstrap.Condition{Title: "outputs only",
		Expression: `resource.name.startsWith("projects/_/buckets/t49-tackler-state-aaaaaa/objects/outputs/")`}
	if got != want {
		t.Fatalf("got %+v\nwant %+v", got, want)
	}
}

var (
	bucketObj = bootstrap.Object{Kind: "bucket", ID: "gs://b", Group: []string{"storage", "buckets"}, Ref: "gs://b", NoneCondition: true}
	keyObj    = bootstrap.Object{Kind: "key", ID: "k", Group: []string{"kms", "keys"}, Ref: "k", Flags: []string{"--keyring=r", "--location=europe-north1"}}
	cond      = &bootstrap.Condition{Title: "0-bootstrap only", Expression: `resource.type == "x" || resource.name.startsWith("y")`}
)

// Scenario: Missing stage access is given (design.md Decision 5: an addition with an inline
// condition, main's form).
func TestArgsAddConditional(t *testing.T) {
	c := bootstrap.Change{Add: true, Object: bucketObj, Binding: bootstrap.Binding{Role: "roles/r", Member: "m", Condition: cond}}
	args, cleanup, err := c.Args()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	want := []string{"storage", "buckets", "add-iam-policy-binding", "gs://b", "--member=m", "--role=roles/r",
		"--condition=title=0-bootstrap only,expression=" + cond.Expression}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("got  %q\nwant %q", args, want)
	}
}

// Scenario: Missing stage access is given (design.md Decision 5: no condition flag on a key,
// its location flags after the ID).
func TestArgsAddOnKey(t *testing.T) {
	c := bootstrap.Change{Add: true, Object: keyObj, Binding: bootstrap.Binding{Role: "roles/r", Member: "m"}}
	args, cleanup, err := c.Args()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	want := []string{"kms", "keys", "add-iam-policy-binding", "k", "--keyring=r", "--location=europe-north1", "--member=m", "--role=roles/r"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("got  %q\nwant %q", args, want)
	}
}

// Scenario: Missing stage access is given (design.md Decision 6: the change line).
func TestChangeLine(t *testing.T) {
	c := bootstrap.Change{Add: true, Object: bucketObj, Binding: bootstrap.Binding{Role: "roles/r", Member: "m", Condition: cond}}
	if got, want := c.Line(), "  + roles/r on bucket gs://b: m (0-bootstrap only)"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	c = bootstrap.Change{Object: keyObj, Binding: bootstrap.Binding{Role: "roles/r", Member: "m"}}
	if got, want := c.Line(), "  - roles/r on key k: m"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	if strings.Contains(c.Line(), "(") {
		t.Errorf("an unconditional line names a condition: %q", c.Line())
	}
}

// Scenario: Missing stage access is given (design.md Decision 4: what's wanted and not held
// is added).
func TestCompareAddsMissing(t *testing.T) {
	want := []bootstrap.Binding{{Role: "roles/a", Member: "m", Condition: cond}, {Role: "roles/b", Member: "m"}}
	adds, removes := bootstrap.Compare(nil, []string{"m"}, want)
	if !reflect.DeepEqual(adds, want) || len(removes) != 0 {
		t.Fatalf("adds %+v, removes %+v", adds, removes)
	}
}

// Scenario: An organization set up from main loses the read-only identity's extra access
// (design.md Decision 4: a held binding of a managed member that isn't wanted is removed).
func TestCompareRemovesUnwantedOfManaged(t *testing.T) {
	held := []bootstrap.Binding{{Role: "roles/viewer", Member: "m"}, {Role: "roles/b", Member: "m"}}
	adds, removes := bootstrap.Compare(held, []string{"m"}, []bootstrap.Binding{{Role: "roles/b", Member: "m"}})
	if len(adds) != 0 || !reflect.DeepEqual(removes, held[:1]) {
		t.Fatalf("adds %+v, removes %+v", adds, removes)
	}
}

// Scenario: An organization set up from main loses the read-only identity's extra access
// (members in shared bindings: other members are never touched).
func TestCompareLeavesOtherMembers(t *testing.T) {
	held := []bootstrap.Binding{{Role: "roles/viewer", Member: "other"}, {Role: "roles/viewer", Member: "m"}, {Role: "roles/x", Member: "n"}}
	adds, removes := bootstrap.Compare(held, []string{"m", "n"}, nil)
	if len(adds) != 0 || !reflect.DeepEqual(removes, held[1:]) {
		t.Fatalf("adds %+v, removes %+v", adds, removes)
	}
}

// Scenario: An organization set up from main loses the read-only identity's extra access
// (condition equality: role, member and condition, title and expression, identify a binding).
func TestCompareConditionEquality(t *testing.T) {
	other := &bootstrap.Condition{Title: cond.Title, Expression: cond.Expression + " || true"}
	retitled := &bootstrap.Condition{Title: "another", Expression: cond.Expression}
	same := &bootstrap.Condition{Title: cond.Title, Expression: cond.Expression}
	want := []bootstrap.Binding{{Role: "roles/a", Member: "m", Condition: cond}}
	for name, c := range map[string]struct {
		held      *bootstrap.Condition
		different bool
	}{
		"same":       {same, false},
		"expression": {other, true},
		"title":      {retitled, true},
		"none":       {nil, true},
	} {
		held := []bootstrap.Binding{{Role: "roles/a", Member: "m", Condition: c.held}}
		adds, removes := bootstrap.Compare(held, []string{"m"}, want)
		if c.different != (len(adds) == 1 && len(removes) == 1) || (!c.different && (len(adds)+len(removes) != 0)) {
			t.Errorf("%s: adds %+v, removes %+v", name, adds, removes)
		}
	}
	// A wanted binding without a condition isn't held by a conditional one.
	adds, removes := bootstrap.Compare([]bootstrap.Binding{{Role: "roles/a", Member: "m", Condition: cond}}, []string{"m"},
		[]bootstrap.Binding{{Role: "roles/a", Member: "m"}})
	if len(adds) != 1 || len(removes) != 1 {
		t.Errorf("unconditional: adds %+v, removes %+v", adds, removes)
	}
}

// Scenario: An organization set up from main loses the read-only identity's extra access
// (design.md Decision 5: --condition=None for an unconditional binding on the project, the
// organization and the bucket).
func TestArgsRemoveUnconditionalWithNone(t *testing.T) {
	project := bootstrap.Object{Kind: "project", ID: "p", Group: []string{"projects"}, Ref: "p", NoneCondition: true}
	c := bootstrap.Change{Object: project, Binding: bootstrap.Binding{Role: "roles/viewer", Member: "m"}}
	args, cleanup, err := c.Args()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	want := []string{"projects", "remove-iam-policy-binding", "p", "--member=m", "--role=roles/viewer", "--condition=None"}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("got  %q\nwant %q", args, want)
	}
}

// Scenario: An organization set up from main loses the read-only identity's extra access
// (design.md Decision 5: a conditional removal names its condition inline).
func TestArgsRemoveConditional(t *testing.T) {
	c := bootstrap.Change{Object: bucketObj, Binding: bootstrap.Binding{Role: "roles/r", Member: "m", Condition: cond}}
	args, cleanup, err := c.Args()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	want := []string{"storage", "buckets", "remove-iam-policy-binding", "gs://b", "--member=m", "--role=roles/r",
		"--condition=title=0-bootstrap only,expression=" + cond.Expression}
	if !reflect.DeepEqual(args, want) {
		t.Fatalf("got  %q\nwant %q", args, want)
	}
}

// Scenario: Any other grant naming the read-only identity is removed (design.md Decision 5: a
// condition whose title or expression holds a comma goes through --condition-from-file, a JSON
// file in a fresh directory under the system's temporary directory, removed afterwards).
func TestArgsConditionWithCommaFromFile(t *testing.T) {
	for name, c := range map[string]bootstrap.Condition{
		"title":      {Title: "a, b", Expression: "true"},
		"expression": {Title: "t", Expression: `resource.name in ["a", "b"]`},
	} {
		t.Run(name, func(t *testing.T) {
			tmp := t.TempDir()
			t.Setenv("TMPDIR", tmp)
			ch := bootstrap.Change{Object: keyObj, Binding: bootstrap.Binding{Role: "roles/r", Member: "m", Condition: &c}}
			args, cleanup, err := ch.Args()
			if err != nil {
				t.Fatal(err)
			}
			last := args[len(args)-1]
			file, ok := strings.CutPrefix(last, "--condition-from-file=")
			if !ok {
				t.Fatalf("no --condition-from-file: %q", args)
			}
			for _, a := range args {
				if strings.HasPrefix(a, "--condition=") {
					t.Errorf("an inline condition too: %q", a)
				}
			}
			if !reflect.DeepEqual(args[:len(args)-1], []string{"kms", "keys", "remove-iam-policy-binding", "k",
				"--keyring=r", "--location=europe-north1", "--member=m", "--role=roles/r"}) {
				t.Errorf("args %q", args)
			}
			dir := filepath.Dir(file)
			if filepath.Dir(dir) != tmp {
				t.Errorf("file %s is not in a fresh directory under %s", file, tmp)
			}
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var got bootstrap.Condition
			if err := json.Unmarshal(data, &got); err != nil || got != c {
				t.Errorf("file holds %s (%v), want %+v", data, err, c)
			}
			var keys map[string]any
			_ = json.Unmarshal(data, &keys)
			if len(keys) != 2 || keys["title"] == nil || keys["expression"] == nil {
				t.Errorf("file holds %s, want only title and expression", data)
			}
			cleanup()
			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Errorf("%s still exists after cleanup (%v)", dir, err)
			}
		})
	}
}

// Scenario: An organization set up from main loses the read-only identities' extra access
// (this change's design.md Decision 2: the units folder is changed with resource-manager
// folders add-/remove-iam-policy-binding <id>, --condition=None for an unconditional binding).
func TestArgsOnFolder(t *testing.T) {
	f := bootstrap.Folder("200000000001")
	if got, want := f.Name(), "folder 200000000001"; got != want {
		t.Errorf("Name() = %q, want %q", got, want)
	}
	for add, verb := range map[bool]string{true: "add-iam-policy-binding", false: "remove-iam-policy-binding"} {
		c := bootstrap.Change{Add: add, Object: f, Binding: bootstrap.Binding{Role: "roles/browser", Member: "m"}}
		args, cleanup, err := c.Args()
		if err != nil {
			t.Fatal(err)
		}
		cleanup()
		want := []string{"resource-manager", "folders", verb, "200000000001", "--member=m", "--role=roles/browser", "--condition=None"}
		if !reflect.DeepEqual(args, want) {
			t.Errorf("got  %q\nwant %q", args, want)
		}
	}
}
