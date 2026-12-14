// Package operations reads the maintenance operations a Plan run seals for one stage
// (openspec/specs/plan-run; design.md Decision 1 of sealed-maintenance-operations).
package operations

import (
	"strings"
)

// Op is one operation: untaint, import, forget or move.
type Op struct {
	Verb    string
	Address string // the object's address; a move's first address
	To      string // a move's second address
	ID      string // an import's id
}

// String is the operation's canonical form: its words separated by one space.
func (op Op) String() string {
	words := []string{op.Verb, op.Address}
	if op.To != "" {
		words = append(words, op.To)
	}
	if op.ID != "" {
		words = append(words, op.ID)
	}
	return strings.Join(words, " ")
}

// Parse reads the operations in text, separated by line ends or by `;` outside double quotes;
// blank ones are ignored.
func Parse(text string) ([]Op, error) {
	var ops []Op
	for _, line := range split(text) {
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		op := Op{Verb: words[0], Address: words[1]}
		switch op.Verb {
		case "move":
			op.To = words[2]
		case "import":
			op.ID = words[2]
		}
		ops = append(ops, op)
	}
	return ops, nil
}

// split cuts text at line ends and at `;` outside double quotes.
func split(text string) []string {
	var parts []string
	var cur strings.Builder
	quoted := false
	for _, r := range text {
		switch {
		case r == '"':
			quoted = !quoted
		case r == '\n' || (r == ';' && !quoted):
			parts = append(parts, cur.String())
			cur.Reset()
			quoted = false
			continue
		}
		cur.WriteRune(r)
	}
	return append(parts, cur.String())
}
