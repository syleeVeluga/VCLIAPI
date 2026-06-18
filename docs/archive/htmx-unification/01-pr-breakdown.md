# PR Breakdown

This migration is intentionally split into local PR-sized branches. The order is
part of the contract: do not skip ahead to destructive cleanup before a verified
replacement path exists.

## PR-001: Planning And Local Git Baseline

- Branch: `pr/001-htmx-planning-baseline`
- Goal: establish docs routing, PR breakdown, local Git initialization, and remove
  upstream GitHub workflow coupling.
- Expected changes:
  - Add `docs/README.md`.
  - Add `docs/plans/htmx-unification/`.
  - Update `docs/UNIFICATION_PLAN_HTMX.md` with execution-plan status.
  - Remove `.github/`.
  - Initialize local Git on `main` with no remote.
- Verification:
  - `git status --short`
  - `git branch --show-current`
  - `git remote -v`
  - `Test-Path .github` returns `False`
- Review focus:
  - No existing `AGENTS.md` modifications.
  - No implementation changes hidden in the planning slice.
  - PR breakdown is actionable and ordered.

## PR-002: Phase 0 Management Skeleton

- Branch: `pr/002-management-skeleton`
- Goal: prove the Go management UI stack without replacing production routing.
- Expected changes:
  - Add `internal/management` package skeleton.
  - Add embedded static asset handler using placeholder local assets.
  - Add minimal health or hello page route mounted only behind an explicit local
    integration point or test helper.
  - Add `tools.go` for `templ` tracking if dependency installation is accepted.
- Verification:
  - `go test ./internal/management/...`
  - `go test ./cmd/server ./internal/api/...` if integration wiring changes.
  - `templ generate` once `.templ` files exist.
- Review focus:
  - No behavior change to existing management asset serving unless explicitly
    guarded.
  - New package boundaries are small and testable.

## PR-003: Login, Session, And Layout Foundation

- Branch: `pr/003-login-session-layout`
- Goal: implement the first usable management page foundation.
- Expected changes:
  - `layout.templ`
  - `login.templ`
  - cookie session middleware
  - initial i18n loader
  - route tests for login and protected redirects
- Verification:
  - `templ generate`
  - route tests with `net/http/httptest`
  - targeted `go test` for touched packages
- Review focus:
  - Cookie flags: `HttpOnly`, `SameSite`, `Secure` where applicable.
  - No client-side auth state.

## PR-004: Dashboard And Navigation

- Branch: `pr/004-dashboard-navigation`
- Goal: add the dashboard and reusable navigation shell.
- Expected changes:
  - `dashboard.templ`
  - simple stats cards
  - htmx refresh fragment for low-risk dashboard data
  - shared navigation component if duplication is real
- Verification:
  - `templ generate`
  - dashboard full-page and htmx fragment route tests
- Review focus:
  - htmx requests return fragments, normal requests return full layout.
  - No speculative chart framework unless justified.

## PR-005: Simple CRUD Pages

- Branch: `pr/005-simple-crud-pages`
- Goal: migrate lower-complexity management screens.
- Expected changes:
  - `config.templ`
  - `quota.templ`
  - `system.templ`
  - `placeholder.templ`
  - server-side validation tests
- Verification:
  - route tests for GET and POST flows
  - targeted Go tests for config/system handlers
- Review focus:
  - Existing management API behavior remains stable.
  - Validation happens server-side.

## PR-006: Auth Files And OAuth Simplification

- Branch: `pr/006-authfiles-oauth`
- Goal: migrate auth files and OAuth pages with planned simplifications.
- Expected changes:
  - `authfiles.templ`
  - `authfiles_oauth_excluded.templ`
  - `authfiles_oauth_model_alias.templ`
  - `oauth.templ`
  - page-step OAuth flow replacing client modal steps
- Verification:
  - auth-file CRUD tests
  - OAuth step route tests
- Review focus:
  - No drag/drop, multi-select, or batch actions unless re-approved.
  - Existing OAuth/account safety behavior is preserved.

## PR-007: Logs Page With SSE

- Branch: `pr/007-logs-sse`
- Goal: migrate logs with pagination plus SSE.
- Expected changes:
  - `logs.templ`
  - SSE broker or adapter
  - log list fragment route
  - proxy-safe SSE headers
- Verification:
  - `event-stream` response tests
  - htmx fragment tests
  - log escaping tests
- Review focus:
  - User-controlled log data is escaped.
  - Reverse proxy buffering headers are present.
  - No virtual scroll recreation.

## PR-008: Embed, Compatibility, And Release Cleanup

- Branch: `pr/008-embed-release-cleanup`
- Goal: switch the verified management UI toward the final single-binary release
  path while preserving or deliberately ending compatibility.
- Expected changes:
  - embedded static assets and i18n
  - release/build updates
  - compatibility handling for external `management.html` or `MANAGEMENT_URL`
  - deprecation notice for CPAMC
  - `internal/managementasset` deprecation or removal only after proof
- Verification:
  - embedded asset tests
  - release/build command
  - compatibility route tests
  - binary artifact inspection where practical
- Review focus:
  - No premature removal of old compatibility path.
  - Release docs and actual build commands match.

## PR-009: Regression And Final Documentation

- Branch: `pr/009-regression-docs`
- Goal: close the migration with verification evidence and final docs.
- Expected changes:
  - README updates
  - final deprecation notes
  - multi-OS verification notes
  - archive of completed plan if the docs lifecycle is established
- Verification:
  - broad `go test ./...`
  - documented platform matrix or CI-equivalent evidence
- Review focus:
  - The final state matches `UNIFICATION_PLAN_HTMX.md`.
  - No stale references to the old release flow remain unless explicitly marked
    as compatibility.
