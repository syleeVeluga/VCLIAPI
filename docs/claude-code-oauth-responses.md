# Claude Code OAuth Accounts And Responses API

This guide shows how to register one or more Claude Code OAuth accounts and use
them through the proxy's OpenAI-compatible Responses API.

## Prerequisites

- The proxy server is running.
- `config.yaml` contains at least one client API key under `api-keys`.
- Management UI is enabled with a management key.

Local development example:

```yaml
host: "127.0.0.1"
port: 8317

remote-management:
  allow-remote: false
  secret-key: "local-management-key"
  disable-control-panel: false

auth-dir: "./auths"

api-keys:
  - "local-dev-api-key"
```

For local UI login, the server may also be started with a runtime management
password, for example:

```powershell
$env:MANAGEMENT_PASSWORD = "local-management-key"
.\bin\VelugaCLIProxyAPI-local.exe -config config.yaml
```

## Register A Claude Code Account

1. Open the management UI:

   `http://127.0.0.1:8317/management/login`

2. Sign in with the management key.

3. Open `OAuth`.

4. Choose `Claude (Anthropic)`.

5. Complete the Anthropic OAuth flow in the browser.

After a successful login, the proxy stores a Claude auth file under the configured
`auth-dir`, for example:

```text
auths/claude-user@example.com.json
```

The server watches the config and auth directory, so newly saved auth files are
loaded into the credential pool automatically.

## Register Multiple Claude Code Accounts

Repeat the same OAuth flow for each Anthropic account.

If the browser keeps reusing the same Anthropic session, sign out from Anthropic
first or use a different browser profile/session before starting the next OAuth
flow. Each successful login creates another `claude-<email>.json` file in
`auth-dir`.

When multiple Claude auth files are active, requests for matching Claude models
can be served from the available account pool. The proxy handles selection,
cooldown, and retry behavior according to the runtime state and configuration.

## Use A Specific Account With A Prefix

For normal pool behavior, no prefix is required. If you need to route a request
to a specific account, assign a `prefix` to that auth file through the management
auth-file fields API or by editing the auth metadata, then call models using:

```text
<prefix>/<model>
```

Example model value:

```text
work/claude-sonnet-4-5-20250929
```

Without `force-model-prefix`, unprefixed model requests may still use prefixed
credentials. Set `force-model-prefix: true` when prefixed credentials should only
be used by explicit `prefix/model` requests.

## Use The Account Through The Responses API

Yes. After at least one Claude Code OAuth account is registered and active, an
external client can call the proxy's OpenAI-compatible Responses API:

```text
POST http://127.0.0.1:8317/v1/responses
Authorization: Bearer local-dev-api-key
```

Use the proxy client API key from `api-keys`, not the management key.

First list available models:

```powershell
curl.exe -s `
  -H "Authorization: Bearer local-dev-api-key" `
  http://127.0.0.1:8317/v1/models
```

Then use one of the returned Claude model IDs:

```powershell
curl.exe -s `
  -X POST http://127.0.0.1:8317/v1/responses `
  -H "Authorization: Bearer local-dev-api-key" `
  -H "Content-Type: application/json" `
  -d '{
    "model": "claude-sonnet-4-5-20250929",
    "input": "Write a short status update for a completed local proxy setup."
  }'
```

Streaming is also supported:

```powershell
curl.exe -N `
  -X POST http://127.0.0.1:8317/v1/responses `
  -H "Authorization: Bearer local-dev-api-key" `
  -H "Content-Type: application/json" `
  -d '{
    "model": "claude-sonnet-4-5-20250929",
    "input": "Stream a concise hello message.",
    "stream": true
  }'
```

## Expose The API To Another Machine

The local example binds to `127.0.0.1`, so only the same machine can connect. To
allow another machine to use the Responses API, bind the API server to a reachable
interface, for example:

```yaml
host: "0.0.0.0"
port: 8317
```

Keep `remote-management.allow-remote: false` unless remote operators really need
the management API. The model APIs and management APIs are separate surfaces:
external Responses API clients need an `api-keys` bearer token, while management
routes require the management key and management access rules.

When exposing the server outside localhost, put it behind a trusted network,
firewall, VPN, reverse proxy, or TLS termination, and rotate the client API key
if it has been shared broadly.
