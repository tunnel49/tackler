# 0001 — Tackler manages GitHub only with its own provider

Date: 2026-12-23 · Status: accepted (first chosen 2026-12-10)

**Decided:** every GitHub object Tackler manages goes through `internal/githubprovider`, also after the
rewrite.

**For your change**
- A GitHub setting the provider lacks: add it there. Don't bring in a second provider.
- Send only what changed. Rulesets and topics can only be sent whole.
- A plan has to work with a read-only token. It fails if it can't see a repository.

**Turned down**
- The published provider, `integrations/github`, for everything or for part: with a read-only token it
  shows changes that aren't real, and it writes settings the plan didn't show.
- A fork of it: we would carry all its code.
- Pulumi: its GitHub provider is built from the same one.

**Look again when** the published provider fixes
[#3382](https://github.com/integrations/terraform-provider-github/issues/3382),
[#3609](https://github.com/integrations/terraform-provider-github/issues/3609) and
[#3687](https://github.com/integrations/terraform-provider-github/issues/3687) and shows ruleset options
it doesn't know, GitHub shows merge settings to read-only tokens, or ours costs more to keep than these
problems.

**Evidence:** [three rounds, 10 to 23 December](evidence/0001-own-github-provider.md), the last one tried
against a stand-in for GitHub. Open it only to reopen the question.
