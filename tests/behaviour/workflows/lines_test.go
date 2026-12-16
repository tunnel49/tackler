// The workflow tests' line reader, shared by every workflow's tests: it reads a workflow as
// text, with the standard library only, and knows YAML keys, indentation and list items, enough
// for a GitHub workflow written in block style.
package workflows_test

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// line is one meaningful line of the file.
type line struct {
	n      int    // line number, from 1
	indent int    // column of the content (after "- " for a list item)
	item   bool   // the line starts a list item
	key    string // "" when the content is not `key:` or `key: value`
	value  string // the value after `key:`, comments removed, unquoted
	text   string // the content, comments removed
}

var keyRE = regexp.MustCompile(`^([A-Za-z0-9_.-]+):(\s+|$)`)

// stripComment removes a trailing ` # comment` that is not inside quotes.
func stripComment(s string) string {
	inSingle, inDouble := false, false
	for i, r := range s {
		switch {
		case r == '\'' && !inDouble:
			inSingle = !inSingle
		case r == '"' && !inSingle:
			inDouble = !inDouble
		case r == '#' && !inSingle && !inDouble && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t'):
			return strings.TrimRight(s[:i], " \t")
		}
	}
	return strings.TrimRight(s, " \t")
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"' || v[0] == '\'' && v[len(v)-1] == '\'') {
		return v[1 : len(v)-1]
	}
	return v
}

// read reads .github/workflows/<workflow>, failing the test when it doesn't exist.
func read(t *testing.T, workflow string) (string, []line) {
	t.Helper()
	path := filepath.Join("..", "..", "..", ".github", "workflows", workflow)
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf(".github/workflows/%s can't be read: %v", workflow, err)
	}
	text := string(data)
	var lines []line
	for i, raw := range strings.Split(text, "\n") {
		content := strings.TrimLeft(raw, " ")
		indent := len(raw) - len(content)
		content = stripComment(content)
		if content == "" || strings.HasPrefix(content, "#") {
			continue
		}
		l := line{n: i + 1, indent: indent}
		for strings.HasPrefix(content, "- ") || content == "-" {
			l.item = true
			trimmed := strings.TrimLeft(strings.TrimPrefix(content, "-"), " ")
			l.indent += len(content) - len(trimmed)
			content = trimmed
		}
		l.text = content
		if m := keyRE.FindStringSubmatch(content); m != nil {
			l.key = m[1]
			l.value = unquote(strings.TrimSpace(content[len(m[0]):]))
		}
		lines = append(lines, l)
	}
	return text, lines
}

// children are the lines inside lines[i]'s block: those after it that are indented deeper
// (a list item's indentation is that of its content, after "- ").
func children(lines []line, i int) []line {
	var out []line
	for _, l := range lines[i+1:] {
		if l.indent <= lines[i].indent {
			break
		}
		out = append(out, l)
	}
	return out
}

// direct are the children at the block's first (shallowest) indentation.
func direct(block []line) []line {
	if len(block) == 0 {
		return nil
	}
	min := block[0].indent
	for _, l := range block {
		if l.indent < min {
			min = l.indent
		}
	}
	var out []line
	for _, l := range block {
		if l.indent == min {
			out = append(out, l)
		}
	}
	return out
}

// topLevel is the index of the top-level key, or -1.
func topLevel(lines []line, key string) int {
	for i, l := range lines {
		if l.indent == 0 && l.key == key {
			return i
		}
	}
	return -1
}

// step is one entry of a job's steps.
type step struct {
	start int    // line number of its first line
	lines []line // all its lines, the first one included
}

// field is the step's value for key, with its block's lines appended for a multi-line value.
func (s step) field(key string) (string, bool) {
	top := s.lines[0].indent
	for i, l := range s.lines {
		if l.indent != top || l.key != key {
			continue
		}
		v := l.value
		for _, c := range s.lines[i+1:] {
			if c.indent <= top {
				break
			}
			v += "\n" + c.text
		}
		return v, true
	}
	return "", false
}

// with is the value of key inside the step's `with:` block.
func (s step) with(key string) (string, bool) {
	top := s.lines[0].indent
	in := false
	for _, l := range s.lines {
		if l.indent == top {
			in = l.key == "with"
			continue
		}
		if in && l.key == key {
			return l.value, true
		}
	}
	return "", false
}

// job are the lines inside the job name of the workflow's top-level jobs:, failing the test when
// there is no such job.
func job(t *testing.T, lines []line, name string) []line {
	t.Helper()
	jobs := topLevel(lines, "jobs")
	if jobs >= 0 {
		for _, j := range direct(children(lines, jobs)) {
			if j.key != name {
				continue
			}
			for i, l := range lines {
				if l.n == j.n {
					return children(lines, i)
				}
			}
		}
	}
	t.Errorf("the workflow has no job %s", name)
	return nil
}

// steps are every step of every job, in file order.
func steps(lines []line) []step {
	var out []step
	for i, l := range lines {
		if l.key != "steps" {
			continue
		}
		block := children(lines, i)
		var cur *step
		itemIndent := -1
		for _, c := range block {
			if c.item && (itemIndent < 0 || c.indent == itemIndent) {
				itemIndent = c.indent
				out = append(out, step{start: c.n})
				cur = &out[len(out)-1]
			}
			if cur != nil {
				cur.lines = append(cur.lines, c)
			}
		}
	}
	return out
}

func keys(ls []line) []string {
	var out []string
	for _, l := range ls {
		k := l.key
		if k == "" {
			k = l.text
		}
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
