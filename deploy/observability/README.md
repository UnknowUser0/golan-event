# Observability

Every service exports OpenTelemetry (traces, metrics, logs) over OTLP to
`OTEL_EXPORTER_OTLP_ENDPOINT`. Errors also go to Sentry when `SENTRY_DSN` is set.

- **Local**: the `observability` profile runs `grafana/otel-lgtm` (collector +
  Loki + Tempo + Mimir + Grafana) in one container. Grafana:
  http://localhost:3300 (dev image, anonymous admin, bound to 127.0.0.1).
- **Production (Phase 7)**: the same OTLP endpoint points at a collector on
  k3s that ships to separately run Loki/Tempo/Mimir with retention, plus
  alert rules (error rate, p99 latency, Kafka lag, oversell guard) and
  dashboards kept in this folder as code.
