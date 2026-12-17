## 1. The projects move to their own stage

- [x] 1.1 The unit-projects scenarios run against `tofu/2-project-factory/` (label `tackler-stage=2-project-factory`)
- [x] 1.2 Scenario "Stage 2 reads only what stage 1 handed on" and "The projects' module holds no GitHub credential" read `tofu/2-project-factory/`
- [x] 1.3 Scenarios of "Stage 2 is not planned before stage 1 has handed on" and "Another stage's state is not read" run `stage plan 2-project-factory`
- [x] 1.4 Stage `2-workloads`' scenarios plan without a handed-on value or the projects' inputs
