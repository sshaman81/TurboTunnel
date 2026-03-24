# Configs

This directory will hold local, development, and deployment configuration files for TurboTunnel.

Planned contents:

- local development templates
- edge server examples
- Redis and Postgres integration config
- deployment-specific overrides

For a quick local setup, use the repository-level `docker-compose.yml` and `.env.example`.

## Current Config Loading Order

Both binaries follow the same precedence:

1. defaults
2. JSON config file via `--config`
3. environment variables
4. command-line flags

## CLI Config

Binary: `tt`

Supported fields:

- `port`
- `server_addr`
- `quiet`

Environment variables:

- `TT_PORT`
- `TT_SERVER_ADDR`
- `TT_QUIET`

Example:

```bash
go run ./cmd/tt --config ./configs/cli.example.json --port 4040
```

## Server Config

Binary: `ttd`

Supported fields:

- `listen_addr`
- `redis_addr`
- `database_dsn`

Environment variables:

- `TT_LISTEN_ADDR`
- `TT_REDIS_ADDR`
- `TT_DATABASE_DSN`

Example:

```bash
go run ./cmd/ttd --config ./configs/server.example.json --listen-addr :9090
```
