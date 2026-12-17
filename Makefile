# Golan Event — one entry point for local checks. CI runs the same targets,
# so "it passed locally" means it passes in CI (no paid re-runs to find out).
SHELL := /bin/bash
GOBIN ?= $(shell go env GOPATH)/bin
export PATH := $(GOBIN):$(PATH)

# Pinned so generated code is byte-identical everywhere.
BUF_VERSION := v1.76.0
PROTOC_GEN_GO_VERSION := v1.36.12
PROTOC_GEN_GO_GRPC_VERSION := v1.6.2
ENVOY_IMAGE := envoyproxy/envoy:v1.36-latest
KUSTOMIZE_VERSION := v5.8.0
KUBECONFORM_VERSION := v0.7.0

.PHONY: tools gen lint breaking test ui-test web-check mobile-check compose-check envoy-check alerts-check k8s-check env-doc-check check up down e2e web-e2e e2e-fresh war-test war-chaos backup backup-test

tools:
	go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)
	go install sigs.k8s.io/kustomize/kustomize/v5@$(KUSTOMIZE_VERSION)
	go install github.com/yannh/kubeconform/cmd/kubeconform@$(KUBECONFORM_VERSION)

# buf.gen.yaml has clean: true, so stale generated files never linger.
gen:
	buf generate
	buf build -o config/envoy/descriptor.pb
	buf build --exclude-source-info --path proto/golan/queue --path proto/golan/order --path proto/golan/event --path proto/golan/organizer -o tests/load/war.pb

lint:
	buf lint
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "gofmt:"; echo "$$out"; exit 1; fi
	go vet ./...

# Contract test (spec §12): no proto change may break a client built
# against main. Run before merging a branch that touches proto/. Until main
# has protos (the first merge) there is nothing to break.
BREAKING_AGAINST ?= main
breaking:
	@if git ls-tree -r --name-only $(BREAKING_AGAINST) -- proto | grep -q '\.proto$$'; then \
	  buf breaking --against '.git#ref=$(BREAKING_AGAINST)'; \
	else echo "breaking: $(BREAKING_AGAINST) has no .proto files yet, nothing to compare"; fi

test:
	go test -race ./...

ui-test:
	cd packages/ui && npm test

# Dummy env satisfies SvelteKit's build-time validators only; the real values
# are validated again when the server starts.
WEB_DUMMY_ENV := WEB_ORIGIN=x API_URL=x LOGTO_ENDPOINT=x LOGTO_APP_ID=x LOGTO_APP_SECRET=x \
  LOGTO_API_RESOURCE=x LOGTO_COOKIE_ENCRYPTION_KEY=check-only-placeholder-0000000000000 \
  TURNSTILE_SITE_KEY=x CENTRIFUGO_PUBLIC_URL=x
web-check:
	npm ci
	cd apps/web && $(WEB_DUMMY_ENV) npm run check && npm test && $(WEB_DUMMY_ENV) npm run build

# Placeholders only satisfy vite.config.ts; a store build bakes real values.
MOBILE_DUMMY_ENV := VITE_API_URL=http://x VITE_WEB_ORIGIN=http://x VITE_LOGTO_ENDPOINT=http://x \
  VITE_LOGTO_APP_ID=x VITE_LOGTO_API_RESOURCE=x
mobile-check:
	npm ci
	cd apps/mobile && npm run check && npm test && $(MOBILE_DUMMY_ENV) npm run build

# Uses .env.example so the check never depends on a developer's local .env.
compose-check:
	docker compose --env-file .env.example config -q
	COMPOSE_PROFILES=full docker compose --env-file .env.example config -q

envoy-check:
	docker run --rm -v $(CURDIR)/config/envoy:/etc/envoy:ro \
	  -e WEB_ORIGIN=http://localhost:5173 -e LOGTO_ENDPOINT=http://localhost:3001 \
	  -e LOGTO_API_RESOURCE=https://api.golan.local -e LOGTO_INTERNAL_HOST=logto \
	  -e LOGTO_INTERNAL_PORT=3001 --entrypoint /etc/envoy/entrypoint.sh \
	  $(ENVOY_IMAGE) --mode validate

PROM_IMAGE := prom/prometheus:v3.7.3
alerts-check:
	docker run --rm -v $(CURDIR)/config/observability:/rules:ro --entrypoint promtool \
	  $(PROM_IMAGE) check rules /rules/alerts.yaml

