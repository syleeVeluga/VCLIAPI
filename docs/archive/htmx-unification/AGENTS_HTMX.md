# HTMX Unification Agent Guide

This file is a supplemental agent guide for the Go + htmx + templ unification
work described in `docs/UNIFICATION_PLAN_HTMX.md`.

Do not replace or edit the existing root `AGENTS.md` for this work. The existing
`AGENTS.md` remains the general repository instruction file; this document only
adds plan-specific guidance for the HTMX migration.

## Source Of Truth

- Start with `docs/UNIFICATION_PLAN_HTMX.md` before implementing migration work.
- Treat the plan as the contract for architecture, phase ordering, and tradeoffs.
- If a detail in the plan conflicts with current code, inspect the real code path
  and document the gap before changing behavior.
- `docs/README.md` may not exist in this checkout. If it is missing, use the root
  `README.md`, `docs/UNIFICATION_PLAN_HTMX.md`, and `rg --files` to orient.

## Migration Goal

Move the management web UI from the React/Vite/Bun codebase in
`Cli-Proxy-API-Management-Center-main` into this Go repository as a server-rendered
management UI.

The target architecture is:

- Go-only management UI implementation.
- `net/http` with Go 1.22+ `ServeMux`.
- `templ` for type-checked HTML templates.
- `htmx` for partial HTML updates.
- Alpine.js only for small client-side state such as modals or dropdowns.
- Static assets and i18n files embedded through `embed.FS`.
- Single release pipeline and single binary.
- Deprecation or removal of `internal/managementasset` after replacement is
  verified.

## Non-Goals

- Do not preserve React, Zustand, Vite, Bun, or the separate CPAMC release flow
  unless a compatibility requirement explicitly demands it.
- Do not rebuild the full React interaction model in Go templates.
- Do not introduce a heavyweight Go web framework such as Gin or Echo for this
  migration.
- Do not add speculative abstractions before at least two pages need the same
  behavior.
- Do not delete `Cli-Proxy-API-Management-Center-main` or `internal/managementasset`
  until the replacement path and compatibility story are verified.

## Expected Directory Shape

New management UI code should live under `internal/management`.

Preferred structure:

```text
internal/management/
  handler.go
  auth.go
  middleware.go
  sse.go
  i18n.go
  pages/
    layout.templ
    login.templ
    dashboard.templ
    config.templ
    authfiles.templ
    authfiles_oauth_excluded.templ
    authfiles_oauth_model_alias.templ
    oauth.templ
    logs.templ
    quota.templ
    system.templ
    placeholder.templ
  static/
    htmx.min.js
    alpine.min.js
    app.css
  i18n/
    en.json
    zh.json
```

Generated templ files should be produced by `templ generate`. Follow the plan's
default of not committing generated template output unless the repository later
chooses that explicitly.

## Implementation Order

Follow the migration phases in the plan.

1. Phase 0: prove the stack with `templ`, static asset serving, `internal/management`
   skeleton, and the login page.
2. Phase 1: shared layout, navigation, i18n, session/auth middleware, and dashboard.
3. Phase 2: simpler CRUD pages: config, quota, system, placeholder.
4. Phase 3: auth files and OAuth pages, simplifying interactions as planned.
5. Phase 4: logs page with pagination plus SSE, asset embedding, release cleanup.
6. Phase 5: regression, documentation, deprecation notice, and multi-OS verification.

Do not skip directly to deleting the old web UI. Each phase needs a working,
verified replacement path first.

## Page Migration Rules

Use this mapping from React pages to templ pages:

