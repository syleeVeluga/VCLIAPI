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
- `/management.html`: removed legacy CPAMC single-file UI route.

## Legacy Compatibility

`/management.html`, the CPAMC React/Vite/Bun source tree, and
`internal/managementasset` have been removed. Release builds should use the
embedded `/management/*` UI only.
