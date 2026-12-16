# The rename note of the scenario "A rename with its note renames in place"
# (openspec/specs/github-labels/spec.md), not stage code: the harness
# plants it in the stage copy as maintenance.tf, with tackler-proof-and-loom.labels.yaml, after the
# first apply. It maps the old entry to the new one, as tofu/2-workloads/maintenance.tf shows.

# 2026-12-14: label tackler:smoke renamed to tackler:proof
moved {
  from = module.labels.github_label.this["tackler/tackler:smoke"]
  to   = module.labels.github_label.this["tackler/tackler:proof"]
}
