package bootstrap

import "fmt"

// wanted are the bindings of the managed members that obj must hold (design.md Decision 1).
func (w *world) wanted(obj *Object) []Binding {
	var out []Binding
	switch obj.Kind {
	case "key ring":
		out = append(out, Binding{Role: KeyListerRole(w.project), Member: w.planMember})
	case "key":
		for _, st := range Stages {
			if obj.ID == w.stateKeys[st.Name] {
				out = append(out, Binding{Role: "roles/cloudkms.cryptoKeyEncrypterDecrypter", Member: w.roMembers[st.Name]})
			}
		}
	case "bucket":
		for _, st := range Stages {
			c := ReadOnlyBucketCondition(w.bucket, st.Prefix)
			out = append(out, Binding{Role: "roles/storage.objectViewer", Member: w.roMembers[st.Name], Condition: &c})
		}
		c := OutputsCondition(w.bucket)
		out = append(out, Binding{Role: "roles/storage.objectViewer", Member: w.roMembers["workloads"], Condition: &c})
		h := Condition{Title: "outputs/0-bootstrap.json only",
			Expression: `resource.name == "projects/_/buckets/` + w.bucket + `/objects/outputs/0-bootstrap.json"`}
		out = append(out, Binding{Role: "roles/storage.objectViewer", Member: w.roMembers["resman"], Condition: &h})
	case "service account":
		out = append(out, Binding{Role: "roles/iam.serviceAccountTokenCreator", Member: w.planMember})
	}
	return out
}

// managed are the four members the program manages (design.md Decision 1).
func (w *world) managed() []string {
	m := []string{w.planMember}
	for _, st := range Stages {
		m = append(m, w.roMembers[st.Name])
	}
	return m
}

// changes are every change a run makes: all additions, then all removals, each in the read
// order (design.md Decision 5).
func (w *world) changes() []Change {
	var adds, removes []Change
	for _, obj := range w.objects {
		a, r := Compare(obj.held, w.managed(), w.wanted(obj))
		for _, b := range a {
			adds = append(adds, Change{Add: true, Object: *obj, Binding: b})
		}
		for _, b := range r {
			removes = append(removes, Change{Object: *obj, Binding: b})
		}
	}
	return append(adds, removes...)
}

// make makes one change.
func (g gcloud) make(c Change) error {
	args, cleanup, err := c.Args()
	if err != nil {
		return fmt.Errorf("%s: %v", c, err)
	}
	defer cleanup()
	if _, err := g.call(args...); err != nil {
		return fmt.Errorf("%s: %v", c, err)
	}
	return nil
}
