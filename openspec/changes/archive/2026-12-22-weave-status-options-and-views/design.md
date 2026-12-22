## Decisions

1. **Views have a key of Tackler's own**, as projects do: `board`, `by-type`, in the address as
   `weave/board`. A new name is then an update, without a `moved` block.
2. **Status options are managed only where listed.** A project without `status_options` keeps what
   GitHub has; an empty list would ask for a field without options.
3. **`By type` is imported and replaced, not left out.** The provider refuses to make a second view
   of the same name, so without the import Apply would stop. GitHub shows Tackler no grouping for a
   view grouped by the issue type (loom#222), so its description has `group_by` null and the plan
   shows a replacement forced by `group_by`. Alternative: have an import assume the configured
   grouping. An import would then record something nobody saw.
4. **Where the descriptions come from.** loom's planning run 50612702753 (2026-12-20) found the
   Status options and `Board` equal to its `config/planning.json`; the same run made `By type`. The
   views' numbers, 3 and 14, are from their addresses on GitHub (2026-12-22).

## Risks

- loom's `planning` replaces `By type` on every run, which gives it a new number. Run before this
  is applied, it makes the import stop with nothing applied. Run after, it makes Tackler's next
  Apply make the view again. It must stop managing the views next (tackler#168).
- Replacing deletes before it creates. If the creation fails, `By type` is missing until the next
  Apply makes it; no issue is on a view, so nothing else is lost.
