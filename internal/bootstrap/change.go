package bootstrap

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Object is one policy the program reads and may change: how gcloud names it and how the
// output does (design.md Decisions 3, 5 and 6).
type Object struct {
	Kind, ID string   // printed as "<kind> <id>"
	Group    []string // gcloud group, e.g. kms keys
	Ref      string   // the ID gcloud takes
	Flags    []string // location flags, after the ID
	// NoneCondition: an unconditional binding is changed with --condition=None (project,
	// organization, folder, bucket), since gcloud asks otherwise once the policy holds a condition.
	NoneCondition bool
	// Optional objects that don't exist are skipped (the Gandi secrets).
	Optional bool

	held []Binding
}

// Folder is the folder with the numeric ID id as an object (design.md Decision 2).
func Folder(id string) Object {
	return Object{Kind: "folder", ID: id, Group: []string{"resource-manager", "folders"}, Ref: id, NoneCondition: true}
}

// Name is "<kind> <id>", as the output names the object.
func (o Object) Name() string { return o.Kind + " " + o.ID }

// Binding is one member's grant of a role, with or without a condition.
type Binding struct {
	Role, Member string
	Condition    *Condition
}

// Condition is an IAM condition: title and expression.
type Condition struct {
	Title      string `json:"title"`
	Expression string `json:"expression"`
}

// ReadOnlyBucketCondition is the condition of a read-only identity's read of its stage's
// prefix in the state bucket: stage 0's text character for character, the bucket-level clause
// (listing object names, which OpenTofu's init needs) then the prefix (design.md Decision 1).
func ReadOnlyBucketCondition(bucket, prefix string) Condition {
	return Condition{Title: prefix + " only", Expression: bucketClause + " || " + startsWith(bucket, prefix+"/")}
}

// bucketClause makes a bucket grant's condition true for the bucket itself, so the role's
// storage.objects.list applies there.
const bucketClause = `resource.type == "storage.googleapis.com/Bucket"`

// OutputsCondition is the condition of tackler-workloads-ro's read of outputs/ (design.md
// Decision 1).
func OutputsCondition(bucket string) Condition {
	return Condition{Title: "outputs only", Expression: startsWith(bucket, "outputs/")}
}

// HandedOnCondition is the condition of tackler-resman-ro's read of the object stage 0 hands
// on: stage 0's google_storage_bucket_iam_member.handed_on, character for character.
func HandedOnCondition(bucket string) Condition {
	return Condition{Title: "outputs/0-bootstrap.json only",
		Expression: `resource.name == "` + objects(bucket) + `outputs/0-bootstrap.json"`}
}

func startsWith(bucket, prefix string) string {
	return `resource.name.startsWith("` + objects(bucket) + prefix + `")`
}

func objects(bucket string) string {
	return "projects/_/buckets/" + bucket + "/objects/"
}

// Compare gives the bindings of wanted that held lacks (adds) and the bindings of held that
// name one of the managed members and aren't wanted (removes).
func Compare(held []Binding, managed []string, wanted []Binding) (adds, removes []Binding) {
	for _, w := range wanted {
		if !contains(held, w) {
			adds = append(adds, w)
		}
	}
	for _, h := range held {
		if slices.Contains(managed, h.Member) && !contains(wanted, h) {
			removes = append(removes, h)
		}
	}
	return adds, removes
}

// contains reports whether bs holds b: same role, member and condition (title and
// expression; none counts as none).
func contains(bs []Binding, b Binding) bool {
	for _, h := range bs {
		if h.Role == b.Role && h.Member == b.Member && sameCondition(h.Condition, b.Condition) {
			return true
		}
	}
	return false
}

func sameCondition(a, b *Condition) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

// Change is one binding to add to or remove from an object.
type Change struct {
	Add     bool
	Object  Object
	Binding Binding
}

// Line is the change as the output prints it (design.md Decision 6).
func (c Change) Line() string {
	sign := "-"
	if c.Add {
		sign = "+"
	}
	s := fmt.Sprintf("  %s %s on %s: %s", sign, c.Binding.Role, c.Object.Name(), c.Binding.Member)
	if c.Binding.Condition != nil {
		s += " (" + c.Binding.Condition.Title + ")"
	}
	return s
}

// Args are gcloud's arguments for the change (design.md Decision 5). cleanup removes anything
// they need on disk; call it after the call.
func (c Change) Args() (args []string, cleanup func(), err error) {
	verb := "remove-iam-policy-binding"
	if c.Add {
		verb = "add-iam-policy-binding"
	}
	args = append(append([]string{}, c.Object.Group...), verb, c.Object.Ref)
	args = append(args, c.Object.Flags...)
	args = append(args, "--member="+c.Binding.Member, "--role="+c.Binding.Role)
	cleanup = func() {}
	switch cond := c.Binding.Condition; {
	case cond != nil && strings.ContainsRune(cond.Title+cond.Expression, ','):
		// The inline form splits at commas; a file carries any text.
		dir, err := os.MkdirTemp("", "gcp-bootstrap-")
		if err != nil {
			return nil, nil, err
		}
		cleanup = func() { os.RemoveAll(dir) }
		data, err := json.Marshal(cond)
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, "condition.json"), data, 0o600)
		}
		if err != nil {
			cleanup()
			return nil, nil, err
		}
		args = append(args, "--condition-from-file="+filepath.Join(dir, "condition.json"))
	case cond != nil:
		args = append(args, "--condition=title="+cond.Title+",expression="+cond.Expression)
	case c.Object.NoneCondition:
		args = append(args, "--condition=None")
	}
	return args, cleanup, nil
}

// String is the change for messages.
func (c Change) String() string { return strings.TrimSpace(c.Line()) }
