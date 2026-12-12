## 1. Test list (one red-green-refactor cycle each, in this order; the list changes as the design emerges)

- [x] 1.1 Local runs use both mirrors: stage 2 now needs `hashicorp/google` (8.12.0, exact, as stages 0 and 1) and `hashicorp/random` (3.9.1, exact, as main; design.md Decision 1; the local mirror already holds it) beside Tackler's provider. The stages harness gives stage 2 a CLI configuration that installs `tunnel49.local/*/*` from its own mirror and sends everything else direct to the registry; locally the registry is blocked, so that configuration must also take `hashicorp/*` from the filesystem mirror `/home/user/tofu-mirror.tfrc` names (`/home/user/tofu-mirror`) when one is given, and CI keeps going direct. Do this first; check that the existing labels scenarios still run and pass
- [x] 1.2 github-labels, Scenario "Stage 2 is planned with Tackler's provider and no network" (stand-in Google provider handing on `weave`); the other labels scenarios keep passing with a stand-in Google provider and a handed-on value
- [x] 1.3 unit-projects, Scenario "Main's unit lists no project"
- [x] 1.4 unit-projects, Scenario "Each listed project is planned in its unit's folder"
- [x] 1.5 stage-code, Scenario "Stage 2 reads only what stage 1 handed on"
- [x] 1.6 unit-projects, Scenario "Display name and labels of a planned project"
- [x] 1.7 unit-projects, Scenario "A new project gets a random ID" (replaces the module's stand-in ID, today the display name)
- [x] 1.8 unit-projects, Scenario "The ID is kept"
- [x] 1.9 unit-projects, Scenario "A changed class changes the labels in place"
- [x] 1.10 unit-projects, Scenario "A project without a data class is refused"
- [x] 1.11 unit-projects, Scenario "A class outside the allowed values is refused" (integrity tier, then data class)
- [x] 1.12 unit-projects, Scenario "A name that doesn't fit is refused" (not lowercase, then 31 characters)
- [x] 1.13 unit-projects, Scenario "A display name of 30 characters is accepted"
- [x] 1.14 unit-projects, Scenario "The listed APIs are turned on"
- [x] 1.15 unit-projects, Scenario "An API taken out stays on"
- [x] 1.16 unit-projects, Scenario "A project taken out of the configuration"
- [x] 1.17 unit-projects, Scenario "A rename without its moved block fails"
- [x] 1.18 unit-projects, Scenario "A rename with its moved block keeps the project"
- [x] 1.19 unit-projects, Scenario "A unit not yet handed on is named"
- [x] 1.20 unit-projects, Scenario "No warning when every unit is handed on"
- [x] 1.21 stage-code, Scenario "The projects' module holds no GitHub credential"
- [x] 1.22 stage-plan, Scenario "Stage 1 has handed nothing on yet"
- [x] 1.23 stage-plan, Scenario "Stage 1's handed-on object is read with stage 2's read-only access"
- [x] 1.24 stage-plan, Scenario "Stage 1's handed-on object can't be read"
- [x] 1.25 stage-plan, Scenario "Stage 1 doesn't need stage 2's object"
- [x] 1.26 stage-plan, Scenario "Another stage's state is not read" (now reads `outputs/1-resman.json`, and no `1-resman/` prefix)
- [x] 1.27 stage-apply, Scenario "A plan that changes projects and labels gives write access to labels only"
- [x] 1.28 Existing stage-plan, plan-run and stage-apply scenarios for stage 2 still pass with the real `tofu/2-workloads/` (it now declares `state_bucket` and `billing_account`, and Plan reads `outputs/1-resman.json`); stage-code "No stage uses an authoritative IAM or ACL resource" and the state check still cover stage 2; whole suite green: `go test -count=1 ./...`, `openspec validate --all --strict`. Checked by laying the real `tofu/2-workloads/` and `config/` over every stage 2 run of `tests/behaviour/stage/` (a throwaway change, not kept): every scenario passes once the run has the settings the workflows give (`BILLING_ACCOUNT`, `GITHUB_REPOSITORY_OWNER`); plan-run's init scenario already uses the real stage; the authoritative-resource check reads every stage, modules included
- [x] 1.29 plan-run, Scenario "Stage 2 is initialised with the built provider and nothing fetched" fails since 1.2: stage 2 now also needs `hashicorp/google`, which Plan fetches from the registry, and with every proxy closed `tofu init` can't (an installed copy in `.terraform/providers/` isn't reused offline; a plugin cache would link Tackler's provider into the cache too, breaking the regular-file and no-link checks). The scenario needs a delta in this change (Tackler's provider from the build, Google from the registry, or from a mirror the test gives): a spec decision, not a test fix. Decided (docs/owner-review.md): Tackler's provider only from the build, every other provider from the registry by the lock's version and hash (delta `plan-run`); the test gives a mirror standing in for the registry
- [x] 1.30 plan-run, Scenario "Stage 2 is initialised with the built provider and nothing fetched" in CI: with no local mirror the test makes its stand-in for the registry with `tofu providers mirror` while the network is open; only the local-mirror path has run so far (check it on the PR's ci run). The PR's ci run fails there: `tofu providers mirror` refuses the stage copy with "Module not installed" for `module "labels"` and `module "unit"` (the mirror needs the stage's modules installed first, and would fetch Tackler's provider from its origin too). Fixed: the test initialises a copy of the stage with the build's settings and packs what it installed; green on ci run 49014115031

## 2. Documentation

- [x] 2.1 Update `config/gcp/units.yaml` (how to list a project, as main's comment; no project added), `docs/design.md` (stage 2's Google part: projects, random kept ID, labels, classes, APIs, no deletes, the hand-on and the named warning), `docs/owner-review.md` (the stop on a missing `outputs/1-resman.json`, the named warning, main's ID alphabet through `hashicorp/random`; redoing stage 2's state needs issue 48) and `CLAUDE.md` (layout and commands: stage 2's Google provider, its module, `stage plan 2-workloads`' hand-on check)
