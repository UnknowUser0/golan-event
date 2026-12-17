# ADR 0002 — Kafka for events, NATS JetStream for jobs

Status: accepted (Phase 0) · Date: 2026-12-17

## Decision
- **Kafka = domain events**: facts in past tense ("OrderPaid",
  "TicketIssued"). Many consumers, replayable, ordered per key, produced only
  from a service's transactional outbox.
- **NATS JetStream = jobs**: requests to do work ("SendEmail", "ScanUpload",
  "ReconcileDay"). One worker group, ack/redelivery, per-message retry limits.
- The same message type never goes to both. A consumer that reacts to an event
  by needing work done publishes a separate job.

## Why two systems
Kafka is the right log for an audit trail and saga choreography, but it is a
poor work queue (no per-message ack/delay). JetStream is a good work queue but
we don't want our source-of-truth event history in it.

## Local vs production
Local: single-node KRaft Kafka (replication factor 1) and single-node NATS.
Production: 3 Kafka brokers (RF 3, min ISR 2) and a 3-node NATS cluster.
Topics/streams are created by each service's ensure step (§8a); broker
auto-create is off so a typo fails loudly.
