package stage

import "slices"

// untaintSettings reads the Plan run's untaint inputs (UNTAINT_STAGE and UNTAINT, design.md
// Decision 3 of sealed-untaint): the stage to untaint in ("" when empty or none), and every
// problem with them.
func untaintSettings(get func(string) string) (string, []string) {
	stage := get("UNTAINT_STAGE")
	if stage == "none" {
		stage = ""
	}
	var problems []string
	if stage != "" && !slices.Contains(stages, stage) {
		problems = append(problems, "unknown stage "+stage+" to untaint in (UNTAINT_STAGE)")
	}
	return stage, problems
}
