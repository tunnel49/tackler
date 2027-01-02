# State maintenance of stage 2 (spec state-maintenance): only import, moved and removed blocks,
# each with a comment directly above it whose first line is "# YYYY-MM-DD: <why>". A pull
# request that changes only maintenance.tf files is a maintenance pull request: ci checks that it
# only adds whole blocks and skips the build and the acceptance tests. A block tied to a code
# change (a rename) goes in the same, normal, pull request as the change. removed blocks say
# lifecycle { destroy = false }: they forget an object, never destroy it.
#
# Renames. Labels are keyed by "<repository>/<name>" (modules/labels), so renaming one in
# config/github/labels.yaml changes its key, and without a moved block OpenTofu deletes the old
# label (taking it off every issue) and creates a new one. Add a block in the same change as the
# rename; the label is then renamed in place and issues keep it.
# tests/behaviour/stages/labels_test.go covers the rename.
#
# # 2026-12-14: label tackler:smoke renamed to tackler:canary
# moved {
#   from = module.labels.github_label.this["tackler/tackler:smoke"]
#   to   = module.labels.github_label.this["tackler/tackler:canary"]
# }

# 2026-12-22: the live Weave project, set up by loom's planning, is taken into stage 2 (tackler#287)
import {
  to = module.planning.github_project.this["weave"]
  id = "2"
}

# 2026-12-22: the live Weave project's Status options are taken into stage 2 (tackler#299)
import {
  to = module.planning.github_project_status_options.this["weave"]
  id = "2"
}

# 2026-12-22: the live Weave project's view Board is taken into stage 2 (tackler#299)
import {
  to = module.planning.github_project_view.this["weave/board"]
  id = "2/3"
}

# 2026-12-22: the live Weave project's view By type is taken into stage 2 (tackler#299), and
# replaced once: GitHub doesn't show that it is grouped by the issue type
import {
  to = module.planning.github_project_view.this["weave/by-type"]
  id = "2/14"
}

# 2026-12-23: loom-e2e's live ruleset loom-main, set up by loom's repo-setup, is taken into stage 2
# (tackler#325); the rules the organization's ruleset holds too are removed from it
import {
  to = module.repos.github_repository_ruleset.this["loom-e2e/loom-main"]
  id = "loom-e2e/29102460"
}

# 2026-12-23: loom's live ruleset loom-main, set up by loom's repo-setup, is taken into stage 2
# (tackler#332); the rules the organization's ruleset holds too are removed from it
import {
  to = module.repos.github_repository_ruleset.this["loom/loom-main"]
  id = "loom/29102370"
}

# 2026-12-23: loom's live ruleset backup, set up by loom's repo-setup, is taken into stage 2
# (tackler#332), unchanged
import {
  to = module.repos.github_repository_ruleset.this["loom/backup"]
  id = "loom/29148555"
}

# 2026-12-23: temple's live ruleset loom-main, set up by loom's repo-setup, is taken into stage 2
# (tackler#332); the rules the organization's ruleset holds too are removed from it
import {
  to = module.repos.github_repository_ruleset.this["temple/loom-main"]
  id = "temple/29215024"
}

# 2026-12-23: temple's live ruleset backup, set up by loom's repo-setup, is taken into stage 2
# (tackler#332), unchanged
import {
  to = module.repos.github_repository_ruleset.this["temple/backup"]
  id = "temple/29215025"
}

# 2026-12-25: the repository recordings is renamed to starling (tackler#405), in place
moved {
  from = module.repos.github_repository.this["recordings"]
  to   = module.repos.github_repository.this["starling"]
}

# 2026-12-25: its settings go with it (tackler#405); they are sent again under the new name
moved {
  from = module.repos.github_repository_settings.this["recordings"]
  to   = module.repos.github_repository_settings.this["starling"]
}

# 2026-12-27: the live issue type Theme, set up by loom's planning, is taken into stage 2
# (tackler#436), unchanged
import {
  to = module.planning.github_issue_type.this["theme"]
  id = "Theme"
}

# 2026-12-27: the live issue type Capture, set up by loom's planning, is taken into stage 2
# (tackler#436), unchanged
import {
  to = module.planning.github_issue_type.this["capture"]
  id = "Capture"
}

