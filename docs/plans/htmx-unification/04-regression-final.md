# Regression And Final Verification

## Final State

- `/management/*` serves the embedded Go-rendered management UI.
- `/static/*` serves the embedded htmx/CSS assets used by the management UI.
- `/management.html` remains as deprecated CPAMC compatibility and emits
  `X-Veluga-Management-UI: deprecated-management-html`.
- `internal/managementasset` remains in place for the compatibility window.
- CPAMC documentation now points new release work at the embedded UI path.

## Verification Matrix

| Target | Command | Result |
|---|---|---|
| Windows local tests | `go test ./...` | Passed |
| Windows release build | `go build -o bin\VelugaCLIProxyAPI-pr009.exe ./cmd/server` | Passed |
| Linux amd64 cross-build | `$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"; go build -o bin\VelugaCLIProxyAPI-pr009-linux-amd64 ./cmd/server` | Passed |
| FreeBSD amd64 cross-build | `$env:GOOS="freebsd"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"; go build -o bin\VelugaCLIProxyAPI-pr009-freebsd-amd64 ./cmd/server` | Passed |

Linux and FreeBSD entries are cross-build checks, not runtime execution tests.
Temporary build artifacts were removed after verification.

## Release Notes

- Run `go run github.com/a-h/templ/cmd/templ generate` before building from a
  clean checkout.
- Do not run the CPAMC React/Vite/Bun build as part of the VelugaCLIProxyAPI
  release path.
- Keep `/management.html` only as compatibility until the deprecation window is
  intentionally closed.
