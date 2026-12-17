package planid

import (
	"fmt"
	"regexp"
	"strings"
)

// ID is a plan ID: the Plan run's number and the seal's hash, 16 letters a to p.
type ID struct {
	Run, Hash string
}

func (id ID) String() string { return id.Run + "-" + id.Hash }

var idForm = regexp.MustCompile(`^([1-9][0-9]{0,19})-([a-p]{16})$`)

// ParseID reads a plan ID as people type it: white space around it and upper case are forgiven.
// Anything else is refused with a one-line message, its value quoted and cut to 80 characters
// so that it can't start a workflow command.
func ParseID(s string) (ID, error) {
	m := idForm.FindStringSubmatch(strings.ToLower(strings.TrimSpace(s)))
	if m == nil {
		return ID{}, fmt.Errorf("%s is not a plan ID: a plan ID is <run number>-<16 letters a to p>, as the Plan run's page shows it", quote(s))
	}
	return ID{Run: m[1], Hash: m[2]}, nil
}

// quote is s Go-quoted, cut to 80 characters.
func quote(s string) string {
	q := []rune(fmt.Sprintf("%q", s))
	if len(q) > 80 {
		q = q[:80]
	}
	return string(q)
}
