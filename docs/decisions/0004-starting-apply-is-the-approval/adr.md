# Starting Apply is the approval, and Google checks who did it

**Decided:** write access to the live setup isn't stored anywhere. Google gives it to one run at a time, and only
if the approver started that run by hand on `main`. There is one approval per Apply.

**For your change**
- The approver gives the ID of the plan they have read. Apply does what that plan shows, or stops.
- Don't let anything else start Apply: no push, schedule, other workflow or re-run counts as an approval.
- Don't ask for an approval per stage, module or App within one Apply.
- An App or a page of ours never gets the right to start workflows in this repo.

**Turned down**
- Apply as a last step of Plan's run, waiting for approval: anyone with write access may start Plan.
- GitHub's required reviewers: they needed a more expensive plan while this repo was private.
- [Atlantis](https://www.runatlantis.io/): one more service to run.

**Look again when** an approval per stage is designed
([tackler#368](https://github.com/tunnel49/tackler/issues/368)). The repo is public since 2026-12-22, so GitHub's
reviewers are possible now, and haven't been compared again.

**Evidence:** 2026-12-11 and 2026-12-13. How it works is in [design.md](../../design.md) and the specs `stage-access`
and `require-operator`.
