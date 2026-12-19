# Deploy

Two ways to run Golan Event outside a laptop. Both read the variables in
[`.env.example`](../.env.example) (every variable is explained there).

| | Dokploy (`deploy/dokploy`) | k3s (`deploy/k8s`) |
|---|---|---|
| For | A test or small environment on one or more Docker hosts | Production |
| Unit of deploy | One Compose per service | Kustomize manifests |
| Stateful infra (Postgres, Redis, Kafka, NATS, S3, ...) | Own Compose each, same Dokploy project | Not in the manifests: managed service or a separate chart |
| Config | Each service's **Environment** tab | `config.env` + `secrets.env` from `split-env.sh` |
| Domains and TLS | Each service's **Domains** tab (Traefik + Let's Encrypt) | `ingress.yaml` (Traefik + the `golan-tls` secret) |

Local development is not here: run `docker compose up` from the repo root
(`compose.yaml`, see the main README). Shared configuration files (Envoy,
Centrifugo, backup scripts, alert rules, Postgres init) live in
[`config/`](../config) and are used by Compose, Dokploy and k3s alike.

---

## First super admin

Easiest: open `/siapkan` on the site while no super admin exists. Sign in with Google (verified email), then enter the
setup code. The code is `SETUP_CODE` if you set it in Backend, Environment; otherwise user-svc prints a random one once at
start (`FIRST SETUP ... setup_code=...` in the user-svc log). Ten wrong tries lock the page for 15 minutes.

Or by email:

1. In Dokploy, Backend, Environment, set `BOOTSTRAP_SUPERADMIN_EMAIL=<your Google email>` and redeploy.
2. Open the site and sign in with that Google account. The email must be verified by Google.
3. The first `GetMe` call after sign-in grants `super_admin` (audited as `bootstrap`). A **Workspace** switcher with **Admin** now shows in the left menu.

