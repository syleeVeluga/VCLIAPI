# HTMX Unification Execution Plan

## Objective

Complete `docs/UNIFICATION_PLAN_HTMX.md` by turning it from a scenario draft into
an executable migration track, then implement the migration in local PR-sized
Git slices.

The migration target is a Go-rendered management UI using `net/http`, `templ`,
`htmx`, embedded static assets, and server-side state. `AGENTS_HTMX.md` is the
agent guide for this work and must be read before implementation changes.

## Current Repository State

- Local PR-equivalent slices PR-001 through PR-008 have been implemented and
  merged to `main`.
- The embedded Go-rendered management UI is mounted under `/management/*`.
- Existing management API handlers remain under `internal/api/handlers/management`.
- Existing `management.html` compatibility remains under `internal/managementasset`
  and is documented as deprecated compatibility.
- The React/Vite/Bun management UI remains under
  `Cli-Proxy-API-Management-Center-main` with a deprecation notice.

## Operating Model

Because the goal explicitly requests local Git initialization and removal of
existing GitHub-related elements, "PR" in this plan means a local PR-equivalent
branch with a documented review record, not a GitHub-hosted pull request.

Each slice follows this sequence:

1. Plan: write or update the slice document under `docs/plans/htmx-unification/`.
2. Implement: create a branch from `main` and make only the slice changes.
3. PR record: add a reviewable PR note under `docs/plans/htmx-unification/prs/`.
4. Review: perform a cold, findings-first review and record issues or approval.
5. Merge: merge back to local `main` only after required findings are resolved.

## Completion Criteria

The overall goal is complete only when all of these are true:

- Local Git is initialized with `main` as the primary branch and no GitHub remote.
- Existing `.github` workflow/template files are removed from the local project.
- `docs/UNIFICATION_PLAN_HTMX.md` is no longer only a scenario draft; it points to
  this execution plan and its PR breakdown.
- The implementation is split into PR-sized local branches with verification
  gates and cold review requirements.
- At least the first implementation slice has started after the planning slice.
- Each completed slice has evidence of implementation, verification, review, and
  merge into local `main`.

## Required Reading Before Code Changes

1. `AGENTS.md`
2. `AGENTS_HTMX.md`
3. `docs/README.md`
4. `docs/UNIFICATION_PLAN_HTMX.md`
5. This plan directory

## Key Decisions

- Use `net/http` and Go `ServeMux`; do not introduce Gin/Echo for the new UI.
- Use `templ` for HTML rendering.
- Use `htmx` for internal partial updates.
- Keep Alpine.js optional and small.
- Use embedded assets for static files and i18n.
- Preserve `internal/managementasset` until the replacement and compatibility
  path are verified.
- Do not delete `Cli-Proxy-API-Management-Center-main` until the migration has a
  verified replacement path and deprecation record.

## Plan Files

- [PR breakdown](01-pr-breakdown.md)
- [Local PR workflow](02-local-pr-workflow.md)
- [Review checklist](03-review-checklist.md)
- [Regression and final verification](04-regression-final.md)
