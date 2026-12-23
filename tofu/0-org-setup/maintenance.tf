# State maintenance of stage 0 (spec state-maintenance): only import, moved and removed blocks,
# each with a comment directly above it whose first line is "# YYYY-MM-DD: <why>". An import
# block needs its description in imports/ (spec stage-import). A new organization's bootstrap
# run leaves this file and imports/ out: they name the live organization's objects.

# 2026-12-18: the seed project, made by hand, is taken into stage 0 for FAST's display name (tackler#208)
import {
  to = google_project.seed
  id = "t49-u5fkpf"
}

# 2026-12-20: the unit folder weave, made by stage 1, is taken into stage 0 (tackler#225, FAST's 0-org-setup)
import {
  to = google_folder.unit["weave"]
  id = "folders/814944219642"
}
