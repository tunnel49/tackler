# The moved block of the scenario "A rename with its moved block keeps the project"
# (openspec/specs/unit-projects/spec.md), not stage code: the harness plants it in the stage copy
# as maintenance.tf, with the dataset datasets/demo-and-trial/, after the first apply. One block for
# the project, from the old file's name to the new one.

# 2026-12-14: weave's project example renamed to demo
moved {
  from = module.unit["weave"].module.project["example"]
  to   = module.unit["weave"].module.project["demo"]
}
