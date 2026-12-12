package bootstrap_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: Missing stage access is given (design.md Decision 4: the bucket condition is stage
// 0's, character for character; tofu/0-bootstrap/access.tf, google_storage_bucket_iam_member.state).
func TestBucketConditionIsStageZeros(t *testing.T) {
	got := bootstrap.BucketCondition("t49-tackler-state-aaaaaa")
	want := bootstrap.Condition{
		Title:      "0-bootstrap only",
		Expression: `resource.type == "storage.googleapis.com/Bucket" || resource.name.startsWith("projects/_/buckets/t49-tackler-state-aaaaaa/objects/0-bootstrap/")`,
	}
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
