package stage

import (
	"fmt"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/annotate"
	"github.com/tunnel49/tackler/internal/importdesc"
	"github.com/tunnel49/tackler/internal/planid"
)

// summary is the run page section for a plan: the stage's name, whether it changes anything and
// in which modules, the state generation, the objects Apply will untaint and import, if any, and
// the plan's text. Four backticks, so triple backticks in the plan don't close the block.
func summary(p planned) string {
	verdict := "none"
	switch {
	case p.untaintOnly && p.importOnly:
		verdict = "untaint and import only"
	case p.importOnly:
		verdict = "import only"
	case p.untaintOnly:
		verdict = "untaint only"
	case p.moveOnly:
		verdict = "state move only"
	case p.changes:
		verdict = "yes"
		if p.modules != "" {
			verdict += " (modules: " + strings.ReplaceAll(p.modules, ",", ", ") + ")"
		}
	}
	planText := p.text
	if !strings.HasSuffix(planText, "\n") {
		planText += "\n"
	}
	var untaint strings.Builder
	if len(p.untaint) > 0 {
		untaint.WriteString("Objects Apply will untaint:\n")
		for _, a := range p.untaint {
			untaint.WriteString("- " + annotate.Span(a) + "\n")
		}
		untaint.WriteString("\n")
	}
	if len(p.imports) > 0 {
		untaint.WriteString("Objects Apply will import:\n")
		for _, d := range p.imports {
			untaint.WriteString("- " + annotate.Span(d.To) + " (ID " + annotate.Span(d.ID) + ")\n")
		}
		untaint.WriteString("\n")
	}
	if p.move != nil {
		untaint.WriteString("State moves from " + p.move.From + " to " + p.move.To + "\n\n")
	}
	return fmt.Sprintf("## Stage %s\n\nChanges: %s\nState generation: %s\n\n%s````text\n%s````\n\n", p.stage, verdict, p.generation, untaint.String(), planText)
}

// toApply is the run page's last section: the stage to apply, what the next run plans, the
// modules stage 2 left out, the keys to make first (due), and the plan ID of its seal, alone in its own code block (github.com
// gives it a copy button), with how to apply it and while it holds (planned from the files of the git tree).
// The link goes to Setup · Apply's workflow page, from the repository's address (GitHub can't
// fill in a dispatch input from a URL, so the ID is pasted there). A branch's plan is applied after
// the merge, which starts no Plan; if main then has other files, or an Apply changed the state, a
// Plan started by hand on main has the plan ID to use.
func toApply(p planned, left []LeftOut, due []dueKey, id, tree string, cfg config) string {
	stage := toApplyStage(p)
	if len(left) > 0 {
		var names []string
		for _, m := range left {
			names = append(names, m.Module)
		}
		stage += "Left out until their Apps are ready: " + strings.Join(names, ", ") + "\n"
	}
	if !p.changes {
		return stage
	}
	stage += makeFirst(p.stage, due)
	first, otherwise := "", "After that, run Setup · Plan again."
	if cfg.ref != "refs/heads/main" {
		first, otherwise = "merge this branch first, then ", "If Apply refuses it, start Setup · Plan on main and use its plan ID."
	}
	return stage + fmt.Sprintf("\nPlan ID:\n\n```\n%s\n```\n\n"+
		"To apply it, %s[start Setup · Apply](%s/%s/actions/workflows/apply.yaml) with this plan ID. Starting that run is the approval.\n"+
		"The plan ID holds only while main has the files planned here (git tree %s), and for seven days. %s\n",
		id, first, cfg.server, cfg.repository, planid.Short(tree), otherwise)
}

// toApplyStage is the stage to apply and what the next run plans.
func toApplyStage(p planned) string {
	if !p.changes {
		return "## Nothing to apply\n\nNo stage has changes.\n"
	}
	section := "## Stage to apply: " + p.stage + "\n\n"
	if p.stage == githubStage {
		modules := strings.ReplaceAll(p.modules, ",", ", ")
		if modules == "" {
			modules = "none"
		}
		section += "Modules that need write access at Apply: " + modules + "\n"
	}
	if rest := stages[slices.Index(stages, p.stage)+1:]; len(rest) > 0 {
		section += fmt.Sprintf("Not planned: %s. The next Plan run plans them, after %s is applied.\n", strings.Join(rest, ", "), p.stage)
	}
	return section
}

