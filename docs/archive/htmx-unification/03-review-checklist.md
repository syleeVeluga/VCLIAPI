# Cold Review Checklist

Use this checklist for each local PR-equivalent branch before merging to `main`.

## General

- Does the diff match the declared PR scope?
- Are unrelated formatting, cleanup, or refactors absent?
- Are generated files handled according to the plan?
- Are docs and implementation consistent?
- Are skipped checks explicitly documented?

## Architecture

- New management UI code lives under `internal/management`.
- New routes use `net/http` and `ServeMux`.
- Handlers remain thin: parse, call service/API logic, render.
- htmx fragment routes do not return full layouts.
- Full-page routes do not depend on client-side state stores.

## Security

- User-controlled HTML/log/config output is escaped.
- Session cookies use safe flags.
- Protected routes have middleware tests.
- No tokens or auth files are logged.
- OAuth state transitions preserve existing safety assumptions.

## Compatibility

- Existing management API behavior remains stable unless the PR explicitly changes it.
- `internal/managementasset` is not removed before replacement proof.
- External `management.html` or `MANAGEMENT_URL` compatibility is handled according
  to the active PR phase.

## Verification

- Route tests cover normal and htmx requests where both exist.
- SSE tests verify `text/event-stream`.
- i18n tests catch missing required keys.
- Build/release checks match the PR phase.
