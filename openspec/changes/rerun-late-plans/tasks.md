## 1. cancel-plans hands on the late Plan runs

- [ ] 1.1 Scenario "The Apply run and the output file are missing" (cancel-plans): unit and behaviour test pass
- [ ] 1.2 Scenario "Plan runs created after the Apply started are handed on": the fake GitHub API serves run times; test passes
- [ ] 1.3 Scenario "No Plan run arrived after the Apply started": test passes
- [ ] 1.4 Scenario "A late Plan run that had already finished is not handed on": test passes
- [ ] 1.5 Scenario "GitHub refuses to say when the Apply run started": test passes

## 2. requeue-plans

- [ ] 2.1 Scenario "Wrong arguments to requeue-plans": test passes
- [ ] 2.2 Scenario "requeue-plans's settings are missing or malformed": test passes
- [ ] 2.3 Scenario "No Plan run to re-run": test passes
- [ ] 2.4 Scenario "The late Plan runs are re-run": the fake GitHub API serves re-runs; test passes
- [ ] 2.5 Scenario "A run that isn't a finished Plan run is left alone": test passes
- [ ] 2.6 Scenario "GitHub refuses to re-run a Plan run": test passes
- [ ] 2.7 Scenario "GitHub can't be reached by requeue-plans": test passes

## 3. The workflows

- [ ] 3.1 Scenario "Plan and Apply never run at the same time" with `queue: max`: workflow test passes
- [ ] 3.2 Scenario "Apply re-runs the late Plans behind itself": workflow test passes (`require-operator` moves before the builds)
- [ ] 3.3 Scenario "Apply's steps run in order" with `requeue-plans`: workflow test passes
- [ ] 3.4 Scenario "Apply's workflow holds no GitHub or Gandi credential" with `actions: write` on the job `apply`: workflow test passes

## 4. Documentation

- [ ] 4.1 `docs/design.md` (Apply's jobs, the group's queue) and `CLAUDE.md` (commands, fake GitHub API) describe the change; `openspec validate --all --strict` passes
