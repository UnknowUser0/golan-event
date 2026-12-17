# Observability

Every service exports OpenTelemetry (traces, metrics, logs) over OTLP to
`OTEL_EXPORTER_OTLP_ENDPOINT`. Errors also go to Sentry when `SENTRY_DSN` is
set: Go services send Error-level logs and Internal/Unknown RPC failures, the
web app sends unknown server and browser errors, the mobile app reads
`VITE_SENTRY_DSN`. None of them send cookies, headers, bodies or user info.

- **Local**: the `observability` profile (part of `core`) runs
  `grafana/otel-lgtm` (collector + Loki + Tempo + Prometheus + Grafana) in one
  container. Grafana: http://localhost:3300 (dev image, anonymous admin,
  bound to 127.0.0.1).
- **Production**: point `OTEL_EXPORTER_OTLP_ENDPOINT` at an OpenTelemetry
  collector that ships to Loki, Tempo and Mimir (Grafana Cloud's free tier
  or self-hosted LGTM). The URL is the only change; no service code differs.

## Alerts

`alerts.yaml` holds the rules spec §13 asks for, as a Prometheus rule file
that Prometheus, the Mimir ruler or Grafana alerting can load:

| Alert | Fires when |
|---|---|
| `HighRPCErrorRate` | over 2% of a service's RPCs end in a server fault (Internal, Unknown, Unavailable, DeadlineExceeded, DataLoss) for 5 minutes |
| `SlowCheckout` | `CreateOrder` p99 is over 2s for 5 minutes (the load test holds 1.5s) |
| `PaymentReconcileMismatch` | payment-svc's reconciliation found any order where our records and Midtrans differ |

Expected outcomes (sold out, queue full, not found, bad input) never count
as errors. `make alerts-check` validates the file with promtool; the queries
were checked against the metrics the local stack actually exports. Where
alerts are delivered (email, Slack, PagerDuty) is set in the alerting tool,
not here.