This only works while nobody is a super admin; afterwards the variable is ignored with a warning in the user-svc log.
Add more with `docker compose exec user-svc /app grant-superadmin --email <addr>` (Dokploy: the Backend's user-svc terminal).
You can empty the variable once the first one exists.

## WhatsApp verification (WAHA)

Phone numbers are verified with a 6-digit code sent through your WAHA server. In Backend, Environment set `WAHA_URL`
(e.g. `http://waha:3000`), `WAHA_API_KEY` and, if it is not `default`, `WAHA_SESSION`. Leave `WAHA_URL` empty to switch the feature off.

## Dokploy

### The idea

Every service is deployed as if it lived on its own server. Nothing is shared
through Docker networks or volumes, so any service can be moved to another
host by changing one address.

- **HTTP services get a domain** and are reached over `https://`.
  They are never published on a host port.
- **Services that must stay TCP** (PostgreSQL, Redis, NATS, Kafka, ClamAV,
  Qdrant, gRPC) publish a port and are reached by `<server public IP>:<port>`.
- **Backend and Frontend** are built by Dokploy from this repository
  (GitHub provider). Everything else is a **Raw** Compose pasted from
  `deploy/dokploy/raw/`.
- **Envoy belongs to the Backend**: it is the Backend's gateway and lives in
  `backend.yaml` with the Go services.
- Backend and Frontend talk plain **http** (server to server). The browser
  only ever sees https domains.

### Services

Create one **Compose** service per row in one Dokploy project. `Raw` rows
paste the file as Compose Type "Docker Compose", Source "Raw".

| Dokploy service | Source | Compose file | Domain tab (service : port) | Published TCP port |
|---|---|---|---|---|
| Postgres | Raw | `raw/postgres.yaml` | none | 5432 |
| Redis | Raw | `raw/redis.yaml` | none | 6379 |
| Kafka | Raw | `raw/kafka.yaml` | none | 29092 |
| NATS | Raw | `raw/nats.yaml` | none | 4222 |
| S3 | Raw | `raw/s3.yaml` | `s3` : 8333 | none |
| ClamAV | Raw | `raw/clamav.yaml` | none | 3310 |
| Logto | Raw | `raw/logto.yaml` | `logto` : 3001 (user-facing), `logto` : 3002 (admin) | 3001 (Envoy fetches JWKS) |
| Centrifugo | Raw | `raw/centrifugo.yaml` | `centrifugo` : 8000 | none |
| Meilisearch | Raw | `raw/meilisearch.yaml` | `meilisearch` : 7700 | none |
| Qdrant | Raw | `raw/qdrant.yaml` | none | 6333 |
| Imgproxy | Raw | `raw/imgproxy.yaml` | `imgproxy` : 8080 | none |
| Novu | Raw | `raw/novu.yaml` | `novu-api` : 3000, `novu-dashboard` : 4000 | none |
| Backend | GitHub | `deploy/dokploy/backend.yaml` | `envoy` : 8080 | 9001-9014 (gRPC), 9106 and 9110 (payment and payout HTTP), 18080 (Envoy) |
| Frontend | GitHub | `deploy/dokploy/frontend.yaml` | `golan-web` : 3000 | none |

Notes:

- Every service above runs on its own: it needs only an address (domain or
  `<IP>:<port>`) of the others, not their containers. Put two services in one
  Compose only when they cannot start apart (for example an app and a database
  it opens through a private network).
- The domain for each is under **Domains** in the service. Add a host
  (for example `s3.example.com`), pick the service name and port from the
  table, HTTPS on, certificate "Let's Encrypt". Dokploy then adds the Traefik
  labels and the `dokploy-network` itself at deploy time. This is why the
  Compose files contain no `labels:` or `networks:`.
- The DNS name must point at the Dokploy server (a wildcard record is easiest).
- Qdrant is deliberately **not** behind a domain: another stack on
  `dokploy-network` may already use the name `qdrant`, and a name clash sends
  traffic to the wrong container.
- `golan-web` is not called `web` for the same reason.

### Variables per service

Paste into the **Environment** tab, one `NAME=value` per line. Names only
here; meaning and format are in `.env.example`. Generate every secret with
`openssl rand -hex 32` (never reuse a dev value). `<IP>` is the public IP of
the Docker host that runs that service.

| Service | Variables |
|---|---|
| Postgres | `POSTGRES_USER`, `POSTGRES_PASSWORD` |
| Redis | `REDIS_PASSWORD` |
| Kafka | `KAFKA_PUBLIC_HOST` = `<IP>` (Kafka advertises this address to clients outside Docker) |
| NATS | `NATS_USER`, `NATS_PASSWORD` |
| S3 | `S3_ACCESS_KEY`, `S3_SECRET_KEY` |
| ClamAV | none |
| Logto | `LOGTO_DB_URL` (`postgres://<user>:<pw>@<IP>:5432/logto?sslmode=disable`), `LOGTO_ENDPOINT` and `LOGTO_ADMIN_ENDPOINT` (the https URLs of the two domains) |
| Centrifugo | `CENTRIFUGO_API_KEY`, `CENTRIFUGO_TOKEN_HMAC_SECRET`, `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `WEB_ORIGIN` |
| Meilisearch | `MEILI_API_KEY` |
| Qdrant | `QDRANT_API_KEY` |
| Novu | `NOVU_MONGO_PASSWORD`, `NOVU_JWT_SECRET`, `NOVU_STORE_ENCRYPTION_KEY` (32 characters), `NOVU_API_KEY` (same value as in the Backend), `NOVU_API_PUBLIC_URL`, `NOVU_DASHBOARD_PUBLIC_URL` (the two https domains), `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `S3_ENDPOINT`, `S3_REGION`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET_NOVU` (create this bucket first) |
| Imgproxy | `IMGPROXY_KEY`, `IMGPROXY_SALT` (hex), `S3_ENDPOINT` (https domain of S3), `S3_REGION`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET_PUBLIC` |
| Backend | everything the Go services read: see `.env.example`. Infra addresses use the https domains or `<IP>:<port>` as written there. `<NAME>_SVC_ADDR` = `<backend IP>:900N` |
| Frontend | `APP_ENV`, `WEB_ORIGIN`, `API_URL` (`http://<backend IP>:18080`), `LOGTO_ENDPOINT`, `LOGTO_API_RESOURCE`, `LOGTO_APP_ID`, `LOGTO_APP_SECRET`, `LOGTO_COOKIE_ENCRYPTION_KEY`, `TURNSTILE_SITE_KEY`, `CENTRIFUGO_PUBLIC_URL`, `SENTRY_DSN` |

gRPC port map (Backend, `<IP>:port`): user 9001, organizer 9002, event 9003,
media 9004, inventory 9005, payment 9006, order 9007, ticket 9008, ledger
9009, payout 9010, queue 9011, checkin 9012, search 9013, notification 9014.
Payment's webhook port is 9106 and payout's is 9110.

### Deploying

1. **Firewall first.** Published TCP ports have no authentication except the
   service's own password, so open them only to the other servers, never to
   the world. Docker bypasses `ufw`; restrict in the `DOCKER-USER` chain:

   ```sh
   for p in 5432 6379 4222 29092 3310 6333 3001 18080 $(seq 9001 9014) 9106 9110; do
     for src in <other-server-ip> <this-server-ip>; do
       iptables -A DOCKER-USER -p tcp -m conntrack --ctorigdstport $p --ctdir ORIGINAL -s $src -j RETURN
     done
     iptables -A DOCKER-USER -p tcp -m conntrack --ctorigdstport $p --ctdir ORIGINAL -j DROP
   done
   ```

   These rules are lost on reboot; persist them (`iptables-persistent`).
2. **Infra, in this order** (create service, paste the Compose, fill
   Environment, add Domains, Deploy): Postgres, Redis, Kafka, NATS, S3,
   ClamAV, Qdrant, Meilisearch, Logto, Centrifugo, Imgproxy. Wait for each to
   report healthy. Postgres' init script creates the `logto` database on its
   first start only.
3. **Backend.** Source GitHub, pick the repository and branch, Compose Path
   `./deploy/dokploy/backend.yaml`. Fill Environment, add the `envoy` domain,
   Deploy. The first build compiles 14 images and takes several minutes.
   `media-svc` creates the S3 buckets on start, so S3 must be healthy first.
4. **Logto bootstrap** (once): open the admin domain, create the admin account,
   then follow `docs/adr/0005` to create the apps and the Google connector.
   Copy `LOGTO_APP_ID` and `LOGTO_APP_SECRET`.
5. **Frontend.** Source GitHub, same repository, Compose Path
   `./deploy/dokploy/frontend.yaml`. Fill Environment (including the two
   Logto values from step 4), add the `golan-web` domain, Deploy.
6. Check: `https://<api domain>/healthz` returns 200, the web domain loads,
   sign-in redirects to the Logto domain and back.

Enable **Auto Deploy** on Backend and Frontend to redeploy on every push to
the branch. Raw services only change when you edit and redeploy them.

### Moving a service to another server

Create the same Compose on the other Dokploy server, then change the one
address in the Backend/Frontend Environment (`<NAME>_SVC_ADDR`, `DATABASE_URL`,
`REDIS_HOST`, `KAFKA_BROKERS`, `NATS_URL`, `S3_ENDPOINT`, ...). Kafka's
`KAFKA_PUBLIC_HOST` must be the new server's IP.

### Known limits (this setup is for test environments)

- Postgres, Redis, Kafka and NATS are single nodes without backup. Use the
  `config/backup` scripts or a managed database before real money flows.
- Novu: until the Novu service above is deployed, the Backend uses `fake-novu`.
  To switch, set `NOVU_API_URL` to the `novu-api` https domain and make `NOVU_API_KEY`
  the same value in the Backend and in Novu; notification-svc then provisions the
  workflows on its next start. Set `SMTP_*` in the Backend for email.
- Fakes for Midtrans, Iris, Novu and embeddings run in the Backend because
  `APP_ENV=development`. Real keys need `APP_ENV=production`, which also
  rejects every `dev-only` value.
- Published TCP ports are plain text. Keep them inside a private network or
  VPN between servers.

---

## k3s (production)

The manifests in [`deploy/k8s`](k8s) deploy the Go services, web, Envoy,
ratelimit, Logto, Centrifugo, imgproxy and ClamAV, with HPAs, a
PodDisruptionBudget, nightly backups and a weekly restore test.
[`k8s/README.md`](k8s/README.md) lists every file.

Postgres, Redis, Kafka, NATS, S3-compatible storage, Meilisearch and Qdrant
are **not** deployed by these manifests. Use managed services or your own
charts, and point the variables at them.

### Prerequisites

- A k3s cluster with Traefik (the k3s default).
- `kubectl`, `kustomize` and `kubeconform` (`make tools` installs the last two).
- Images built and pushed to a registry the cluster can pull from.
- DNS for the hosts you set in `ingress.yaml` (the ones in the file are examples).
- A TLS secret named `golan-tls` in namespace `golan` (issued by cert-manager
  or created by hand).

### Steps

1. **Images.** Build and push the images, then set registry and tag under
   `images:` in `kustomization.yaml` (every `CHANGE-ME`).
2. **Hosts.** Set the hosts in `ingress.yaml` and the matching public URLs in
   your env file: `WEB_ORIGIN`, `API_URL`, `LOGTO_ENDPOINT`,
   `CENTRIFUGO_PUBLIC_URL`, `IMGPROXY_URL`, `S3_PUBLIC_ENDPOINT`, and the
   Midtrans webhook URLs.
3. **Env file.** Create the production file from the example and fill every
   value; nothing falls back to a default:

   ```sh
   cp .env.example .env.production
   ```

   Set `APP_ENV=production`, real secrets (`openssl rand -hex 32`) and the real
   addresses of the managed dependencies. Do not delete variables: pods read
   these names.
4. **Split it** into the ConfigMap and Secret inputs (written next to the
   manifests and git-ignored). Names ending in `_PASSWORD`, `_SECRET`, `_KEY`,
   `_SALT` or `_ACCOUNT`, and any URL that embeds credentials, go to
   `secrets.env`; the rest goes to `config.env`:

   ```sh
   deploy/k8s/split-env.sh .env.production
   ```
5. **Validate** without a cluster. It builds from `.env.example`, checks the
   Kubernetes schema and checks that every key a pod reads exists:

   ```sh
   make k8s-check
   ```
6. **Apply.** Server-side, because the Envoy ConfigMap is larger than the
   client-side annotation limit. `--load-restrictor LoadRestrictionsNone` is
   needed because the manifests read `config/envoy`, `config/centrifugo` and
   `config/backup`:

   ```sh
   kustomize build --load-restrictor LoadRestrictionsNone deploy/k8s | kubectl apply --server-side -f -
   ```
7. **Logto.** The `logto-bootstrap` Job registers the Logto applications and the
   API resource and prints the app ids and secrets (see `docs/adr/0005`). Put
   `LOGTO_APP_ID`, `LOGTO_MOBILE_APP_ID` and `LOGTO_APP_SECRET` into
   `.env.production`, then repeat steps 4 and 6.
8. **Check:** `kubectl -n golan get pods` (all Ready),
   `https://<api host>/healthz`, and a manual backup:

   ```sh
   kubectl -n golan create job --from=cronjob/postgres-backup manual-backup
   ```

### Operating

- **New version:** change the image tags in `kustomization.yaml` and repeat
  step 6. To roll back, revert the tag and apply again.
- **Config change:** repeat steps 4 and 6. Pods restart because the generated
  ConfigMap and Secret names carry a content hash.
- **War path scaling:** queue, inventory, order, Envoy and web scale on CPU
  (`autoscaling.yaml`). Run `make war-test` before a big sale.
- **Alerts:** `config/observability/alerts.yaml` (validate with `make alerts-check`).
