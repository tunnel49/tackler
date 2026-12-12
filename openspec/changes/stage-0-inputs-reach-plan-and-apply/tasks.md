## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

- [x] 1.1 stage-plan, Scenario "Stage 0 gets its settings" (start with one input, then the rest)
- [x] 1.2 stage-plan, Scenario "A stage gets only the settings it declares": two declared; none declared
- [ ] 1.2a stage-plan, Scenario "A stage gets only the settings it declares", declared in JSON syntax (`variables.tf.json`): the finder reads only native code so far
- [ ] 1.3 stage-plan, Scenario "A declared setting is missing": two unset in one message; one empty
- [ ] 1.4 stage-plan, Scenario "A setting the stage doesn't declare may be missing"
- [ ] 1.5 stage-plan, Scenario "A caller's values for the inputs are replaced": stage 0; a stage declaring none
- [ ] 1.6 plan-run, Scenario "Each stage gets its own settings"
- [ ] 1.7 plan-run, Scenario "A later stage's missing setting stops the run only when it is reached": stops when reached; not reached
- [ ] 1.8 stage-apply, Scenario "Stage 0's Apply gets its settings"
- [ ] 1.9 stage-apply, Scenario "Apply's declared setting is missing"
- [ ] 1.10 stage-apply, Scenario "Apply passes only the declared settings"
- [ ] 1.11 plan-run, Scenario "The workflow passes the settings the bootstrap printed" (workflow text test)
- [ ] 1.12 stage-apply, existing Scenario "Apply gets the same inputs as Plan" goes red after 1.11; make apply.yaml pass it
- [ ] 1.13 Whole suite green: `go test -count=1 ./...`, `openspec validate --all --strict`

## 2. Documentation

- [ ] 2.1 Update `tofu/0-bootstrap/variables.tf`'s header comment, `docs/design.md`, `docs/bootstrap.md` (the variables are now all read) and `CLAUDE.md` (the stage command's settings) to match; check by reading them against the specs
