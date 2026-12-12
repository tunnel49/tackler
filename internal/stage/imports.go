package stage

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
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

// literalAddress is a resource address written as one literal (design.md Decision 2), as
// `tofu show -json` prints it.
var literalAddress = func() *regexp.Regexp {
	id := `[A-Za-z_][A-Za-z0-9_-]*`
	key := `(\[([0-9]+|"[^"\\]*")\])?`
	return regexp.MustCompile(`^(module\.` + id + key + `\.)*(` + id + `)\.` + id + key + `$`)
}()

// LiteralAddress reports whether an import block's to is one literal resource address.
func LiteralAddress(to string) bool {
	m := literalAddress.FindStringSubmatch(to)
	// A resource type is never module or data: those name a module call or a data source.
	return m != nil && m[4] != "module" && m[4] != "data" && !strings.Contains(to, "${") && !strings.Contains(to, "%{")
}

// CodeError is a code file the finder can't read, named by its base name.
type CodeError struct {
	File string
	Err  error
}

func (e *CodeError) Error() string { return e.File + ": " + e.Err.Error() }

// errUnterminated is a comment, string or heredoc that the file ends inside.
var errUnterminated = errors.New("unterminated comment, string or heredoc")

// FindImports lists the `import` blocks in the code files directly in dir, by file and line.
func FindImports(dir string) ([]ImportBlock, error) {
	names, err := codeFiles(dir)
	if err != nil {
		return nil, err
	}
	var blocks []ImportBlock
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		var found []ImportBlock
		if err == nil && strings.HasSuffix(name, ".json") {
			found, err = jsonImports(data)
		} else if err == nil {
			found, err = nativeImports(string(data))
		}
		if err != nil {
			return nil, &CodeError{File: name, Err: err}
		}
		for i := range found {
			found[i].File = name
		}
		blocks = append(blocks, found...)
	}
	sort.SliceStable(blocks, func(i, j int) bool { return blocks[i].File < blocks[j].File })
	return blocks, nil
}

// codeFiles lists the base names of the code files directly in dir that OpenTofu reads.
func codeFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	regular := map[string]bool{}
	for _, e := range entries {
		if e.Type().IsRegular() {
			regular[e.Name()] = true
		}
	}
	var names []string
	for _, e := range entries {
		name := e.Name()
		if regular[name] && isCode(name) && !regular[tofuTwin(name)] {
			names = append(names, name)
		}
	}
	return names, nil
}

// isCode reports whether OpenTofu reads a file of this name as native code.
func isCode(name string) bool {
	if strings.HasPrefix(name, ".") || strings.HasSuffix(name, "~") ||
		(strings.HasPrefix(name, "#") && strings.HasSuffix(name, "#")) {
		return false
	}
	for _, ext := range []string{".tf", ".tofu", ".tf.json", ".tofu.json"} {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

// tofuTwin is the .tofu (.tofu.json) file that takes the place of a .tf (.tf.json) file of
// this name, or "".
func tofuTwin(name string) string {
	if base, ok := strings.CutSuffix(name, ".tf"); ok {
		return base + ".tofu"
	}
	if base, ok := strings.CutSuffix(name, ".tf.json"); ok {
		return base + ".tofu.json"
	}
	return ""
}

// jsonImports finds the `import` blocks in JSON syntax: the top-level property "import", an
// object or an array of objects. A `to` that is not a string is recorded as "".
func jsonImports(data []byte) ([]ImportBlock, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	if t, err := dec.Token(); err != nil || t != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	var blocks []ImportBlock
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return nil, err
		}
		line := bytes.Count(data[:dec.InputOffset()], []byte("\n")) + 1
		var value json.RawMessage
		if err := dec.Decode(&value); err != nil {
			return nil, err
		}
		if key != "import" {
			continue
		}
		var bodies []map[string]json.RawMessage
		if err := json.Unmarshal(value, &bodies); err != nil {
			var one map[string]json.RawMessage
			if err := json.Unmarshal(value, &one); err != nil {
				return nil, errors.New("import is neither an object nor an array of objects")
			}
			bodies = append(bodies, one)
		}
		for _, body := range bodies {
			b := ImportBlock{Line: line}
			_ = json.Unmarshal(body["to"], &b.To)
			_, b.ForEach = body["for_each"]
			blocks = append(blocks, b)
		}
	}
	if _, err := dec.Token(); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("more than one JSON value")
	}
	return blocks, nil
}

// token is one token of native syntax.
type token struct {
	kind byte // 'i' identifier, 'n' newline, 'p' anything else
	text string
	line int
}

