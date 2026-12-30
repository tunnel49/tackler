@FACTORY.md

# Working on Tackler outside the factory

The lines above are all that the factory's own agents get. What follows is for everyone else.

- **No agent starts Apply or runs `tofu` against the live setup.** A push starts Plan in Actions, which
  only reads.
- **A plan can be applied only while `main` has exactly the files it was made from.** So a merge voids
  every plan that waits for its Apply. After several merges, apply the plan that the merge queue made for
  the last of them: it holds the earlier ones' changes too.
- **Names and layout follow Google's Fabric FAST**, its current release rather than memory.
  `docs/fast.md` lists where Tackler differs on purpose.
- The fakes were written from the same assumptions as the code. When a real Plan or Apply fails, check
  what the real service answers.
- New code is Go; for script-like pipeline work, Deno (TypeScript) is preferred.
- Check before a pull request, beside the Go tests:
  loom's `scripts/openspec.sh validate --all --strict`, run from here.

## Where things are decided

- Behaviour: `openspec/specs/`. It changes only through an OpenSpec Change (`openspec/changes/`).
- How it fits together, command by command: `docs/design.md`.
- Settings made by hand, with their values: `docs/settings-by-hand.md`. Change the row when a setting changes.
- Pull requests: https://github.com/tunnel49/loom/blob/main/docs/conventions.md
