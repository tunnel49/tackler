package stage

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ImportBlock is an `import` block in a stage's code (design.md Decision 2 of
// plan-refuses-adoption): the file it is in (base name), the line it starts on, its `to`
// expression with the whitespace outside strings removed, and whether it has `for_each`.
type ImportBlock struct {
	File    string
	Line    int
	To      string
	ForEach bool
}

// FindImports lists the `import` blocks in the code files directly in dir, by file and line.
func FindImports(dir string) ([]ImportBlock, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var blocks []ImportBlock
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".tf") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, err
		}
		found := nativeImports(string(data))
		for i := range found {
			found[i].File = name
		}
		blocks = append(blocks, found...)
	}
	sort.SliceStable(blocks, func(i, j int) bool { return blocks[i].File < blocks[j].File })
	return blocks, nil
}

// token is one token of native syntax.
type token struct {
	kind byte // 'i' identifier, 'n' newline, 'p' anything else
	text string
	line int
}

// tokens splits native syntax into tokens.
func tokens(src string) []token {
	var out []token
	line := 1
	for i := 0; i < len(src); {
		c := src[i]
		switch {
		case c == '\n':
			out = append(out, token{'n', "\n", line})
			line++
			i++
		case c == ' ' || c == '\t' || c == '\r':
			i++
		case isIdentStart(c):
			j := i + 1
			for j < len(src) && isIdentPart(src[j]) {
				j++
			}
			out = append(out, token{'i', src[i:j], line})
			i = j
		default:
			out = append(out, token{'p', string(c), line})
			i++
		}
	}
	return out
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool { return isIdentStart(c) || c == '-' || (c >= '0' && c <= '9') }

// nativeImports finds the top-level `import` blocks in native syntax.
func nativeImports(src string) []ImportBlock {
	toks := tokens(src)
	var blocks []ImportBlock
	depth := 0
	var cur *ImportBlock
	lineStart := true
	for i := 0; i < len(toks); i++ {
		t := toks[i]
		switch {
		case t.kind == 'n':
			lineStart = true
			continue
		case t.kind == 'i' && t.text == "import" && depth == 0 && i+1 < len(toks) && toks[i+1].text == "{":
			blocks = append(blocks, ImportBlock{Line: t.line})
			cur = &blocks[len(blocks)-1]
			depth++
			i++
		case t.text == "{" || t.text == "[" || t.text == "(":
			depth++
		case t.text == "}" || t.text == "]" || t.text == ")":
			depth--
			if depth == 0 {
				cur = nil
			}
		case cur != nil && depth == 1 && lineStart && t.kind == 'i' && i+1 < len(toks) && toks[i+1].text == "=":
			if t.text == "for_each" {
				cur.ForEach = true
			}
			if t.text == "to" {
				var expr strings.Builder
				j := i + 2
				for ; j < len(toks) && toks[j].kind != 'n'; j++ {
					expr.WriteString(toks[j].text)
				}
				cur.To = expr.String()
				i = j - 1
			}
		}
		lineStart = false
	}
	return blocks
}
