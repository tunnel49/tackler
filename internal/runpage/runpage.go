// Package runpage writes a run's summary (its run page, GITHUB_STEP_SUMMARY) and puts the same
// content in the run's log as plain text lines (spec run-log), so nothing lives only on the
// run page.
package runpage

import (
	"crypto/rand"
	"encoding/hex"
	"io"
	"os"
	"regexp"
	"strings"
)

// Append writes the Markdown section's log copy to log (Log), then appends the section to the
// file at path. The log copy comes first: when the run page can't be written, the log still
// holds it.
func Append(path string, log io.Writer, markdown string) error {
	if err := Log(log, markdown); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	_, err = f.WriteString(markdown)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// Log writes the Markdown section's plain text (Text) to log, fenced by ::stop-commands:: with
// a token of its own, so the runner reads no line of it as a workflow command.
func Log(log io.Writer, markdown string) error {
	token := make([]byte, 16)
	if _, err := rand.Read(token); err != nil {
		return err
	}
	resume := "tackler-" + hex.EncodeToString(token)
	_, err := io.WriteString(log, "::stop-commands::"+resume+"\n"+Text(markdown)+"::"+resume+"::\n")
	return err
}

var (
	heading = regexp.MustCompile(`^#{1,6} +`)
	fence   = regexp.MustCompile("^(`{3,})")
	link    = regexp.MustCompile(`\[([^\]]*)\]\(([^)\s]*)\)`)
	divider = regexp.MustCompile(`^\|(\s*:?-+:?\s*\|)+\s*$`)
)

// Text is the Markdown Tackler writes on run pages as plain text lines: a heading as its text,
// a fenced code block as its lines indented by two spaces, a table's row as one line naming
// each column (`Column: value`, joined by "; ", empty cells left out, the divider dropped), a
// code span as its text and a link as its text and address.
func Text(markdown string) string {
	var b strings.Builder
	var open string      // the fence of the code block the line is in, if any
	var columns []string // the header of the table the line is in, if any
	lines := strings.SplitAfter(markdown, "\n")
	for _, raw := range lines {
		if raw == "" {
			continue
		}
		l := strings.TrimSuffix(raw, "\n")
		if open == "" && strings.HasPrefix(l, "|") {
			cells := cellsOf(l)
			switch {
			case columns == nil:
				columns = cells
			case !divider.MatchString(l):
				b.WriteString(row(columns, cells) + "\n")
			}
			continue
		}
		columns = nil
		switch {
		case open != "":
			if strings.TrimRight(l, " ") == open {
				open = ""
				continue
			}
			b.WriteString("  " + l + "\n")
			continue
		case fence.MatchString(l):
			open = fence.FindString(l)
			continue
		case heading.MatchString(l):
			l = heading.ReplaceAllString(l, "")
		}
		b.WriteString(inline(l) + "\n")
	}
	return b.String()
}

// inline is a line's text with its code spans and links as plain text. A code span keeps its
// content as it is; a link outside one becomes "text (address)".
func inline(l string) string {
	var b strings.Builder
	for l != "" {
		i := strings.IndexByte(l, '`')
		if i < 0 {
			b.WriteString(link.ReplaceAllString(l, "$1 ($2)"))
			break
		}
		b.WriteString(link.ReplaceAllString(l[:i], "$1 ($2)"))
		n := len(l[i:]) - len(strings.TrimLeft(l[i:], "`"))
		ticks := l[i : i+n]
		rest := l[i+n:]
		end := closing(rest, n)
		if end < 0 { // no closing fence: the backticks are text
			b.WriteString(ticks)
			l = rest
			continue
		}
		content := rest[:end]
		if len(content) > 1 && content[0] == ' ' && content[len(content)-1] == ' ' && strings.Trim(content, " ") != "" {
			content = content[1 : len(content)-1]
		}
		b.WriteString(content)
		l = rest[end+n:]
	}
	return b.String()
}

// closing is where a run of exactly n backticks starts in s, or -1.
func closing(s string, n int) int {
	for i := 0; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] == '`' {
			j++
		}
		if j-i == n {
			return i
		}
		i = j
	}
	return -1
}

// cellsOf is a table row's cells, as plain text: split at each | that isn't escaped as \|.
func cellsOf(l string) []string {
	l = strings.TrimSpace(l)
	l = strings.TrimPrefix(l, "|")
	if strings.HasSuffix(l, "|") && !strings.HasSuffix(l, `\|`) {
		l = l[:len(l)-1]
	}
	var cells []string
	var cell strings.Builder
	for i := 0; i < len(l); i++ {
		switch {
		case l[i] == '\\' && i+1 < len(l) && l[i+1] == '|':
			cell.WriteByte('|')
			i++
		case l[i] == '|':
			cells = append(cells, inline(strings.TrimSpace(cell.String())))
			cell.Reset()
		default:
			cell.WriteByte(l[i])
		}
	}
	return append(cells, inline(strings.TrimSpace(cell.String())))
}

// row is a table row as one line: each non-empty cell named by its column.
func row(columns, cells []string) string {
	var parts []string
	for i, c := range cells {
		if c == "" {
			continue
		}
		if i < len(columns) && columns[i] != "" {
			c = columns[i] + ": " + c
		}
		parts = append(parts, c)
	}
	return strings.Join(parts, "; ")
}
