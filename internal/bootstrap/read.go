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
	r   run.Runner
	dir string
	env []string
}

func newGcloud(r run.Runner, dir string, environ []string, project string) gcloud {
	env := append([]string{}, environ...)
	return gcloud{r: r, dir: dir, env: append(env, "CLOUDSDK_CORE_PROJECT="+project)}
}

// call runs gcloud with args; a non-zero exit is a gcloudError carrying gcloud's error output.
func (g gcloud) call(args ...string) (string, error) {
	res, err := g.r.Run(run.Command{Name: "gcloud", Args: args, Dir: g.dir, Env: g.env})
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

// Stage is one of the three stages: the name in its identities' accounts and its state prefix
// (its state key is labelled tackler-role=state-<prefix>).
type Stage struct{ Name, Prefix string }

// Stages are the three stages, in apply order (tofu/0-bootstrap/locals.tf).
var Stages = []Stage{{"bootstrap", "0-bootstrap"}, {"resman", "1-resman"}, {"workloads", "2-workloads"}}

// Label is the tackler-role label of the stage's state key.
func (s Stage) Label() string { return "state-" + s.Prefix }

// Account is the email of the stage's read-only identity in project.
func (s Stage) Account(project string) string {
	return "tackler-" + s.Name + "-ro@" + project + ".iam.gserviceaccount.com"
}

// world is everything a run reads (design.md Decision 3).
type world struct {
	project    string
	planMember string
	roMembers  map[string]string // stage name -> its read-only identity's member
	stateKeys  map[string]string // stage name -> its state key
	bucket     string
	objects    []*Object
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
	w.project = s.Project
	w.roMembers = map[string]string{}
	for _, st := range Stages {
		w.roMembers[st.Name] = "serviceAccount:" + st.Account(s.Project)
	}

	// The program grants the key listing role only once it has checked it (design.md Decision 3).
	out, err := g.call("iam", "roles", "describe", KeyLister, "--project="+s.Project, "--format=json")
	var ge gcloudError
	switch {
	case errors.As(err, &ge) && IsNotFound(ge.stderr):
		return nil, MissingKeyLister(s.Project)
	case err != nil:
		return nil, err
	}
	if err := CheckKeyLister(s.Project, out); err != nil {
		return nil, err
	}

	out, err = g.call("kms", "keyrings", "list", "--location="+Location, "--format=value(name.basename())")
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
	var keys []string
	labelled := map[string][]string{}
	for _, k := range listed {
		name := path.Base(k.Name)
		keys = append(keys, name)
		labelled[k.Labels["tackler-role"]] = append(labelled[k.Labels["tackler-role"]], name)
	}
	w.stateKeys = map[string]string{}
	for _, st := range Stages {
		label := "tackler-role=" + st.Label()
		if w.stateKeys[st.Name], err = exactlyOne("key labelled "+label, labelled[st.Label()],
			fmt.Sprintf("no key labelled %s in key ring %s", label, ring)); err != nil {
			return nil, err
		}
	}

	out, err = g.call("storage", "buckets", "list", "--project="+s.Project, "--filter=labels.tackler-role=state", "--format=value(name)")
	if err != nil {
		return nil, err
	}
	if w.bucket, err = exactlyOne("bucket labelled tackler-role=state", strings.Fields(out),
		fmt.Sprintf("no bucket labelled tackler-role=state in %s", s.Project)); err != nil {
		return nil, err
	}

	out, err = g.call("resource-manager", "folders", "list", "--organization="+s.Org, "--filter=displayName=units", "--format=value(name)")
	if err != nil {
		return nil, err
	}
	var folders []string
	for _, f := range strings.Fields(out) {
		folders = append(folders, strings.TrimPrefix(f, "folders/"))
	}
	units, err := exactlyOne("folder named units", folders, fmt.Sprintf("no folder named units in organization %s", s.Org))
	if err != nil {
		return nil, err
	}
	folder := Folder(units)

	w.objects = []*Object{
		{Kind: "project", ID: s.Project, Group: []string{"projects"}, Ref: s.Project, NoneCondition: true},
		{Kind: "organization", ID: s.Org, Group: []string{"organizations"}, Ref: s.Org, NoneCondition: true},
		{Kind: "billing account", ID: s.Billing, Group: []string{"billing", "accounts"}, Ref: s.Billing},
		&folder,
		{Kind: "key ring", ID: ring, Group: []string{"kms", "keyrings"}, Ref: ring, Flags: ringFlags},
	}
	for _, k := range keys {
		w.objects = append(w.objects, &Object{Kind: "key", ID: k, Group: []string{"kms", "keys"}, Ref: k,
			Flags: []string{"--keyring=" + ring, "--location=" + Location}})
	}
	w.objects = append(w.objects,
		&Object{Kind: "bucket", ID: "gs://" + w.bucket, Group: []string{"storage", "buckets"}, Ref: "gs://" + w.bucket, NoneCondition: true},
		&Object{Kind: "secret", ID: "gandi-read", Group: []string{"secrets"}, Ref: "gandi-read", Optional: true},
		&Object{Kind: "secret", ID: "gandi-write", Group: []string{"secrets"}, Ref: "gandi-write", Optional: true},
	)
	for _, st := range Stages {
		a := st.Account(s.Project)
		w.objects = append(w.objects, &Object{Kind: "service account", ID: a, Group: []string{"iam", "service-accounts"}, Ref: a})
	}

	var kept []*Object
	for _, o := range w.objects {
		args := append(append(append([]string{}, o.Group...), "get-iam-policy", o.Ref), o.Flags...)
		out, err := g.call(append(args, "--format=json")...)
		var ge gcloudError
		notFound := errors.As(err, &ge) && IsNotFound(ge.stderr)
		switch {
		case notFound && o.Optional:
			continue
		case notFound:
			return nil, fmt.Errorf("%s %s not found: %v", o.Kind, o.ID, err)
		case err != nil:
			return nil, err
		}
		if o.held, err = parsePolicy(out); err != nil {
			return nil, fmt.Errorf("reading the policy of %s: %v", o.Name(), err)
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

// parsePolicy reads get-iam-policy --format=json's output as one Binding per member.
func parsePolicy(out string) ([]Binding, error) {
	var p struct {
		Bindings []struct {
			Role      string     `json:"role"`
			Members   []string   `json:"members"`
			Condition *Condition `json:"condition"`
		} `json:"bindings"`
	}
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		return nil, err
	}
	var held []Binding
	for _, b := range p.Bindings {
		for _, m := range b.Members {
			held = append(held, Binding{Role: b.Role, Member: m, Condition: b.Condition})
		}
	}
	return held, nil
}
