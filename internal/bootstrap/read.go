package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Location is where the key ring is (main's constant).
const Location = "europe-north1"

// gcloud runs gcloud with the program's environment plus CLOUDSDK_CORE_PROJECT, so the
// operator's own gcloud configuration is left alone (design.md Decision 2).
type gcloud struct {
	env []string
}

func newGcloud(environ []string, project string) gcloud {
	env := append([]string{}, environ...)
	return gcloud{env: append(env, "CLOUDSDK_CORE_PROJECT="+project)}
}

// call runs gcloud with args; a non-zero exit is a gcloudError carrying gcloud's error output.
func (g gcloud) call(args ...string) (string, error) {
	res, err := run.Command{Name: "gcloud", Args: args, Env: g.env}.Run()
	if err != nil {
		return "", err
	}
	if res.Code != 0 {
		return "", gcloudError{strings.TrimSpace(res.Stderr)}
	}
	return res.Stdout, nil
}

type gcloudError struct{ stderr string }

func (e gcloudError) Error() string { return e.stderr }

// object is one policy the program reads: how gcloud names it and how the output does.
type object struct {
	kind, id string   // printed as "<kind> <id>"
	group    []string // gcloud group, e.g. kms keys
	ref      string   // the ID gcloud takes
	flags    []string // location flags
	// noneCond: an unconditional binding is changed with --condition=None (project,
	// organization, bucket; design.md Decision 5).
	noneCond bool
	// optional objects that don't exist are skipped (the Gandi secrets).
	optional bool
	policy   policy
}

func (o *object) name() string { return o.kind + " " + o.id }

// world is everything a run reads (design.md Decision 3).
type world struct {
	planMember, roMember string
	roAccount            string
	st0Key               string
	bucket               string
	objects              []*object
}

// read reads everything the program needs, before any change.
func read(g gcloud, s Settings) (*world, error) {
	w := &world{}
	number, err := g.call("projects", "describe", s.Project, "--format=value(projectNumber)")
	if err != nil {
		return nil, err
	}
	pool := "projects/" + strings.TrimSpace(number) + "/locations/global/workloadIdentityPools/github"
	w.planMember = "principalSet://iam.googleapis.com/" + pool + "/attribute.repo_env/" + s.Repo + ":plan"
	w.roAccount = "tackler-bootstrap-ro@" + s.Project + ".iam.gserviceaccount.com"
	w.roMember = "serviceAccount:" + w.roAccount

	out, err := g.call("kms", "keyrings", "list", "--location="+Location, "--format=value(name.basename())")
	if err != nil {
		return nil, err
	}
	ring, err := exactlyOne("key ring", strings.Fields(out), fmt.Sprintf("no key ring in %s (%s)", s.Project, Location))
	if err != nil {
		return nil, err
	}
	ringFlags := []string{"--location=" + Location}

	out, err = g.call("kms", "keys", "list", "--keyring="+ring, "--location="+Location, "--format=json")
	if err != nil {
		return nil, err
	}
	var listed []struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	}
	if err := json.Unmarshal([]byte(out), &listed); err != nil {
		return nil, fmt.Errorf("reading the keys of %s: %v", ring, err)
	}
	var keys, st0 []string
	for _, k := range listed {
		name := path.Base(k.Name)
		keys = append(keys, name)
		if k.Labels["tackler-role"] == "state-0-bootstrap" {
			st0 = append(st0, name)
		}
	}
	if w.st0Key, err = exactlyOne("key labelled tackler-role=state-0-bootstrap", st0,
		fmt.Sprintf("no key labelled tackler-role=state-0-bootstrap in key ring %s", ring)); err != nil {
		return nil, err
	}

	out, err = g.call("storage", "buckets", "list", "--project="+s.Project, "--filter=labels.tackler-role=state", "--format=value(name)")
	if err != nil {
		return nil, err
	}
	if w.bucket, err = exactlyOne("bucket labelled tackler-role=state", strings.Fields(out),
		fmt.Sprintf("no bucket labelled tackler-role=state in %s", s.Project)); err != nil {
		return nil, err
	}

	w.objects = []*object{
		{kind: "project", id: s.Project, group: []string{"projects"}, ref: s.Project, noneCond: true},
		{kind: "organization", id: s.Org, group: []string{"organizations"}, ref: s.Org, noneCond: true},
		{kind: "billing account", id: s.Billing, group: []string{"billing", "accounts"}, ref: s.Billing},
		{kind: "key ring", id: ring, group: []string{"kms", "keyrings"}, ref: ring, flags: ringFlags},
	}
	for _, k := range keys {
		w.objects = append(w.objects, &object{kind: "key", id: k, group: []string{"kms", "keys"}, ref: k,
			flags: []string{"--keyring=" + ring, "--location=" + Location}})
	}
	w.objects = append(w.objects,
		&object{kind: "bucket", id: "gs://" + w.bucket, group: []string{"storage", "buckets"}, ref: "gs://" + w.bucket, noneCond: true},
		&object{kind: "secret", id: "gandi-read", group: []string{"secrets"}, ref: "gandi-read", optional: true},
		&object{kind: "secret", id: "gandi-write", group: []string{"secrets"}, ref: "gandi-write", optional: true},
		&object{kind: "service account", id: w.roAccount, group: []string{"iam", "service-accounts"}, ref: w.roAccount},
	)

	var kept []*object
	for _, o := range w.objects {
		args := append(append(append([]string{}, o.group...), "get-iam-policy", o.ref), o.flags...)
		out, err := g.call(append(args, "--format=json")...)
		var ge gcloudError
		notFound := errors.As(err, &ge) && IsNotFound(ge.stderr)
		switch {
		case notFound && o.optional:
			continue
		case notFound:
			return nil, fmt.Errorf("%s %s not found: %v", o.kind, o.id, err)
		case err != nil:
			return nil, err
		}
		if o.policy, err = parsePolicy(out); err != nil {
			return nil, fmt.Errorf("reading the policy of %s: %v", o.name(), err)
		}
		kept = append(kept, o)
	}
	w.objects = kept
	return w, nil
}

// exactlyOne is the one item of found; none is the error none, more than one names them all.
func exactlyOne(what string, found []string, none string) (string, error) {
	switch len(found) {
	case 0:
		return "", fmt.Errorf("%s", none)
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("more than one %s found (%s)", what, strings.Join(found, ", "))
}

// policy is an IAM policy as get-iam-policy --format=json prints it.
type policy struct {
	Bindings []struct {
		Role      string     `json:"role"`
		Members   []string   `json:"members"`
		Condition *Condition `json:"condition"`
	} `json:"bindings"`
}

// Condition is an IAM condition: title and expression.
type Condition struct {
	Title      string `json:"title"`
	Expression string `json:"expression"`
}

func parsePolicy(out string) (policy, error) {
	var p policy
	err := json.Unmarshal([]byte(out), &p)
	return p, err
}
