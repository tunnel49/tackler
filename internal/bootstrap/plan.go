package bootstrap

import "fmt"

// wanted are the bindings of the two managed members that obj must hold (design.md
// Decision 4).
func (w *world) wanted(obj *Object) []Binding {
	switch {
	case obj.Kind == "key" && obj.ID == w.st0Key:
		return []Binding{{Role: "roles/cloudkms.cryptoKeyEncrypterDecrypter", Member: w.roMember}}
	case obj.Kind == "bucket":
		c := BucketCondition(w.bucket)
		return []Binding{{Role: "roles/storage.objectViewer", Member: w.roMember, Condition: &c}}
	case obj.Kind == "service account" && obj.ID == w.roAccount:
		return []Binding{{Role: "roles/iam.serviceAccountTokenCreator", Member: w.planMember}}
	}
	return nil
}

// changes are every change a run makes: all additions, then all removals, each in the read
// order (design.md Decision 5).
func (w *world) changes() []Change {
	var adds, removes []Change
	for _, obj := range w.objects {
		a, r := Compare(obj.held, []string{w.roMember, w.planMember}, w.wanted(obj))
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
