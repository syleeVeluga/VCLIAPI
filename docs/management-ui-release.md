# Management UI Release Path

The management UI is moving to the embedded Go-rendered `/management/*` routes.
The server-rendered UI is built into the Go binary through `embed.FS` assets and
templ-generated renderers.

## Build Commands

Run these commands before a release build:

```powershell
go run github.com/a-h/templ/cmd/templ generate
go test ./internal/management/...
go build -o bin/VelugaCLIProxyAPI.exe ./cmd/server
```

The Docker build remains a Go build only; it does not run the old CPAMC
React/Vite/Bun build.

## Routes

- `/management/*`: embedded server-rendered management UI.
- `/management.html`: deprecated compatibility route for the legacy CPAMC
  single-file UI.

## Compatibility Window

`/management.html` remains available when a local `management.html` asset exists
and `remote-management.disable-control-panel` is false. Responses include:

```text
X-Veluga-Management-UI: deprecated-management-html
```

Keep `internal/managementasset` during this compatibility window. It should only
be removed after `/management/*` fully covers the required management workflows
and the compatibility window is intentionally closed.
