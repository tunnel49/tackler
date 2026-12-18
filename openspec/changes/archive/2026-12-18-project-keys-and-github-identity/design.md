## Context

Stage 2-project-factory makes unit projects from FAST's project-factory dataset
(`config/gcp/project-factory/folders/<unit>/<name>.yaml`). FAST's project schema (v61.0.0) has
`kms.keyrings` and `workload_identity_pools`; Tackler reads a small part of each. Decisions on
the key's place and the environment names are on tackler#213.

## Goals / Non-Goals

**Goals:** the sandbox's key and its GitHub identity, declared as unit-project config.

**Non-Goals:** key rotation, HSM keys, other identity providers, FAST's other project keys
(`iam` on the project, `service_accounts`, ...), the GitHub environments themselves (made in
`tunnel49/loom`, restricted to `main` there; Google checks the ref on its side anyway).

## Decisions

1. **Direct workload identity federation, no service account.** Grants go to the pool's
   principals for one GitHub environment (`principalSet://…/attribute.repo_env/<owner>/<repo>:<env>`),
   as stage 0 does for Tackler's own environments. Cloud KMS accepts federated tokens directly,
   so an account in between would add an impersonation grant and nothing else.
   Alternative: a `loom-sandbox` account impersonated by the environments; rejected as one more
   object with no extra limit.
2. **The provider in FAST's form.** `identity_provider.oidc.template: github`,
   `attribute_condition` and `attribute_mapping` are passed through as FAST's project module does;
   `loom.yaml` writes the condition (repository, both IDs, `refs/heads/main`). A Tackler-only
   `github:` block that built the condition was tried first and dropped: same provider, same one
   line to review, plus an invented format.
3. **`$github_environment:` members.** FAST v61.0.0 has no way to name a workload identity pool's
   principals in `iam` (its own TODO in `modules/project-factory/projects.tf`). Tackler adds one
   reference form, resolved with the project's number; other members pass through as written.
   Kept difference, docs/fast.md.
4. **Opaque names for ring and key**, as for every global, permanent name (docs/fast.md); the
   config keys (`sandbox`, `artifacts`) become the key's `tackler-role` label (`sandbox-artifacts`).
   Key rings take no labels. Pool and provider IDs are the config keys (`github`, `loom`): they are
   project-local, and a pool ID is reserved for 30 days after deletion only within the project.
5. **Permissions.** The stage's read-write identity creates the project and so is its owner,
   which covers key rings, keys, their grants, pools and providers in it. No new grant in stage 0;
   the same holds already for the logs project and stage 0's identity.
6. **Project `loom`** (display `t49-weave-loom`): Loom's own project in its unit, where its later
   Google Cloud needs also go; `control` (the pipeline is the factory's control plane) and
   `confidential` (it guards non-public run data). APIs: `cloudkms`, `iam`, `sts`.

## Risks / Trade-offs

- [Creator ownership is implicit] → if the first Apply is refused, the fix is an explicit role
  for the stage's read-write identity on `units` in stage 0 (one more Apply).
- [Resources need their APIs on] → key ring and pool depend on the project's APIs, so one Apply
  makes them all.
- [No rotation] → envelope encryption with short-lived artifacts; rotation can be added later
  per key (FAST's `rotation_period`) without changing a ciphertext's readability.
