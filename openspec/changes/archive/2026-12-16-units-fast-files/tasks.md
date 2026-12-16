## 1. Units in FAST's project-factory dataset

- [x] 1.1 Scenario "Main's unit stays": stage 1 reads `folders/weave/.config.yaml`
- [x] 1.2 Scenario "Each unit gets a folder inside units" and the unit-folder scenarios: the scenario's own `project-factory/`
- [x] 1.3 Scenario "A unit taken out of the configuration": the helper rewrites `project-factory/`
- [x] 1.4 Scenario "Main's unit lists no project": stage 2 reads the repository's `project-factory/`
- [x] 1.5 The unit-project scenarios with the test projects as `folders/<unit>/<name>.yaml` (`services`)
- [x] 1.6 Scenarios that change projects between runs: the helper `set-units/` rewrites `project-factory/`
- [x] 1.7 Update the documentation (CLAUDE.md, docs/design.md, docs/bootstrap.md, docs/fast.md, the spec's Purpose)
