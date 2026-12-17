#!/usr/bin/env bash
# Checks the last war test against the databases, the only real truth:
# seats sold never exceed capacity, and every sold seat has exactly one
# issued order and one ticket. Run after `make war-test`.
set -euo pipefail
cd "$(dirname "$0")/../.."
psql() { docker compose exec -T postgres psql -U "${POSTGRES_USER:-golan}" -d golan -tAF' ' -c "$1"; }

tier=$(psql "SELECT t.id FROM event_svc.tiers t JOIN event_svc.events e ON e.id = t.event_id
             WHERE e.title = 'Load War' ORDER BY e.created_at DESC LIMIT 1")
[ -n "$tier" ] || { echo "referee: no war test event found"; exit 1; }

# Tickets are issued asynchronously (Kafka), so give them a moment to land.
for _ in $(seq 1 60); do
  read -r capacity sold held < <(psql "SELECT capacity, sold, held FROM inventory_svc.stock WHERE tier_id = '$tier'")
  orders=$(psql "SELECT coalesce(sum(quantity), 0) FROM order_svc.orders WHERE tier_id = '$tier' AND status = 'issued'")
  tickets=$(psql "SELECT count(*) FROM ticket_svc.tickets WHERE tier_id = '$tier'")
  [ "$held" = 0 ] && [ "$orders" = "$sold" ] && [ "$tickets" = "$sold" ] && break
  sleep 2
done
echo "referee: tier $tier capacity=$capacity sold=$sold held=$held issued_orders=$orders tickets=$tickets"
if [ "$sold" -gt "$capacity" ]; then echo "referee: OVERSOLD"; exit 1; fi
if [ "$orders" != "$sold" ] || [ "$tickets" != "$sold" ]; then echo "referee: sold seats, orders and tickets disagree"; exit 1; fi
echo "referee: OK, no overselling"
