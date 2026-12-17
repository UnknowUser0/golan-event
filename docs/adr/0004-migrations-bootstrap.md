# ADR 0004 — Migrations and idempotent bootstrap

Status: accepted (Phase 0; implemented per service from Phase 1) · Date: 2026-12-17

## Decision
- **Migrations**: goose, SQL files embedded in each service binary
  (`embed.FS`). At startup a service takes a PostgreSQL advisory lock keyed by
  its schema name, runs pending migrations, then releases the lock, so N
  replicas starting together migrate exactly once. Also exposed as
  `<svc> migrate up|down|status`.
- **Expand → contract**: a breaking schema change ships as (1) add new column/
  table and dual-write, (2) backfill, (3) switch reads, (4) drop the old one in
  a later release. Never rename or drop in the same release that stops using.
- **Seeds** are idempotent (`INSERT ... ON CONFLICT DO NOTHING`).
- **Ensure provisioning** at startup, create-if-missing, never destructive:
  Kafka topics, NATS streams/consumers, Meilisearch indexes + settings, Qdrant
  collections (with backfill when newly created), S3 buckets, Novu workflows
  (synced from code via the API, GitOps style).
- **Health**: every service serves `/healthz` (process alive) and `/readyz`
  (dependencies reachable, migrations done). Compose waits on healthchecks.
- **Test**: from empty volumes, bring the stack up twice; the second run must
  change nothing.
