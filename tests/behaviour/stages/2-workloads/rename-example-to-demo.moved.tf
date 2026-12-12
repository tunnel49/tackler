# The moved block of the scenario "A rename with its moved block keeps the project"
# (openspec/specs/unit-projects/spec.md), not stage code: the harness plants it in the stage copy
# as moved.tf, with demo-and-trial.units.yaml, after the first apply. One block for the project
# entry, from the old entry to the new one.
moved {
  from = module.unit["weave"].module.project["example"]
  to   = module.unit["weave"].module.project["demo"]
}
