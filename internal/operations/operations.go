// Package operations reads the maintenance operations a Plan run seals for one stage
// (openspec/specs/plan-run; design.md Decision 1 of sealed-maintenance-operations).
package operations

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// literalAddress is a resource address written as one literal, as `tofu show -json` prints it.
var literalAddress = func() *regexp.Regexp {
	id := `[A-Za-z_][A-Za-z0-9_-]*`
	key := `(\[([0-9]+|"[^"\\]*")\])?`
	return regexp.MustCompile(`^(module\.` + id + key + `\.)*(` + id + `)\.` + id + key + `$`)
}()

// LiteralAddress reports whether s is one literal resource address.
func LiteralAddress(s string) bool {
	m := literalAddress.FindStringSubmatch(s)
	// A resource type is never module or data: those name a module call or a data source.
	return m != nil && m[4] != "module" && m[4] != "data" && !strings.Contains(s, "${") && !strings.Contains(s, "%{")
}

// arity is the number of words after the verb each operation takes.
var arity = map[string]int{"untaint": 1, "import": 2, "forget": 1, "move": 2}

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
	seen := map[string]bool{}
	for _, line := range split(text) {
		words := strings.Fields(line)
		if len(words) == 0 {
			continue
		}
		if msg := check(words); msg != "" {
			return nil, fmt.Errorf("operation %s %s", strconv.Quote(strings.TrimSpace(line)), msg)
		}
		op := Op{Verb: words[0], Address: words[1]}
		switch op.Verb {
		case "move":
			op.To = words[2]
		case "import":
			op.ID = words[2]
		}
		for _, a := range []string{op.Address, op.To} {
			if a == "" {
				continue
			}
			if seen[a] {
				return nil, fmt.Errorf("%s is in more than one operation; OpenTofu can't do two of them on one address in one plan: seal them in separate Plan runs", a)
			}
			seen[a] = true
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

// check says what is wrong with an operation's words, or "".
func check(words []string) string {
	n, ok := arity[words[0]]
	if !ok {
		return "is not untaint, import, forget or move"
	}
	if len(words)-1 != n {
		return "is not one of: untaint <address>, import <address> <id>, forget <address>, move <from> <to>"
	}
	addresses := words[1:2]
	if words[0] == "move" {
		addresses = words[1:3]
	}
	for _, a := range addresses {
		if !LiteralAddress(a) {
			return "names " + strconv.Quote(a) + ", which is not one resource address (such as google_cloud_run_v2_service.tackler)"
		}
	}
	if words[0] == "forget" && strings.Contains(words[1], "[") {
		return "names an instance key, which OpenTofu's removed block can't take: forget the whole resource, or move the instance"
	}
	if words[0] == "import" {
		id := words[2]
		if strings.HasPrefix(id, "-") || strings.ContainsAny(id, `"\`) || strings.Contains(id, "${") || strings.Contains(id, "%{") {
			return "has an id that starts with - or holds \", \\, ${ or %{"
		}
	}
	return ""
}

// Code is the run-only OpenTofu code of ops: an import block per import, a removed block that
// keeps the object per forget, a moved block per move; an untaint has none.
func Code(ops []Op) string {
	var blocks []string
	for _, op := range ops {
		switch op.Verb {
		case "import":
			blocks = append(blocks, fmt.Sprintf("import {\n  to = %s\n  id = %q\n}\n", op.Address, op.ID))
		case "forget":
			blocks = append(blocks, fmt.Sprintf("removed {\n  from = %s\n  lifecycle {\n    destroy = false\n  }\n}\n", op.Address))
		case "move":
			blocks = append(blocks, fmt.Sprintf("moved {\n  from = %s\n  to   = %s\n}\n", op.Address, op.To))
		}
	}
	return strings.Join(blocks, "\n")
}
