package stage

import (
	"fmt"
	"strings"
)

// summary is the run page section for a plan: the stage's name, whether it changes anything and
// in which modules, the state generation, and the plan's text. Four backticks, so triple
// backticks in the plan don't close the block.
func summary(stage string, changes bool, modules, generation, planText string) string {
	verdict := "none"
	if changes {
		verdict = "yes"
		if modules != "" {
			verdict += " (modules: " + strings.ReplaceAll(modules, ",", ", ") + ")"
		}
	}
	if !strings.HasSuffix(planText, "\n") {
		planText += "\n"
	}
	return fmt.Sprintf("## Stage %s\n\nChanges: %s\nState generation: %s\n\n````text\n%s````\n\n", stage, verdict, generation, planText)
}
