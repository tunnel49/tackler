package planid

import (
	"fmt"
	"regexp"
	"strings"
)

// ID is a plan ID: the branch the Plan run was of, the run's number and the seal's 16 hex digits.
// The branch is there to be read, in the title of the Apply run given the plan ID.
type ID struct {
	Branch, Run, Hash string
}

func (id ID) String() string { return id.Branch + ":" + id.Run + ":" + id.Hash }

// idForm splits a plan ID one way only: git allows no colon, white space or control character in
// a branch's name.
var idForm = regexp.MustCompile(`^([^\s:[:cntrl:]]+):([1-9][0-9]{0,19}):([0-9a-fA-F]{16})$`)

// ParseID reads a plan ID as people type it: white space around it and upper case digits are forgiven.
// Anything else is refused with a one-line message, its value quoted and cut to 80 characters
// so that it can't start a workflow command.
func ParseID(s string) (ID, error) {
	m := idForm.FindStringSubmatch(strings.TrimSpace(s))
	if m == nil {
		return ID{}, fmt.Errorf("%s is not a plan ID: a plan ID is <branch>:<run number>:<16 hex digits>, as the Plan run's page shows it", quote(s))
	}
	return ID{Branch: m[1], Run: m[2], Hash: strings.ToLower(m[3])}, nil
}

// quote is s Go-quoted, cut to 80 characters.
func quote(s string) string {
	q := []rune(fmt.Sprintf("%q", s))
	if len(q) > 80 {
		q = q[:80]
	}
	return string(q)
}
