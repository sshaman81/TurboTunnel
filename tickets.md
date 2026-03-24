# TurboTunnel Ticket Breakdown

Source: `LMessenger.txt` PRD v3.0  
Purpose: break the PRD into concrete implementation tickets so we can work through them one by one.

## How To Use This File

- Pick one ticket at a time.
- Mark it as `in progress` when we start.
- Mark it as `done` when code, docs, and basic verification are complete.
- Keep scope tight. If a ticket grows too large, split it.

---

## Phase 1: MVP

### TT-001: Bootstrap repository structure

- Status: `done`
- Goal: create the initial project layout for CLI, tunnel client, server, shared packages, and configs.
- Deliverables:
- `cmd/tt`
- `cmd/ttd`
- `internal/` packages for transport, routing, auth, config, tui
- `configs/` for local/dev deployment
- `Makefile` or task runner
- Acceptance:
- project builds successfully
- clear package boundaries exist for client and server

### TT-002: Define configuration system

- Status: `done`
- Goal: add config loading for CLI and server using env vars, flags, and config file support.
- Deliverables:
- typed config structs
- validation for required fields
- environment-specific defaults
- Acceptance:
- invalid config fails fast with helpful errors
- CLI and server both load config predictably

### TT-003: Implement basic tunnel client CLI

- Status: `done`
- Goal: create the `tt` CLI entrypoint and `tt tunnel --port <port>` command.
- Deliverables:
- Cobra or standard Go CLI command structure
- flag parsing for port, hostname, quiet mode
- startup logging
- Acceptance:
- command starts without panic
- port flag is required or has a safe default

### TT-004: Implement tunnel server entrypoint

- Status: `done`
- Goal: create the public edge/server binary that accepts tunnel connections and forwards traffic.
- Deliverables:
- server bootstrap
- listener setup
- graceful shutdown
- Acceptance:
- server starts locally
- shutdown closes listeners cleanly

### TT-005: QUIC transport foundation

- Status: `done`
- Goal: add QUIC-based client/server transport using `quic-go`.
- Deliverables:
- session establishment
- stream open/close lifecycle
- basic request forwarding channel
- Acceptance:
- client connects to server over QUIC
- a forwarded request reaches the local upstream

### TT-006: Silent TCP fallback

- Status: `done`
- Goal: detect blocked UDP quickly and fall back to TCP automatically.
- Deliverables:
- fallback timer and retry logic
- transport state reporting
- Acceptance:
- blocked QUIC path falls back without user action
- UI/log shows connected transport type

### TT-007: HTTP forwarding pipeline

- Status: `done`
- Goal: proxy incoming HTTP traffic from public edge to local target port.
- Deliverables:
- request forwarding
- response streaming
- header preservation rules
- timeout handling
- Acceptance:
- HTTP requests round-trip successfully
- common headers survive proxying correctly

### TT-008: Local upstream health handling

- Status: `todo`
- Goal: detect whether the requested local port is reachable and surface useful errors.
- Deliverables:
- upstream dial checks
- user-friendly error messages
- reconnect behavior when app starts later
- Acceptance:
- missing local app produces clear error
- tunnel recovers when local app becomes available

### TT-009: Anonymous subdomain assignment

- Status: `done`
- Goal: issue random subdomains with 1-hour TTL for unauthenticated users.
- Deliverables:
- random readable name generator
- TTL persistence
- expiration handling
- Acceptance:
- anonymous user receives a public URL
- expired mappings are removed automatically

### TT-010: Registered user persistent subdomains

- Status: `done`
- Goal: assign one stable human-readable subdomain per registered user.
- Deliverables:
- user-to-subdomain model
- reservation rules
- reconnect reuse behavior
- Acceptance:
- same user gets same subdomain across sessions
- collision handling is deterministic

### TT-011: Redis routing layer

- Status: `done`
- Goal: store subdomain-to-connection routing in Redis.
- Deliverables:
- mapping schema
- read/write helpers
- TTL support for anonymous tunnels
- Acceptance:
- any edge can resolve active tunnel destination from Redis
- stale mappings are cleaned up safely

### TT-012: Edge request router

- Status: `done`
- Goal: route incoming requests by host/subdomain to the correct active tunnel.
- Deliverables:
- hostname parsing
- Redis lookup
- fallback responses for inactive tunnels
- Acceptance:
- requests to active subdomains are routed correctly
- inactive subdomains return clear error response

### TT-013: On-demand TLS integration

- Status: `done`
- Goal: configure Caddy or equivalent edge TLS automation for public subdomains.
- Deliverables:
- TLS provisioning config
- local/dev instructions
- tunnel domain routing integration
- Acceptance:
- new subdomains receive valid HTTPS
- first-request certificate flow is documented

### TT-014: Account and token model

