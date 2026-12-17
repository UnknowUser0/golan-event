#!/bin/sh
# Envoy has no env-var expansion in its config, so render the few values
# that come from .env. Fail fast on any missing one instead of booting with
# an empty issuer or origin.
set -eu
for v in WEB_ORIGIN LOGTO_ENDPOINT LOGTO_API_RESOURCE LOGTO_INTERNAL_HOST LOGTO_INTERNAL_PORT; do
  eval "val=\${$v:-}"
  [ -n "$val" ] || { echo "envoy: missing required env $v" >&2; exit 1; }
done
# ponytail: sed with | as delimiter — a value containing | breaks rendering; switch to envsubst if one ever does.
sed -e "s|\${WEB_ORIGIN}|$WEB_ORIGIN|g" \
    -e "s|\${LOGTO_ENDPOINT}|$LOGTO_ENDPOINT|g" \
    -e "s|\${LOGTO_API_RESOURCE}|$LOGTO_API_RESOURCE|g" \
    -e "s|\${LOGTO_INTERNAL_HOST}|$LOGTO_INTERNAL_HOST|g" \
    -e "s|\${LOGTO_INTERNAL_PORT}|$LOGTO_INTERNAL_PORT|g" \
    /etc/envoy/envoy.tmpl.yaml > /tmp/envoy.yaml
exec envoy -c /tmp/envoy.yaml "$@"
