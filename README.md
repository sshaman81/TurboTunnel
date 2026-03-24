# TurboTunnel

TurboTunnel is a tunnel service for exposing local development servers through a public edge.

## Lean MVP Status

Done:

- CLI scaffold with `tt tunnel`
- server scaffold with `ttd serve`
- shared config loading with defaults, JSON config, env vars, and flags
- local development environment for Redis and Postgres
- QUIC transport handshake foundation between client and server
- automatic TCP fallback when QUIC is unavailable
- end-to-end HTTP forwarding from public edge to local upstream
- anonymous route assignment for a connected tunnel session
- Redis-backed route registration and resolution
- edge request router with JSON errors for missing, unknown, and offline routes
- local HTTPS edge listener with generated certificate
- lightweight live CLI status view for `tt tunnel`
- quiet mode now prints only the public URL for scripting
- user-selected route names for persistent local reuse
- local token creation and Redis-backed token validation
- PostgreSQL migration bootstrap for accounts and API tokens
- focused unit tests for config, transport helpers, auth helpers, and migration embedding
- transport package split into client, server, session, helper, and error modules

Not done yet:

- billing and richer account lifecycle

## Local Development

### 1. Start dependencies

```bash
docker compose up -d
```

This starts:

- Redis on `127.0.0.1:6379`
- PostgreSQL on `127.0.0.1:5432`

### 2. Load local environment

```bash
cp .env.example .env
```

If you use Bash:

```bash
set -a
source .env
set +a
```

### 3. Run the CLI

```bash
go run ./cmd/tt tunnel
```

### 4. Run the server

```bash
go run ./cmd/ttd serve
```

The public HTTP entrypoint defaults to `http://localhost:9080`.
The public HTTPS entrypoint defaults to `https://localhost:9443`.

### 5. Quick HTTP forwarding test

Terminal 1:

```bash
python3 -m http.server 3000
```

Terminal 2:

```bash
go run ./cmd/ttd serve
go run ./cmd/ttd migrate
```

Terminal 3:

```bash
go run ./cmd/tt tunnel --server-addr localhost:8080
go run ./cmd/tt tunnel --server-addr localhost:8080 --quiet
go run ./cmd/tt tunnel --server-addr localhost:8080 --route my-dev-api
tt token create --account local-dev --label laptop
```

Quiet mode prints only the assigned public URL.

Terminal 4:

```bash
curl http://localhost:9080/<assigned-route>/
curl -k https://localhost:9443/<assigned-route>/
```

## Config Examples

- CLI config: `configs/cli.example.json`
- server config: `configs/server.example.json`

## Current Lean MVP Ticket Focus

- next larger step: billing and richer account lifecycle