- Status: `done`
- Goal: create minimal auth model for registered users and CLI tokens.
- Deliverables:
- user table
- API token generation/storage
- token validation middleware
- Acceptance:
- authenticated CLI can claim persistent tunnel
- invalid tokens are rejected cleanly

### TT-015: PostgreSQL schema bootstrap

- Status: `done`
- Goal: define the initial database schema for users, tokens, subdomains, and audit basics.
- Deliverables:
- migration system
- initial schema files
- seed/dev setup
- Acceptance:
- schema can be created from scratch automatically
- migrations are repeatable in development

### TT-016: SSH zero-install tunnel mode

- Status: `todo`
- Goal: support `ssh -R` based tunneling for users without installing the CLI.
- Deliverables:
- SSH server endpoint
- reverse port forwarding integration
- stdout URL assignment
- Acceptance:
- an SSH command can expose a local port publicly
- assigned URL is printed immediately

### TT-017: SSH token authentication

- Status: `todo`
- Goal: support authenticated SSH mode via token or registered key.
- Deliverables:
- username token parsing or key matching
- account lookup
- permission checks
- Acceptance:
- authenticated SSH users receive persistent routing
- unauthorized SSH attempts are rejected

### TT-018: CLI TUI foundation

- Status: `done`
- Goal: build the initial terminal UI for live tunnel status.
- Deliverables:
- public URL display
- status indicator
- request log panel
- bandwidth summary
- Acceptance:
- TUI updates in real time
- user can identify tunnel state at a glance

### TT-019: `--quiet` CLI mode

- Status: `done`
- Goal: support CI-friendly output that prints only what automation needs.
- Deliverables:
- minimal output mode
- stable URL line or machine-parseable output
- Acceptance:
- quiet mode suppresses TUI
- output remains script-friendly

### TT-020: Connection resilience across sleep/wake

- Status: `todo`
- Goal: reconnect tunnels without changing persistent URL after brief disconnects.
- Deliverables:
- reconnect strategy
- stale session cleanup
- persistent identity reuse
- Acceptance:
- laptop sleep/wake does not require manual tunnel recreation
- persistent URL remains unchanged after reconnect

### TT-021: Graceful edge handling for inactive tunnels

- Status: `todo`
- Goal: define responses when a subdomain exists but the client is offline.
- Deliverables:
- offline response page or JSON
- status codes
- retry guidance
- Acceptance:
- user sees a clear inactive-tunnel response
- no ambiguous 500-style failure leaks through

### TT-022: Rate limiting middleware

- Status: `todo`
- Goal: add per-subdomain request rate limits backed by Redis.
- Deliverables:
- sliding window or token bucket logic
- plan-based limits
- response headers
- Acceptance:
- excessive traffic is throttled predictably
- rate-limit headers are returned on responses

### TT-023: Basic phishing detection rules

- Status: `todo`
- Goal: inspect HTML responses and flag obvious phishing patterns.
- Deliverables:
- lightweight rule engine
- brand/title checks
- login-form detection
- scoring thresholds
- Acceptance:
- suspicious content is scored
- high-confidence cases can be blocked or flagged

### TT-024: Abuse event logging

- Status: `todo`
- Goal: record security and moderation events for later review.
- Deliverables:
- immutable-style event table or append-only log
- event types and severity
- timestamps and actor metadata
- Acceptance:
- phishing/rate-limit/auth events are queryable
- logs can support manual review workflows

### TT-025: Installation script

- Status: `todo`
- Goal: provide one-command installation for the CLI.
- Deliverables:
- install script
- platform detection
- checksum or version fetch logic
- Acceptance:
- fresh machine can install CLI with one command
- script failure messages are actionable

### TT-026: Public status page

- Status: `todo`
- Goal: create a simple status endpoint/page for service visibility.
- Deliverables:
- uptime status page
- component health checks
- Acceptance:
- edge, Redis, and database health are visible

### TT-027: Local development environment

- Status: `done`
- Goal: make local setup easy for development and testing.
- Deliverables:
- Docker Compose or equivalent for Redis/Postgres
- env examples
- run instructions
- Acceptance:
- a new developer can boot the stack locally without guesswork

### TT-028: Observability foundation

- Status: `todo`
- Goal: add structured logs and basic metrics for client and server.
- Deliverables:
- request logs
- connection metrics
- error counters
- Acceptance:
- failures are diagnosable from logs
- core tunnel metrics are visible

### TT-029: Backup and restore baseline

- Status: `todo`
- Goal: define backup process for Postgres and validate restore basics.
- Deliverables:
- backup config docs
- restore checklist
- Acceptance:
- basic restore procedure is documented and testable

### TT-030: Launch documentation page