// notApplied is the run page section for plans that differ: each object and output by name,
// with its action in each plan and the top-level names of the attributes that differ; never a
// value. untainted are the objects Apply untainted before the plans were compared, if any;
// recorded says whether the state now records the live objects.
func notApplied(stage string, diffs []Difference, untainted []string, recorded bool) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Stage %s: not applied\n\n", stage)
	b.WriteString("Apply planned again against the live objects, and that plan proposes other changes than the plan you approved. Nothing was applied, and no live object was changed.\n\n")
	b.WriteString("| Object | Approved plan | New plan | Attributes that differ |\n|---|---|---|---|\n")
	for _, d := range diffs {
		object := code(d.Object)
		if name, ok := strings.CutPrefix(d.Object, "output "); ok {
			object = "output " + code(name)
		}
		var attrs []string
		for _, a := range d.Attributes {
			attrs = append(attrs, code(a))
		}
		row := "| " + strings.Join([]string{object, d.Approved, d.New, strings.Join(attrs, ", ")}, " | ")
		b.WriteString(strings.TrimRight(row, " ") + " |\n") // an empty last cell is "| |"
	}
	b.WriteString("\n")
	if len(untainted) > 0 {
		fmt.Fprintf(&b, "Untainted before the plans were compared: %s. The state has changed: run Setup · Plan again.\n\n", strings.Join(untainted, ", "))
	}
	if recorded {
		b.WriteString("The state now records the live objects as Apply read them, so this plan ID can't be applied. " +
			"Run Setup · Plan again: its plan shows the change they need, and its plan ID is the one to apply.\n\n")
	} else {
		b.WriteString("Recording the live objects in the state failed (the log holds OpenTofu's error), so the state may not have been updated. Run Setup · Plan again.\n\n")
	}
	return b.String()
}

// differencesLog is the log's list of the differences, one line each, as on the run page: the
// object (or output), its action in each plan and the names of the attributes that differ;
// never a value.
func differencesLog(stage string, diffs []Difference) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Stage %s: the new plan differs from the approved plan in:\n", stage)
	for _, d := range diffs {
		fmt.Fprintf(&b, "  %s: approved plan %s, new plan %s", d.Object, d.Approved, d.New)
		if len(d.Attributes) > 0 {
			b.WriteString("; attributes that differ: " + strings.Join(d.Attributes, ", "))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// code puts s in a Markdown code span that holds in a table cell: | escaped, and a backtick
// in s answered with a longer fence.
func code(s string) string {
	return annotate.Span(strings.ReplaceAll(s, "|", `\|`))
}

// applied is the run page section for a stage that was applied, with the objects it
// imported, if any.
func applied(stage string, imported []importdesc.Description) string {
	var b strings.Builder
	b.WriteString("## Stage " + stage + ": applied\n\n" +
		"Apply's own plan of the live objects proposed the same changes as the approved plan, and was applied.\n\n")
	if len(imported) > 0 {
		b.WriteString("Imported:\n")
		for _, d := range imported {
			b.WriteString("- " + annotate.Span(d.To) + " (ID " + annotate.Span(d.ID) + ")\n")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// untainted is the run page section for the objects Apply untainted before its new plan.
func untainted(stage string, addresses []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Stage %s: untainted\n\nApply untainted the objects the approved plan names, before planning again:\n\n", stage)
	for _, a := range addresses {
		b.WriteString("- " + annotate.Span(a) + "\n")
	}
	b.WriteString("\n")
	return b.String()
}

// wereUntainted says that the objects at addresses were untainted.
func wereUntainted(addresses []string) string {
	if len(addresses) == 1 {
		return addresses[0] + " was untainted"
	}
	return strings.Join(addresses, ", ") + " were untainted"
}

// notImported is the run page section for objects to import that differ from their
// descriptions: each object, its description and the names of the attributes that differ;
// never a value.
func notImported(stage string, live []LiveDifference) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Stage %s: not applied\n\n", stage)
	b.WriteString("Apply's new plan read the objects to import, and they differ from their descriptions. Nothing was applied, nothing was imported, and the live objects were not recorded in the state.\n\n")
	b.WriteString("| Object | Description | Attributes that differ |\n|---|---|---|\n")
	for _, d := range live {
		names := make([]string, len(d.Attributes))
		for i, a := range d.Attributes {
			names[i] = code(a)
		}
		fmt.Fprintf(&b, "| %s | %s | %s |\n", code(d.Object), code(d.Description), strings.Join(names, ", "))
	}
	b.WriteString("\n")
	return b.String()
}
