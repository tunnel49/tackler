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
#
# Projects are keyed by their file's name in config/gcp/project-factory/projects/<unit>/
# (modules/unit, one modules/project per file), so renaming one changes its address, and without a moved block the plan fails (a
# project is never destroyed). One block per renamed project, in the same change; the project
# keeps its ID and APIs, and only its display name and labels change:
#
# # 2026-12-14: weave's project example renamed to demo
# moved {
#   from = module.unit["weave"].module.project["example"]
#   to   = module.unit["weave"].module.project["demo"]
# }
