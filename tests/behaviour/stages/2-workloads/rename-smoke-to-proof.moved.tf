# The rename note of the scenario "A rename with its note renames in place"
# (openspec/changes/stage-2-labels/specs/github-labels/spec.md), not stage code: the harness
# plants it in the stage copy as moved.tf, with tackler-proof-and-loom.labels.yaml, after the
# first apply. It maps the old entry to the new one, as main's tofu/2-workloads/moved.tf shows.
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
