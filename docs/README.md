# Documentation Routing

This directory is the source of truth for project planning and reference docs.

## Active Plans

- [HTMX unification plan](plans/htmx-unification/00-overview.md): execution plan
  for completing `UNIFICATION_PLAN_HTMX.md` as PR-sized local Git slices.

## Reference Documents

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