// tokens splits native syntax into tokens and checks that its brackets match.
func tokens(src string) ([]token, error) {
	var out []token
	var open []byte // the brackets not closed yet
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
		case c == '#' || strings.HasPrefix(src[i:], "//"):
			for i < len(src) && src[i] != '\n' {
				i++
			}
		case strings.HasPrefix(src[i:], "/*"):
			end := strings.Index(src[i+2:], "*/")
			if end < 0 {
				return nil, errUnterminated
			}
			line += strings.Count(src[i:i+2+end], "\n")
			i += end + 4
		case strings.HasPrefix(src[i:], "<<") && heredocMarker(src[i:]) != "":
			j := endOfHeredoc(src, i, heredocMarker(src[i:]))
			if j < 0 {
				return nil, errUnterminated
			}
			out = append(out, token{'h', src[i:j], line})
			line += strings.Count(src[i:j], "\n")
			i = j
		case c == '"':
			j := endOfString(src, i+1)
			if j < 0 {
				return nil, errUnterminated
			}
			out = append(out, token{'s', src[i:j], line})
			line += strings.Count(src[i:j], "\n")
			i = j
		case isIdentStart(c):
			j := i + 1
			for j < len(src) && isIdentPart(src[j]) {
				j++
			}
			out = append(out, token{'i', src[i:j], line})
			i = j
		default:
			switch c {
			case '{', '[', '(':
				open = append(open, c)
			case '}', ']', ')':
				if len(open) == 0 || closing[open[len(open)-1]] != c {
					return nil, fmt.Errorf("unmatched %q on line %d", c, line)
				}
				open = open[:len(open)-1]
			}
			out = append(out, token{'p', string(c), line})
			i++
		}
	}
	if len(open) > 0 {
		return nil, fmt.Errorf("unclosed %q", open[len(open)-1])
	}
	return out, nil
}

var closing = map[byte]byte{'{': '}', '[': ']', '(': ')'}

// heredocMarker is the marker of the heredoc that src starts with (`<<EOF` or `<<-EOF` and
// the end of the line), or "".
func heredocMarker(src string) string {
	rest := strings.TrimPrefix(strings.TrimPrefix(src, "<<"), "-")
	j := 0
	for j < len(rest) && isIdentPart(rest[j]) {
		j++
	}
	if j == 0 || !isIdentStart(rest[0]) {
		return ""
	}
	if after := strings.TrimPrefix(rest[j:], "\r"); after != "" && after[0] != '\n' {
		return ""
	}
	return rest[:j]
}

// endOfHeredoc is the index of the end of the line that ends the heredoc starting at i (a line
// holding only its marker), or -1 when no line does.
func endOfHeredoc(src string, i int, marker string) int {
	nl := strings.IndexByte(src[i:], '\n')
	if nl < 0 {
		return -1
	}
	for at := i + nl + 1; at < len(src); {
		end := strings.IndexByte(src[at:], '\n')
		if end < 0 {
			end = len(src) - at
		}
		if strings.TrimSpace(src[at:at+end]) == marker {
			return at + end
		}
		at += end + 1
	}
	return -1
}

// endOfString is the index after the quoted string whose contents start at i, templates
// included, or -1 when it is not terminated.
func endOfString(src string, i int) int {
	for i < len(src) {
		switch {
		case src[i] == '\\':
			i += 2
		case src[i] == '"':
			return i + 1
		case src[i] == '\n':
			return -1
		case strings.HasPrefix(src[i:], "$${") || strings.HasPrefix(src[i:], "%%{"):
			i += 3
		case strings.HasPrefix(src[i:], "${") || strings.HasPrefix(src[i:], "%{"):
			if i = endOfTemplate(src, i+2); i < 0 {
				return -1
			}
		default:
			i++
		}
	}
	return -1
}

// endOfTemplate is the index after the `}` that closes the template expression starting at i,
// or -1 when it is not closed.
func endOfTemplate(src string, i int) int {
	depth := 0
	for i < len(src) {
		switch src[i] {
		case '"':
			if i = endOfString(src, i+1); i < 0 {
				return -1
			}
			continue
		case '{':
			depth++
		case '}':
			if depth == 0 {
				return i + 1
			}
			depth--
		}
		i++
	}
	return -1
}

func isIdentStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isIdentPart(c byte) bool { return isIdentStart(c) || c == '-' || (c >= '0' && c <= '9') }

// nativeImports finds the top-level `import` blocks in native syntax.
func nativeImports(src string) ([]ImportBlock, error) {
	toks, err := tokens(src)
	if err != nil {
		return nil, err
	}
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
				// The expression runs to the end of the line, or of the last line of the
				// brackets it opens (they are balanced: tokens checked them).
				var expr strings.Builder
				nested := 0
				j := i + 2
				for ; j < len(toks) && (toks[j].kind != 'n' || nested > 0); j++ {
					switch toks[j].text {
					case "{", "[", "(":
						nested++
					case "}", "]", ")":
						nested--
					}
					if toks[j].kind != 'n' {
						expr.WriteString(toks[j].text)
					}
				}
				cur.To = expr.String()
				i = j - 1
			}
		}
		lineStart = false
	}
	return blocks, nil
}

// FindVariables lists the names of the inputs (`variable` blocks) declared in the native code
// files directly in dir.
func FindVariables(dir string) (map[string]bool, error) {
	names, err := codeFiles(dir)
	if err != nil {
		return nil, err
	}
	declared := map[string]bool{}
	for _, name := range names {
		if strings.HasSuffix(name, ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, &CodeError{File: name, Err: err}
		}
		toks, err := tokens(string(data))
		if err != nil {
			return nil, &CodeError{File: name, Err: err}
		}
		depth := 0
		for i, t := range toks {
			switch {
			case t.text == "{" || t.text == "[" || t.text == "(":
				depth++
			case t.text == "}" || t.text == "]" || t.text == ")":
				depth--
			case depth == 0 && t.kind == 'i' && t.text == "variable" && i+2 < len(toks) && toks[i+1].kind == 's' && toks[i+2].text == "{":
				declared[strings.Trim(toks[i+1].text, `"`)] = true
			}
		}
	}
	return declared, nil
}
