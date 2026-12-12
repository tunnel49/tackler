package stage

// Difference is one object or output whose change differs between two plans.
type Difference struct {
	// Object is the object's address, or "output <name>".
	Object string
	// Approved and New are its action in each plan, "none" when a plan doesn't change it.
	Approved, New string
	// Attributes are the top-level names of the attributes that differ, sorted.
	Attributes []string
}

// ComparePlans compares two plans as `tofu show -json` prints them and lists where they
// propose different changes; none means they agree.
func ComparePlans(approved, fresh []byte) ([]Difference, error) {
	return nil, nil
}
