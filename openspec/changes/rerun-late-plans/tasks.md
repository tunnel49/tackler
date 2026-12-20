## 1. requeue-plans

- [x] 1.1 Scenario "Wrong arguments to requeue-plans": behaviour test passes
- [x] 1.2 Scenario "requeue-plans's settings are missing or malformed": behaviour test passes
- [x] 1.3 Scenario "No Plan run to re-run": the fake GitHub API serves run times and `status=cancelled`; test passes
- [x] 1.4 Scenario "The Plan runs that arrived after the Apply started are re-run": the fake GitHub API serves re-runs; test passes
- [x] 1.5 Scenario "GitHub refuses to show the Apply run": test passes
- [x] 1.6 Scenario "GitHub refuses to list the Plan runs to re-run": test passes
- [x] 1.7 Scenario "GitHub refuses to re-run a Plan run": test passes
- [x] 1.8 Scenario "GitHub can't be reached by requeue-plans": test passes

## 2. The workflows

- [x] 2.1 Scenario "Plan and Apply never run at the same time" with `queue: max`: workflow test passes
- [x] 2.2 Scenario "Apply re-runs the late Plans behind itself" (`require-operator` moves before the builds): workflow test passes
- [x] 2.3 Scenario "Apply's steps run in order" with `requeue-plans`: workflow test passes
- [x] 2.4 Scenario "Apply's workflow holds no GitHub or Gandi credential" with `actions: write` on the job `apply`: workflow test passes

## 3. Documentation

- [x] 3.1 `docs/design.md` (Apply's jobs, the group's queue) and `CLAUDE.md` (commands, fake GitHub API) describe the change; `openspec validate --all --strict` passes
