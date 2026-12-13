# Design

## Context

See proposal.md. Stage 2's modules with a GitHub credential are `repos`, `labels` and `planning`
(stage 2's module table in `internal/stage`); each has its App role, and the read-only App
(`readonly`) gives every module its read token at Apply. Plan holds no App key and signs nothing,
so what it can see of an App is the repository (manifest, client ID) and Cloud KMS (the key and
its versions). The specs leave open how a module is left out, whose access reads the key
versions, and how the modules left out reach Apply.

## Goals / Non-Goals

**Goals:** a missing App blocks only its modules, found at Plan, shown on both run pages.

**Non-Goals:** checking installations at Plan (needs a signed login); tracking outside the run
page (an issue or a web page: open question in proposal.md); secrets (tackler#100).

## Decisions

1. **A module is left out with OpenTofu's `-exclude=module.<name>`**, given to every `tofu plan`
   of stage 2 at Plan and, from the seal, to Apply's new plan (the apply then applies that saved
   plan, so it carries the exclusion). OpenTofu then neither plans nor touches anything in the
   module, nor what depends on it; its objects stay in the state as they are, and its provider
   gets `none` as its token, as today. Pinned tofu 1.13.11 has `-exclude` (since 1.9).
   Alternatives: an input that switches the module off (`count = 0` or an empty `for_each`),
   rejected because OpenTofu would plan to destroy everything the module manages; `-target` of
   everything else, rejected because the list of other addresses would have to be kept in step
   with the code. Risk: today nothing outside the modules depends on them; if something does
   later, it is left out with them, and the plan's text shows it.

2. **Plan reads the App keys' versions with the job's own sign-in (the `plan` environment)**, as
   it lists the keys, before the read-only access: one `gcloud kms keys versions list` per App key
   found by its label, reading only each version's state; an App key is ready when one version is
   `ENABLED`. The `plan` environment's custom role `tacklerKeyLister` gains
   `cloudkms.cryptoKeyVersions.list` (metadata only: no material, no public key, no use).
   Alternative: grant it to `tackler-workloads-ro`, rejected because key ring access stays with
   the job's sign-in and the read-only identities reach only state. Migration: the role change is
   a stage 0 change, so the first Plan run after it stops at stage 0; stage 2 is reached again only
   after stage 0 is applied, when the listing is allowed. A listing that is refused stops the plan
   with Google's reason (spec `stage-plan`), never leaves a module out.

3. **The modules left out travel to Apply as a sealed file of stage 2**, a small JSON record
   (each module left out and the reason shown on the run page, which names its App) that the
   Plan run writes straight into the seal beside the saved plan, under
   `sealed-plan/2-workloads/` (so Plan leaves no extra file in `tofu/2-workloads/`). The
   plan ID covers it like every sealed file; `plan-id open` lays it over the checkout with the
   rest, and `stage apply 2-workloads` reads it from there. Alternative: a new `plan-id open`
   output passed through `apply.yaml` to `stage apply`, rejected: it changes the workflow and
   `plan-id`'s outputs, and the reasons would travel as a setting. A stage 2 seal with no record
   (made before this change, at most a day old) leaves nothing out.

## Risks / Trade-offs

- A module left out can hide changes waiting in it; the run pages say so for each module left
  out, and nothing in it changes until its App is ready and a new Plan run includes it.
- Plan can't see whether an App is installed or has the manifest's permissions: Apply still stops
  on those, with GitHub's reason, after approval.
