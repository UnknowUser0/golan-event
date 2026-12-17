# k3s manifests

Production runs on k3s (spec §13). Local development uses Compose
(`deploy/compose`); both read the same variable names (spec §8).

## What is here

| File | Contents |
|---|---|
| `namespace.yaml` | Namespace `golan` and a NetworkPolicy: pods accept traffic only from the namespace and from kube-system (Traefik). |
| `services.yaml` | The 14 Go services, a Deployment and a Service each. gRPC on 9000, `/healthz` and `/readyz` on 8080. queue, inventory and order start with 2 replicas. |
| `gateway.yaml` | web (SvelteKit), Envoy (gRPC-Web, JWT, rate limit) and the ratelimit service. |
| `platform.yaml` | Logto, the one-shot `logto-bootstrap` Job, Centrifugo, imgproxy and ClamAV. |
| `autoscaling.yaml` | HPAs for the war path (queue, inventory, order, envoy, web) and a PodDisruptionBudget. |
| `backup.yaml` | Nightly `pg_dump` (02:00 WIB) into the `backups` PVC, weekly restore test (Sunday 04:00 WIB). |
| `ingress.yaml` | Traefik Ingress with TLS. Hosts are examples. |
| `split-env.sh` | Splits a filled-in `.env` into `config.env` (ConfigMap) and `secrets.env` (Secret). |

Pods run as non-root with a read-only root filesystem, no privilege
escalation and all capabilities dropped. Logto and ClamAV are the exceptions:
their images need root at start.

## Not in these manifests

Stateful dependencies are not deployed here. Use a managed service or an
operator, and point the variables at it:

| Dependency | Variables |
|---|---|
| PostgreSQL 18 | `POSTGRES_*`, `DATABASE_URL`, `LOGTO_DB_URL`, `RESTORE_TEST_URL` |
| Redis | `REDIS_HOST`, `REDIS_PORT`, `REDIS_URL` |
| Kafka | `KAFKA_BROKERS`, `KAFKA_SASL_USERNAME`, `KAFKA_SASL_PASSWORD` |
| NATS | `NATS_URL` |
| Meilisearch | `MEILI_URL`, `MEILI_API_KEY` |
| Qdrant | `QDRANT_URL`, `QDRANT_API_KEY` |
| S3-compatible storage | `S3_*` |
| Novu | `NOVU_API_URL`, `NOVU_API_KEY` |
| Embedding model | `EMBEDDING_*` |
| OpenTelemetry collector | `OTEL_EXPORTER_OTLP_ENDPOINT` |

The fakes used locally (`fake-midtrans`, `fake-iris`, `fake-novu`,
`fake-embeddings`, mailpit) are not deployed. Set the real URLs and keys.

## Deploy

1. Build and push the images, then set their registry and tag in
   `kustomization.yaml` under `images` (every `CHANGE-ME`).
2. Set the hosts in `ingress.yaml` and the matching public URLs in your env
   file (`WEB_ORIGIN`, `API_URL`, `LOGTO_ENDPOINT`, `CENTRIFUGO_PUBLIC_URL`,
   `IMGPROXY_URL`, `S3_PUBLIC_ENDPOINT`, the Midtrans webhook URLs).
3. Create the TLS secret `golan-tls` in namespace `golan` (cert-manager or by
   hand).
4. Fill in a production env file from `.env.example`. Every secret has to be
   set: nothing falls back to a default.
5. Split it and apply:

   ```sh
   deploy/k8s/split-env.sh .env.production
   kustomize build --load-restrictor LoadRestrictionsNone deploy/k8s | kubectl apply --server-side -f -
   ```

   `config.env` and `secrets.env` are gitignored. Delete them once applied.
   Server-side apply is needed because `envoy-config` carries the 220 KB proto
   descriptor, which is too big for client-side apply's annotation.
6. The `logto-bootstrap` Job registers the Logto applications and API
   resource. A Job's template can't change, so delete the old Job before
   applying a new image tag.

`make k8s-check` builds the manifests from `.env.example` in a scratch
directory, validates them against the Kubernetes 1.33 schema and checks that
every key a pod reads exists. It is part of `make check`.

## Backups

The CronJobs run `deploy/backup/backup.sh` and `restore-test.sh`, the same
scripts as `make backup` and `make backup-test` locally. The restore test
restores the latest dump into a scratch database, compares row counts per
table with the counts taken at dump time, and fails the Job on a mismatch.

The `backups` PVC sits on the cluster's storage. Copy the dumps off the node
as well (for example to object storage), or a lost node takes the backups
with it.

## Known limits

- ClamAV keeps its signatures in an emptyDir, so each restart downloads them
  again. A PVC or a freshclam sidecar fixes that.
- The manifests pass schema validation and were accepted by a k3s v1.33 API
  server. The pods have not been started in a real cluster yet, so the first
  deploy is also the first runtime test.
