@FACTORY.md

# Working on Tackler outside the factory

The lines above are all that the factory's own agents get. What follows is for everyone else.

- **No agent starts Apply or runs `tofu` against the live setup.** A push starts Plan in Actions, which
  only reads.
- **A plan can be applied only while `main` has exactly the files it was made from.** So a merge voids
  every plan that waits for its Apply, except the merged branch's own when that branch was up to date.
- **Names and layout follow Google's Fabric FAST**, its current release rather than memory.
  `docs/fast.md` lists where Tackler differs on purpose.
- The fakes were written from the same assumptions as the code. When a real Plan or Apply fails, check
  what the real service answers.
- New code is Go; for script-like pipeline work, Deno (TypeScript) is preferred.
- Check before a pull request, beside the Go tests:
  `npx -y @fission-ai/openspec@2.3.0 validate --all --strict`.

## Where things are decided

- Behaviour: `openspec/specs/`. It changes only through an OpenSpec change (`openspec/changes/`).
- How it fits together, command by command: `docs/design.md`.
- Settings made by hand, with their values: `docs/settings-by-hand.md`. Change the row when a setting changes.
- Pull requests: https://github.com/tunnel49/loom/blob/main/docs/conventions.md
