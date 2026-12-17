#!/usr/bin/env bash
# Chaos test (spec §12): runs the war test given as $1 and, once sales are
# open, kills and restarts the services on the buying path and freezes
# Redis. Passes when no seat is oversold and the books agree afterwards.
# Errors during the outages are expected, so WAR_ALLOW_ERRORS is set.
set -euo pipefail
cd "$(dirname "$0")/../.."
dc() { docker compose "$@" >/dev/null; }

WAR_ALLOW_ERRORS=1 bash -c "$1" &
war=$!
sleep "${WAR_OPEN_IN_SECONDS:-60}"
sleep 3
echo "chaos: kill -9 inventory-svc";   dc kill inventory-svc; sleep 3; dc up -d inventory-svc
sleep 5
echo "chaos: restart order-svc";       dc restart order-svc
sleep 5
echo "chaos: freeze redis for 8s";     dc pause redis; sleep 8; dc unpause redis
sleep 5
echo "chaos: restart queue-svc";       dc restart queue-svc
wait "$war" || echo "chaos: war run reported failures (expected during outages); checking the books"
./tests/load/referee.sh
