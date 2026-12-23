# Plan reads the state, and Apply compares with what is live

**Decided:** Plan never reads the objects Tackler manages. Apply plans again, this time against the live objects,
and goes on only if both plans do the same. This holds for Tackler as it is. The rewrite
([tackler#321](https://github.com/tunnel49/tackler/issues/321)) has to decide it anew.

**For your change**
- Plan's accounts get no read access to live objects. A provider has to plan without calling its service.
- An `import` needs a description of the object in the change, since Plan can't look it up.
- A difference that somebody made outside Tackler shows up at Apply, not in Plan.

**Turned down**
- Plan with read access to everything: Plan also runs on branches nobody has reviewed.
- A check for drift just before Apply: it stopped on differences that no plan would act on.
- Filtering those out: empty and missing would then count as the same.

**The cost:** much of Tackler's own code exists because of this, for imports above all. That is why the rewrite
shouldn't take it over without asking.

**Look again when** the rewrite is designed, or drift is to be found on a schedule
([tackler#285](https://github.com/tunnel49/tackler/issues/285)).

**Evidence:** 2026-12-11, from failed runs, in [tackler#35](https://github.com/tunnel49/tackler/issues/35).
