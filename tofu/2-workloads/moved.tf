# Renames. Labels are keyed by "<repository>/<name>" (modules/labels), so renaming one in
# config/github/labels.yaml changes its key, and without a moved block OpenTofu deletes the old
# label (taking it off every issue) and creates a new one. Add a block in the same change as the
# rename; the label is then renamed in place and issues keep it. Remove the block once the apply
# that used it has run. tests/behaviour/stages/labels_test.go covers the rename.
#
# moved {
#   from = module.labels.github_label.this["tackler/tackler:smoke"]
#   to   = module.labels.github_label.this["tackler/tackler:canary"]
# }
#
# Projects are keyed by their name in config/gcp/units.yaml (modules/unit, one modules/project
# per entry), so renaming one changes its address, and without a moved block the plan fails (a
# project is never destroyed). One block per renamed project, in the same change; the project
# keeps its ID and APIs, and only its display name and labels change:
#
# moved {
#   from = module.unit["weave"].module.project["example"]
#   to   = module.unit["weave"].module.project["demo"]
# }
