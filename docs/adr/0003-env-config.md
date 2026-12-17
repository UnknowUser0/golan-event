# ADR 0003 — One .env, URL + credentials only; Compose profiles

Status: accepted (Phase 0) · Date: 2026-12-17

## Decision
- A single root `.env.example`, grouped by dependency. Every dependency is a
  URL (or host/port where a third-party image needs it) plus credentials.
  There is no "cloud vs self-host" switch: services only see a URL.
- `COMPOSE_PROFILES` picks which local containers run. Every container has a
  profile named after its dependency plus the presets `core` and/or `full`.
  Dropping a profile and changing its URL moves that dependency to a managed
  service; `depends_on: required: false` lets dependents start without it.
- Fail fast, no silent defaults for secrets:
  - Compose uses `${VAR:?}` so it refuses to start with a missing secret.
  - Go services read config through `pkg/config`, which reports every missing
    variable at once, and `Secret()` refuses `dev-only` placeholders when
    `APP_ENV=production`.
- `.env.example` ships `dev-only` placeholders so `cp .env.example .env &&
  docker compose up` works on a fresh clone. They are not secrets.

## Object storage: SeaweedFS instead of MinIO for local dev
MinIO stopped publishing community container images, so a pinned MinIO tag
would stop receiving fixes. Local S3 is SeaweedFS (`chrislusf/seaweedfs`,
Apache-2.0), which reads admin credentials from `AWS_ACCESS_KEY_ID` /
`AWS_SECRET_ACCESS_KEY`. Services only use the S3 API, so production can use
any S3-compatible store (R2, S3, a self-hosted SeaweedFS cluster).
