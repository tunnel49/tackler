package citrack

import (
	"regexp"
	"strings"
)

// block is a top-level block of a .tf file: its kind (resource, moved, …), the 1-based lines
// it starts and ends on, and its lines with comments taken out (code).
type block struct {
	kind      string
	line, end int
	code      []string
}

// header matches a line that starts a block: its kind, any labels, then the opening brace.
var header = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_-]*)(?:\s+(?:"[^"]*"|[A-Za-z_][A-Za-z0-9_-]*))*\s*\{`)

// heredoc matches the start of a heredoc in code: its marker.
var heredoc = regexp.MustCompile(`<<-?([A-Za-z_][A-Za-z0-9_]*)\s*$`)

// scanner keeps what a line leaves open for the next: a /* comment, a heredoc, the brace depth.
type scanner struct {
	depth     int
	inComment bool
	marker    string
}

// code returns l with its comments taken out, and moves the scanner past it.
func (s *scanner) code(l string) string {
	if s.marker != "" {
		if strings.TrimSpace(l) == s.marker {
			s.marker = ""
		}
		return l
	}
	var out strings.Builder
	inString := false
	for i := 0; i < len(l); i++ {
		c := l[i]
		switch {
		case s.inComment:
			if strings.HasPrefix(l[i:], "*/") {
				s.inComment = false
				i++
			}
			continue
		case inString:
			out.WriteByte(c)
			if c == '\\' && i+1 < len(l) {
				i++
				out.WriteByte(l[i])
			} else if c == '"' {
				inString = false
			}
			continue
		case c == '"':
			inString = true
		case c == '#' || strings.HasPrefix(l[i:], "//"):
			i = len(l)
			continue
		case strings.HasPrefix(l[i:], "/*"):
			s.inComment = true
			i++
			continue
		case c == '{':
			s.depth++
		case c == '}':
			s.depth--
		}
		out.WriteByte(c)
	}
	code := out.String()
	if m := heredoc.FindStringSubmatch(code); m != nil {
		s.marker = m[1]
	}
	return code
}

// scan finds the top-level blocks of a file's lines, and the 1-based lines outside any block
// that hold code (stray).
func scan(lines []string) (blocks []block, stray []int) {
	var s scanner
	var open *block
	for i, l := range lines {
		top := s.depth == 0 && s.marker == ""
		code := s.code(l)
		if top {
			if m := header.FindStringSubmatch(strings.TrimSpace(code)); m != nil {
				blocks = append(blocks, block{kind: m[1], line: i + 1})
				open = &blocks[len(blocks)-1]
			} else if strings.TrimSpace(code) != "" {
				stray = append(stray, i+1)
			}
		}
		if open != nil {
			open.code = append(open.code, code)
			if s.depth <= 0 {
				open.end = i + 1
				open = nil
				s.depth = 0
			}
		}
	}
	return blocks, stray
}

// outside reports, for each line of a file (1-based, and one past the last), whether the line
// starts outside any block, comment or heredoc: outside[n-1] for line n.
func outside(lines []string) []bool {
	var s scanner
	out := make([]bool, 0, len(lines)+1)
	for _, l := range lines {
		out = append(out, s.depth == 0 && s.marker == "" && !s.inComment)
		s.code(l)
	}
	return append(out, s.depth == 0 && s.marker == "" && !s.inComment)
}
