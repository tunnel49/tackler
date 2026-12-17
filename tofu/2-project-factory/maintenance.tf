# State maintenance of stage 2-project-factory (spec state-maintenance): moved blocks only, each
# with a dated comment directly above.
#
# Projects are keyed by their name in config/gcp/project-factory/ (modules/unit, one
# modules/project per entry), so renaming one changes its address, and without a moved block
# the plan fails (a project is never destroyed). One block per renamed project, in the same change; the project
# keeps its ID and APIs, and only its display name and labels change:
#
# # 2026-12-14: weave's project example renamed to demo
# moved {
#   from = module.unit["weave"].module.project["example"]
#   to   = module.unit["weave"].module.project["demo"]
# }
