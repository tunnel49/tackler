# Design

## Context

Spec `github-provider` fixes what the provider does; three choices are left open by it: what
it is built with, how OpenTofu finds it, and where it sends requests. Main answers all three;
this design keeps main's answers but one.

## Goals / Non-Goals

**Goals:** the provider binary and its label resource, tested with real OpenTofu against the
fake GitHub API.

**Non-Goals:** building the provider for Plan and Apply and handing it to Apply in the sealed
plan, stage 2's provider configurations per module, and the labels module (all change 9b).

## Decisions

1. **Plugin Framework and go-github, as main.** `github.com/hashicorp/terraform-plugin-framework`
   v1.19.0 and `github.com/google/go-github/v93` v93.0.0, both the latest on proxy.golang.org on
   2026-12-12 (check again when applying; take the latest then). The provider is the only Go
   code with dependencies. Alternatives: the older SDKv2 (in maintenance mode); plain `net/http` instead of go-github (three label calls would not need it, but the
   repositories, rulesets and Project resources main plans would, and main's code is the
   reference). Updates send a `PATCH` holding only the changed fields, as main's hand-built request did, so a
   write holds only what differs.

2. **Found by OpenTofu in a filesystem mirror, not with `dev_overrides`.** The source address is
   main's `tunnel49.local/tackler/github`, a hostname no registry answers. `dev_overrides` would
   skip `tofu init` for it, leave it out of the dependency lock and out of `.terraform/providers/`,
   and print a warning in every plan; spec `plan-run` seals the lock and the provider directory so
   that Apply runs the binary that made the plan, and an override would bypass that. A filesystem
   mirror goes through `init` like any provider. The behaviour tests build the provider once per
   test run into an unpacked mirror and point OpenTofu at it with a CLI configuration
   (`TF_CLI_CONFIG_FILE`), with proxies pointed at a closed port as the stage tests do. Main's
   packed mirror (a zip, so `init` copies the binary into `.terraform/` rather than linking it)
   and the command that builds it in the workflows belong to 9b, with the Plan and Apply wiring.

3. **The API address comes from `GITHUB_API_URL`, default `https://api.github.com`.** Departs from
   main, which read a test-only `TACKLER_API_URL`. `GITHUB_API_URL` is what Actions sets on every
   runner and what `stage apply` already uses to make the App tokens, so the tokens are made and
   used at the same address and the tests point both at the fake with one setting. 9b decides
   how `stage apply` passes it on to OpenTofu; Plan needs no address, since it sends no request.

4. **No import.** Departs from main, whose label resource could be imported. The rebuild adopts
   nothing (spec `stage-plan` refuses `import` blocks before OpenTofu); a resource without import
   support makes the provider refuse too. The adopt mode (tackler issue 48) adds it with its own
   spec.

5. **A not-found label counts as gone only when its repository answers.** As main: a 404 for the
   label is followed by a read of the repository; a 404 there is an error, so a repository the
   App can't see (not installed, renamed) never empties the state.

## Risks / Trade-offs

- [Rename without a `moved` note] A configuration that changes a label's key (as main's module
  keys labels by repository and name) deletes and creates it, which strips it from every issue.
  The provider can't see this; 9b's module and the owner's choice on A9 (proposal) cover it.
- [Ephemeral token] A saved plan keeps no token, so Apply must give the provider one; spec
  `stage-apply` already does (the module credentials), 9b wires the labels module to it.
- [Tests need `tofu`] The provider's behaviour tests run real OpenTofu, as the stage tests do: CI
  installs it; locally they skip without it, outside CI only.
