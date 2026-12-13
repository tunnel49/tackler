// Package annotate writes GitHub Actions workflow commands whose message keeps every line, so
// that an upstream program's whole error reaches the run page, not only its first line.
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
