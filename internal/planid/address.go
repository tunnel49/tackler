package planid

import (
	"regexp"
	"strings"
)

// literalAddress is a resource address written as one literal (design.md Decision 2 of
// plan-refuses-adoption), as `tofu show -json` prints it.
var literalAddress = func() *regexp.Regexp {
	id := `[A-Za-z_][A-Za-z0-9_-]*`
	key := `(\[([0-9]+|"[^"\\]*")\])?`
	return regexp.MustCompile(`^(module\.` + id + key + `\.)*(` + id + `)\.` + id + key + `$`)
}()

// LiteralAddress reports whether s is one literal resource address: no data source, no module
// alone, no splat and no template.
func LiteralAddress(s string) bool {
	m := literalAddress.FindStringSubmatch(s)
	// A resource type is never module or data: those name a module call or a data source.
	return m != nil && m[4] != "module" && m[4] != "data" && !strings.Contains(s, "${") && !strings.Contains(s, "%{")
}
