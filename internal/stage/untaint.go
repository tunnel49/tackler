package stage

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/tunnel49/tackler/internal/run"
)

// untaint clears OpenTofu's taint on the object at address in stage's state
// (openspec/specs/stage-untaint).
func (j job) untaint(stage, address string, env []string, stdout, stderr io.Writer) int {
	if !LiteralAddress(address) || strings.ContainsFunc(address, unicode.IsSpace) {
		return stop(stderr, "the address "+address+" is not a resource address (such as google_cloud_run_v2_service.tackler)")
	}
	if !j.known(stage) {
		return stop(stderr, "unknown stage "+stage)
	}
	dir := filepath.Join("tofu", stage)
	res, err := j.run(run.Command{Name: "tofu", Args: []string{"untaint", "-no-color", address}, Dir: dir, Stderr: stderr})
	if f := res.Failed(err); f != nil {
		return stop(stderr, "tofu untaint failed for stage "+stage+": "+f.Error())
	}
	fmt.Fprintf(stdout, "%s in stage %s is no longer tainted; run Setup · Plan to see what is left.\n", address, stage)
	return 0
}
