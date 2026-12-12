package stage

import (
	"fmt"
	"slices"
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

// toApply is the run page's last section: the stage to apply, what the next run plans, and
// the plan ID of its seal, with how to apply it and while it holds (planned at commit).
func toApply(p planned, id, commit string) string {
	if !p.changes {
		return toApplyStage(p)
	}
	return toApplyStage(p) + fmt.Sprintf("\nPlan ID: `%s`\n\n"+
		"To apply it, start Setup · Apply with this plan ID. Starting that run is the approval.\n"+
		"The plan ID holds only while main is at %s, and for one day. After that, run Setup · Plan again.\n", id, commit[:12])
}

// toApplyStage is the stage to apply and what the next run plans.
func toApplyStage(p planned) string {
	if !p.changes {
		return "## Nothing to apply\n\nNo stage has changes.\n"
	}
	at := slices.Index(stages, p.stage)
	rest := stages[at+1:]
	if len(rest) == 0 {
		modules := strings.ReplaceAll(p.modules, ",", ", ")
		if modules == "" {
			modules = "none"
		}
		return fmt.Sprintf("## Stage to apply: %s\n\nModules that need write access at Apply: %s\n", p.stage, modules)
	}
	return fmt.Sprintf("## Stage to apply: %s\n\nNot planned: %s. The next Plan run plans them, after %s is applied.\n",
		p.stage, strings.Join(rest, ", "), p.stage)
}