- Status: `todo`
- Goal: write the first usable docs for install, tunnel command, auth, and SSH mode.
- Deliverables:
- quickstart
- authenticated tunnel setup
- SSH examples
- troubleshooting notes
- Acceptance:
- a new user can reach first successful tunnel from docs alone

---

## Phase 2: Growth

### TT-031: Webhook Inspector UI

- Status: `todo`
- Goal: add `localhost:4040` inspector for captured requests and responses.

### TT-032: Request replay and edit-replay

- Status: `todo`
- Goal: replay captured webhook requests with optional edits.

### TT-033: AI Agent mode

- Status: `todo`
- Goal: add `--mode agent` with structured JSON events and no TUI.

### TT-034: Agent heartbeat events

- Status: `todo`
- Goal: emit regular machine-readable tunnel health events.

### TT-035: Local `/healthz` tunnel endpoint

- Status: `todo`
- Goal: expose tunnel liveness for automation.

### TT-036: UDP tunnel support

- Status: `todo`
- Goal: implement raw UDP forwarding for supported use cases.

### TT-037: UDP quota enforcement

- Status: `todo`
- Goal: enforce the free-tier UDP bandwidth sub-cap.

### TT-038: Multi-region edge deployment

- Status: `todo`
- Goal: add region-aware routing for India, EU, and US East.

### TT-039: Redis cluster migration

- Status: `todo`
- Goal: scale routing storage beyond a single Redis node.

### TT-040: Wildcard TLS migration

- Status: `todo`
- Goal: move from on-demand cert issuance to wildcard strategy where needed.

### TT-041: CLI auto-update

- Status: `todo`
- Goal: add safe update checks and upgrade flow for CLI users.

### TT-042: GitHub Actions integration

- Status: `todo`
- Goal: provide CI-friendly GitHub Action support for TurboTunnel.

---

## Phase 3: Monetization

### TT-043: Stripe billing integration

- Status: `todo`
- Goal: implement subscriptions for Pro and Team tiers.

### TT-044: Plan enforcement engine

- Status: `todo`
- Goal: enforce bandwidth, domains, tunnels, and rate limits by plan.

### TT-045: Custom domain support

- Status: `todo`
- Goal: allow Pro users to map their own domains via CNAME.

### TT-046: Region pinning for paid plans

- Status: `todo`
- Goal: let Pro users select a preferred serving region.

### TT-047: Usage overage throttling

- Status: `todo`
- Goal: throttle rather than hard-stop users who exceed included usage.

### TT-048: Team workspaces

- Status: `todo`
- Goal: add shared subdomains, membership, and permissions.

### TT-049: SSO integration

- Status: `todo`
- Goal: support Google Workspace and GitHub Org login.

### TT-050: Audit log export

- Status: `todo`
- Goal: provide team-level export for request and admin history.

---

## Phase 4: Scale

### TT-051: Public API for tunnel management

- Status: `todo`
- Goal: expose programmatic control over tunnel lifecycle and config.

### TT-052: Terraform or Pulumi provider

- Status: `todo`
- Goal: support infrastructure-style provisioning of TurboTunnel resources.

### TT-053: Self-hosted or on-prem distribution

- Status: `todo`
- Goal: package a deployable self-hosted edition.

### TT-054: SDK for Go

- Status: `todo`
- Goal: allow Go applications to create/manage tunnels directly.

### TT-055: SDK for Python

- Status: `todo`
- Goal: allow Python applications to create/manage tunnels directly.

### TT-056: SDK for Node.js

- Status: `todo`
- Goal: allow Node.js applications to create/manage tunnels directly.

### TT-057: Enterprise readiness baseline

- Status: `todo`
- Goal: prepare for SLA, compliance, and dedicated edge requirements.

---

## Recommended Build Order

1. TT-001 Bootstrap repository structure
2. TT-002 Define configuration system
3. TT-003 Implement basic tunnel client CLI
4. TT-004 Implement tunnel server entrypoint
5. TT-005 QUIC transport foundation
6. TT-007 HTTP forwarding pipeline
7. TT-011 Redis routing layer
8. TT-012 Edge request router
9. TT-009 Anonymous subdomain assignment
10. TT-010 Registered user persistent subdomains
11. TT-014 Account and token model
12. TT-015 PostgreSQL schema bootstrap
13. TT-006 Silent TCP fallback
14. TT-016 SSH zero-install tunnel mode
15. TT-018 CLI TUI foundation
16. TT-019 `--quiet` CLI mode
17. TT-020 Connection resilience across sleep/wake
18. TT-022 Rate limiting middleware
19. TT-023 Basic phishing detection rules
20. TT-025 Installation script
21. TT-030 Launch documentation page

---

## Best First Ticket

Start with `TT-001 Bootstrap repository structure`.

Why this first:

- everything else depends on clean project layout
- the repo is almost empty right now
- it gives us a strong base for client/server work next