# Builds the k3s manifests from .env.example in a scratch copy (a real
# deploy/k8s/*.env is never read), validates them against the Kubernetes
# schema, and checks that every config/secret key a pod reads exists.
k8s-check:
	@command -v kustomize >/dev/null && command -v kubeconform >/dev/null || { echo "run: make tools"; exit 1; }
	@set -e; tmp="$$(mktemp -d)"; trap 'rm -rf "$$tmp"' EXIT; \
	  mkdir -p "$$tmp/deploy" "$$tmp/config"; cp -r config/envoy config/centrifugo config/backup "$$tmp/config/"; \
	  mkdir "$$tmp/deploy/k8s"; cp deploy/k8s/*.yaml "$$tmp/deploy/k8s/"; \
	  deploy/k8s/split-env.sh .env.example "$$tmp/deploy/k8s"; \
	  kustomize build --load-restrictor LoadRestrictionsNone "$$tmp/deploy/k8s" >"$$tmp/all.yaml"; \
	  kubeconform -strict -summary -kubernetes-version 1.33.0 "$$tmp/all.yaml"; \
	  for pair in secretKeyRef:secrets configMapKeyRef:config; do \
	    for k in $$(grep -A2 "$${pair%%:*}:" "$$tmp/all.yaml" | grep -oE 'key: [A-Z0-9_]+' | cut -d' ' -f2 | sort -u); do \
	      grep -q "^$$k=" "$$tmp/deploy/k8s/$${pair##*:}.env" || { echo "k8s-check: $$k missing from .env.example"; exit 1; }; \
	    done; \
	  done; echo "k8s-check: every referenced key exists"

# Every variable in .env.example is named in the README table (spec §15).
env-doc-check:
	@missing=$$(grep -oE '^[A-Z0-9_]+=' .env.example | tr -d = | while read -r v; do grep -q "\`$$v\`" README.md || echo "$$v"; done); \
	  if [ -n "$$missing" ]; then echo "env-doc-check: not in README.md: $$missing"; exit 1; fi; echo "env-doc-check: OK"

check: lint test ui-test web-check mobile-check compose-check envoy-check alerts-check k8s-check env-doc-check

up:
	test -f .env || cp .env.example .env
	docker compose up -d --wait

down:
	docker compose down

# End-to-end flow on the running stack (spec §8a). Google sign-in can't be
# scripted, so TestSignIn stands in for the first login, then the admin is
# granted exactly as an operator would, then the full flow runs.
E2E_ADMIN_EMAIL := admin@e2e.golan.test
e2e:
	docker compose --profile e2e build e2e
	docker compose --profile e2e run --rm e2e -test.run TestSignIn
	docker compose exec -T user-svc /app grant-superadmin --email $(E2E_ADMIN_EMAIL)
	docker compose --profile e2e run --rm e2e -test.run 'TestFlow|TestWaitingRoom|TestCheckin|TestAdmin'

# Browser tests (spec §12) against the running web app, in the official
# Playwright image so no browser is installed on the host. Needs the data
# `make e2e` leaves behind. The image tag must match @playwright/test in
# apps/web/package.json.
PLAYWRIGHT_IMAGE := mcr.microsoft.com/playwright:v1.66.0-noble
E2E_WEB_URL ?= http://localhost:3000
web-e2e:
	docker run --rm --network host --user $$(id -u):$$(id -g) -e HOME=/tmp \
	  -e E2E_WEB_URL=$(E2E_WEB_URL) -v $(CURDIR):/work -w /work/apps/web \
	  $(PLAYWRIGHT_IMAGE) npx playwright test

# The required test: from empty volumes, twice. DESTROYS local data.
e2e-fresh:
	@for i in 1 2; do \
	  echo "== fresh run $$i"; \
	  docker compose down -v --remove-orphans && \
	  docker compose up -d --build --wait && \
	  $(MAKE) e2e || exit 1; \
	done

# War-ticket load test (spec §12). Defaults: 50,000 buyers, 1,000 seats.
# The run fails on any oversold seat, any error, or slow p95/p99.
WAR_VUS ?= 50000
WAR_QUOTA ?= 1000
WAR_OPEN_IN_SECONDS ?= 60
war-test:
	docker compose --profile load run --rm \
	  -e WAR_VUS=$(WAR_VUS) -e WAR_QUOTA=$(WAR_QUOTA) -e WAR_OPEN_IN_SECONDS=$(WAR_OPEN_IN_SECONDS) \
	  -e WAR_ALLOW_ERRORS=$(WAR_ALLOW_ERRORS) k6 run /scripts/war.js
	./tests/load/referee.sh

# The same war while services and Redis are knocked over mid-sale. Passing
# means still zero overselling once everything is back.
war-chaos:
	WAR_OPEN_IN_SECONDS=$(WAR_OPEN_IN_SECONDS) ./tests/load/chaos.sh \
	  "$(MAKE) war-test WAR_VUS=$(WAR_VUS) WAR_QUOTA=$(WAR_QUOTA) WAR_OPEN_IN_SECONDS=$(WAR_OPEN_IN_SECONDS) WAR_ALLOW_ERRORS=1"

# One backup now, then the restore test against it (spec §13). Dumps land in
# the `backups` volume; production runs both on a schedule (deploy/k8s).
backup:
	docker compose --profile backup run --rm backup

backup-test: backup
	docker compose --profile backup run --rm backup /scripts/restore-test.sh