| React page | templ page | Migration rule |
|---|---|---|
| `LoginPage.tsx` | `login.templ` | Preserve behavior closely. |
| `DashboardPage.tsx` | `dashboard.templ` | Use simple stats cards and htmx refresh. |
| `ConfigPage.tsx` | `config.templ` | Prefer server-side validation and htmx form posts. |
| `AuthFilesPage.tsx` | `authfiles.templ` | Remove drag, multi-select, and batch actions unless re-approved. |
| `AuthFilesOAuthExcludedEditPage.tsx` | `authfiles_oauth_excluded.templ` | Preserve flow. |
| `AuthFilesOAuthModelAliasEditPage.tsx` | `authfiles_oauth_model_alias.templ` | Preserve flow. |
| `OAuthPage.tsx` | `oauth.templ` | Replace client-side modal steps with server-side page steps. |
| `LogsPage.tsx` | `logs.templ` | Replace virtual/infinite scroll with pagination plus SSE. |
| `QuotaPage.tsx` | `quota.templ` | Preserve as a simple table. |
| `SystemPage.tsx` | `system.templ` | Preserve form actions with htmx posts. |
| `PlaceholderPage.tsx` | `placeholder.templ` | Static page. |

## htmx And templ Conventions

- Full browser requests should render a complete layout.
- htmx requests with `HX-Request: true` should return only the needed fragment.
- Prefer HTML fragments over JSON for internal management UI updates.
- Keep handlers small: parse request, call existing service/API logic, render a
  page or fragment.
- Keep reusable page pieces in templ components only after duplication is real.
- Use standard form submissions where htmx adds no value.
- Escape user-controlled log or config values before emitting them in SSE or HTML.

## Auth And Session Rules

- Use cookie-backed sessions as planned.
- Prefer `gorilla/sessions` unless the codebase has already settled on a smaller
  standard-library-only implementation.
- Enforce `HttpOnly`, `Secure` where applicable, and `SameSite`.
- Do not move auth state into client-side JavaScript stores.
- Route protection should be a normal `http.Handler` middleware wrapper.

## Static Assets And i18n

- Serve `htmx.min.js`, optional `alpine.min.js`, compiled CSS, and translation files
  from embedded assets.
- Keep htmx mandatory and Alpine.js optional, limited to small UI state.
- Start by compiling existing SCSS into a single `app.css` to reduce design drift.
- Use `golang.org/x/text/language` plus embedded JSON files for i18n.
- Add tests that fail when required translation keys are missing.

## Release And Compatibility

- The target release path is one Go build that embeds the management UI.
- Remove the separate web UI build from release only after the embedded management
  UI covers the verified replacement path.
- Keep compatibility for external `management.html` hosting during the deprecation
  window if the implementation reaches that phase.
- Before removing `internal/managementasset`, prove that the new `/management/*`
  routes and the old compatibility behavior are intentionally handled.

## Verification Gates

For implementation work, use focused verification first, then broaden as risk grows.

Minimum expected checks by phase:

- Phase 0: `templ generate`, static asset request check, `go test ./...` or a
  narrower relevant test when the full suite is too expensive.
- Phase 1: login and dashboard route tests with `net/http/httptest`.
- Phase 2: form validation tests for config/system plus table rendering checks.
- Phase 3: auth-file CRUD and OAuth step tests.
- Phase 4: SSE `event-stream` test, embedded asset test, release artifact check.
- Phase 5: multi-OS CI or documented local matrix evidence.

When a full verification command cannot be run, state what was skipped and why.

## Practical Search Hints

- Existing management API handlers live under `internal/api/handlers/management`.
- Existing management asset compatibility lives under `internal/managementasset`.
- Existing React UI source lives under `Cli-Proxy-API-Management-Center-main/src`.
- Existing SCSS lives under `Cli-Proxy-API-Management-Center-main/src/styles` and
  component module files.
- Use `rg` and `rg --files` before broad reads.

## Decision Points To Reconfirm

Reconfirm these before making irreversible changes:

- Whether `Cli-Proxy-API-Management-Center-main` will be archived, kept public, or
  kept private.
- Whether external `MANAGEMENT_URL` or `management.html` hosting compatibility
  remains for six months.
- Whether generated templ Go files should be committed.
- Whether Alpine.js is required or htmx plus plain JavaScript is enough.
- The first integrated release version.

