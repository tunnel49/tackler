## Why

Loom's agent sandbox (tunnel49/loom#206) encrypts every run artifact before upload, because
anyone signed in to GitHub can download a public repository's artifacts. It wraps each file's
data key with a symmetric Cloud KMS key, reached from GitHub Actions through Workload Identity
Federation, and only its trusted jobs on `main` may use it. Tackler declares that key and that
identity. Task tackler#213 (decisions on the issue: a project of its own in the `weave` unit,
made by stage 2-project-factory; one GitHub environment per job: `prepare`, `run`, `finalize`,
later `verify`).

## What Changes

- A unit project's file in `config/gcp/project-factory/` may list key rings and keys under
  FAST's `kms.keyrings.<name>.keys.<name>` (location per key ring). Stage 2-project-factory makes
  them in the project, named `t49-` and six random characters (docs/fast.md: opaque IDs), the
  key's purpose in its label `tackler-role`, symmetric encrypt/decrypt, never destroyed by a plan.
- A unit project's file may list GitHub workload identity pools and providers under FAST's
  `workload_identity_pools.<pool>.providers.<provider>`; a provider names one GitHub repository
  (name, repository ID, owner ID) and admits only that repository's `main` branch. Tackler builds
  the condition itself instead of taking FAST's free `attribute_condition` (kept difference, docs/fast.md).
- A key's `iam` grants a role to members; besides plain members, a member written
  `$github_environment:<pool>/<owner>/<repo>:<environment>` stands for the runs of that GitHub
  environment admitted by the project's pool (FAST has no such reference yet).
- New config `config/gcp/project-factory/folders/weave/loom.yaml`: project `t49-weave-loom`
  (integrity tier `control`, data class `confidential`), key ring `sandbox` with key
  `artifacts` (Cloud KMS encrypt/decrypt only, for `tunnel49/loom`'s environments `prepare`,
  `run` and `finalize`), pool `github` with provider `loom`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `unit-projects`: adds "Stage 2 makes a project's listed keys, opaque and kept", "A project's
  GitHub provider admits only its repository's main branch", "A key's grants go to the
  listed members and GitHub environments", "Loom's project holds the sandbox's artifact key";
  "Stage 2 makes each listed project in its unit's folder" is replaced by "Stage 2 makes exactly
  the listed projects, each in its unit's folder", the same with main's one project planned.

## Impact

- `tofu/2-project-factory/` (modules/unit, modules/project), its stage tests and fixtures.
- `config/gcp/project-factory/folders/weave/` (new `loom.yaml`, comment in `.config.yaml`).
- `docs/fast.md`, `docs/design.md`.
- Live: the next Plan passes stages 0 and 1 unchanged and plans in 2-project-factory one project
  with its APIs, one key ring, one key, one pool, one provider and three grants, applied by
  the stage's read-write identity, which owns the projects it creates (design.md).