# 2026-12-27: the live issue type Proposal, set up by loom's planning, is taken into stage 2
# (tackler#436), unchanged
import {
  to = module.planning.github_issue_type.this["proposal"]
  id = "Proposal"
}

# 2026-12-27: the live issue type Story, set up by loom's planning, is taken into stage 2
# (tackler#436), unchanged
import {
  to = module.planning.github_issue_type.this["story"]
  id = "Story"
}

# 2026-12-27: the live issue type Bug, set up by loom's planning, is taken into stage 2
# (tackler#436), unchanged
import {
  to = module.planning.github_issue_type.this["bug"]
  id = "Bug"
}

# 2026-12-27: the live issue type Task, set up by loom's planning, is taken into stage 2
# (tackler#436), unchanged
import {
  to = module.planning.github_issue_type.this["task"]
  id = "Task"
}

# 2026-12-27: the live issue type Goal, set up by loom's planning, is taken into stage 2
# (tackler#436), and turned off
import {
  to = module.planning.github_issue_type.this["goal"]
  id = "Goal"
}

# 2026-12-28: loom's label "⭐focus", made by hand so that it could be used at once, is taken into
# stage 2 (tackler#458), unchanged
import {
  to = module.labels.github_label.this["loom/⭐focus"]
  id = "loom/⭐focus"
}

# 2026-12-29: loom's label "needs-approval", made by hand so that it could be used at once, is taken into
# stage 2 (tackler#479), unchanged
import {
  to = module.labels.github_label.this["loom/needs-approval"]
  id = "loom/needs-approval"
}

# 2026-12-29: dialekt's label "needs-approval", made by hand as loom's, is taken into stage 2
# (tackler#479), unchanged
import {
  to = module.labels.github_label.this["dialekt/needs-approval"]
  id = "dialekt/needs-approval"
}

# 2026-12-29: tackler's live environment plan, set by hand, is taken into stage 2 (tackler#476),
# unchanged
import {
  to = module.repos.github_repository_environment.this["tackler/plan"]
  id = "tackler/plan"
}

# 2026-12-29: tackler's live environment apply, set by hand, is taken into stage 2 (tackler#476),
# unchanged
import {
  to = module.repos.github_repository_environment.this["tackler/apply"]
  id = "tackler/apply"
}

# 2026-12-29: tackler's live environment app-import, set by hand, is taken into stage 2 (tackler#476),
# unchanged
import {
  to = module.repos.github_repository_environment.this["tackler/app-import"]
  id = "tackler/app-import"
}

# 2026-12-30: loom's live environment repo-setup, set by hand, is taken into stage 2 (tackler#324),
# unchanged
import {
  to = module.repos.github_repository_environment.this["loom/repo-setup"]
  id = "loom/repo-setup"
}

# 2026-12-30: loom's live environment planning, set by hand, is taken into stage 2 (tackler#324),
# unchanged
import {
  to = module.repos.github_repository_environment.this["loom/planning"]
  id = "loom/planning"
}

# 2026-12-30: loom's live environment readonly, set by hand, is taken into stage 2 (tackler#324),
# unchanged
import {
  to = module.repos.github_repository_environment.this["loom/readonly"]
  id = "loom/readonly"
}

# 2026-12-30: loom's live environment github-pages, set by hand, is taken into stage 2 (tackler#324),
# unchanged
import {
  to = module.repos.github_repository_environment.this["loom/github-pages"]
  id = "loom/github-pages"
}

# 2026-12-30: loom's live environment prepare, set by hand, is taken into stage 2 (tackler#324),
# and limited to main
import {
  to = module.repos.github_repository_environment.this["loom/prepare"]
  id = "loom/prepare"
}

# 2026-12-30: loom's live environment act, set by hand, is taken into stage 2 (tackler#324),
# and limited to main
import {
  to = module.repos.github_repository_environment.this["loom/act"]
  id = "loom/act"
}

# 2026-12-30: loom's live environment finalize, set by hand, is taken into stage 2 (tackler#324),
# and limited to main
import {
  to = module.repos.github_repository_environment.this["loom/finalize"]
  id = "loom/finalize"
}

# 2026-12-30: loom's live environment build, set by hand, is taken into stage 2 (tackler#324),
# and limited to main
import {
  to = module.repos.github_repository_environment.this["loom/build"]
  id = "loom/build"
}
