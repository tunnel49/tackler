# State maintenance of stage 1 (spec state-maintenance): only import, moved and removed blocks,
# each with a comment directly above it whose first line is "# YYYY-MM-DD: <why>".

# 2026-12-20: stage 0 holds the unit folders now (tackler#225, FAST's 0-org-setup); never deleted
removed {
  from = google_folder.unit
  lifecycle {
    destroy = false
  }
}
