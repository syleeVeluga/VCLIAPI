# Documentation Routing

This directory is the source of truth for project planning and reference docs.

## Active Plans

No active implementation plans are currently tracked here.

## Archive

- [HTMX unification plan](archive/htmx-unification/00-overview.md): completed
  execution record for `UNIFICATION_PLAN_HTMX.md`.

## Reference Documents

- [Claude Code OAuth accounts and Responses API](claude-code-oauth-responses.md)
- [SDK usage](sdk-usage.md)
- [SDK advanced](sdk-advanced.md)
- [SDK access](sdk-access.md)
- [SDK watcher](sdk-watcher.md)
- [Management UI release path](management-ui-release.md)

## Planning Rules

- Keep active implementation plans under `docs/plans/`.
- Keep broad scenario documents, such as [UNIFICATION_PLAN_HTMX.md](UNIFICATION_PLAN_HTMX.md),
  as decision records and source contracts.
- Each implementation slice must have a planned branch, verification gate, cold
  review step, and merge target before code changes begin.
