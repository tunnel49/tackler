# Renames. Labels are keyed by "<repo>/<name>" (modules/labels), so renaming one in
# config/github/labels.yaml changes its key, and without a moved block OpenTofu deletes the old
# label (taking it off every issue) and creates a new one. Add a block in the same PR as the rename;
# the provider then renames it in place (one PATCH, issues keep it). Remove the block once the
# apply that used it has run. tests/behaviour/terraform-provider-github covers both cases.
#
# moved {
#   from = module.labels.github_label.this["tackler/tackler:smoke"]
#   to   = module.labels.github_label.this["tackler/tackler:canary"]
# }
