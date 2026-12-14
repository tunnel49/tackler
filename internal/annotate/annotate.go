// Package annotate writes GitHub Actions workflow commands whose message keeps every line, so
// that an upstream program's whole error reaches the run page, not only its first line, and
// code spans that keep a value whole on a run page.
package annotate

import (
	"fmt"
	"io"
	"strings"
)

// Error writes msg as one ::error:: annotation, its line breaks kept (escaped as GitHub's
// workflow commands require).
func Error(w io.Writer, msg string) {
	fmt.Fprintln(w, "::error::"+Escape(strings.TrimRight(msg, "\n")))
}

// Escape is msg with the characters a workflow command's message must escape.
func Escape(msg string) string {
	return strings.NewReplacer("%", "%25", "\r", "%0D", "\n", "%0A").Replace(msg)
}

// Span puts s in a Markdown code span, a backtick in s answered with a longer fence.
func Span(s string) string {
	if !strings.Contains(s, "`") {
		return "`" + s + "`"
	}
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	fence := strings.Repeat("`", longest+1)
	return fence + " " + s + " " + fence
}
