# ADR 0001 — Architecture: gRPC microservices behind Envoy

Status: accepted (Phase 0) · Date: 2026-12-17

## Context
Golan Event must survive war-ticket spikes (default load target: 50,000
concurrent users, spec §12) with no downtime, no overselling and no cheating.
The hot path is queue → inventory → order; everything else is ordinary CRUD.

## Decision
- 14 Go services (`services/<name>-svc`), pure gRPC (grpc-go), contracts in
  `proto/` built with buf. REST for browsers comes from Envoy's gRPC-JSON
  transcoder using `google.api.http` annotations, so there is one contract.
- One Go module at the repo root. Code goes in `pkg/` only when two or more
  services use it.
- Envoy is the only public entry: JWT (Logto JWKS), CORS, local + global rate
  limit, retries, circuit breakers. Cloudflare + Turnstile sit in front.
- Each service owns one PostgreSQL schema and never reads another's. Cross-
  service state changes go through a transactional outbox → Kafka, and multi-
  step flows (order → payment → ticket) are sagas with compensations.
- SvelteKit (adapter-node) is the web app and BFF; Tauri v2 wraps the same UI
  for mobile.

## Consequences
- Extra moving parts (Envoy, Kafka, NATS) cost ops time; in exchange the hot
  path scales independently and one slow service cannot take the rest down.
- Phase 0 ships the gateway without service routes or the transcoder: those
  need the first service protos (Phase 1).
