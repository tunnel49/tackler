# No GitHub App administers the organization

**Decided:** no App gets GitHub's organization permission Administration with write access. The owner makes
changes that need it by hand for now, and each one is noted on an issue. This is a known exception to managing settings as code.

**For your change**
- A change to the organization's rulesets is noted on
  [tackler#118](https://github.com/tunnel49/tackler/issues/118), so that it can be adopted later.
- Read access is fine: the sign-in App has it.
- What comes later is a flow that runs only while the owner is signed in, as the owner, with OpenTofu in a
  short Cloud Run job ([tackler#260](https://github.com/tunnel49/tackler/issues/260)). Put new admin tasks there.

**Turned down**
- An App with a stored key: the access would exist also when nobody uses it. The worry is an attacker more
  than an agent.
- The sign-in service changing GitHub itself: more such tasks will come, and OpenTofu stays the only one that
  writes.

**Look again when** tackler#260 is built, or an App without a key can be made to need a person
([tackler#337](https://github.com/tunnel49/tackler/issues/337)).

**Evidence:** 2026-12-21, reasoning in tackler#260.
