package stage

import (
	"slices"
	"strings"
)

// untaintSettings reads the Plan run's untaint inputs (UNTAINT_STAGE and UNTAINT, design.md
// Decision 3 of sealed-untaint): the stage to untaint in ("" when empty or none), the addresses
// to untaint, in the order given, and every problem with them.
func untaintSettings(get func(string) string) (string, []string, []string) {
	stage := get("UNTAINT_STAGE")
	if stage == "none" {
		stage = ""
	}
	var problems []string
	if stage != "" && !slices.Contains(stages, stage) {
		problems = append(problems, "unknown stage "+stage+" to untaint in (UNTAINT_STAGE)")
	}
	addresses := strings.Fields(get("UNTAINT"))
	for _, a := range addresses {
		if !LiteralAddress(a) {
			problems = append(problems, a+" is not a resource address (UNTAINT), such as google_cloud_run_v2_service.tackler")
		}
	}
	return stage, addresses, problems
}
