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
	for i, a := range addresses {
		if !LiteralAddress(a) {
			problems = append(problems, a+" is not a resource address (UNTAINT), such as google_cloud_run_v2_service.tackler")
		} else if slices.Index(addresses, a) < i && slices.Index(addresses[i+1:], a) < 0 {
			problems = append(problems, a+" is given twice (UNTAINT)")
		}
	}
	if (stage == "") != (len(addresses) == 0) {
		problems = append(problems, "an untaint needs both a stage and the addresses to untaint (UNTAINT_STAGE and UNTAINT)")
	}
	return stage, addresses, problems
}
