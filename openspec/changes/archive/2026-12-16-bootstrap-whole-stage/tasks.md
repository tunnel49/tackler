## 1. The new-organization run applies the whole of stage 0

- [x] 1.1 Scenario "Missing settings stop it before any call": `ALERT_EMAIL` missing is named, nothing is called
- [x] 1.2 Scenario "Stage 0 is applied whole": no target in the plan or apply, `alert_email` given as an input
- [x] 1.3 Scenario "The preview shows the plan and applies nothing": the preview plans the whole stage
- [x] 1.4 Scenario "The alert address is never printed": not in the output, not in an argument
- [x] 1.5 Scenarios of a picked-up run plan the whole stage (no target)

## 2. Remove the bootstrap set

- [x] 2.1 Remove `tofu/0-bootstrap/bootstrap.targets`, the bootstrap-set scenarios and their Go tests, and the harness marker
- [x] 2.2 Update the stage 0 comments, CLAUDE.md, docs/bootstrap.md, docs/design.md, docs/fast.md and the spec's Purpose
