#!/bin/sh
# Splits a filled-in .env into the two files kustomize turns into the
# golan-config ConfigMap and the golan-secrets Secret (same variable names as
# Compose, spec §8):
#   deploy/k8s/split-env.sh .env.production
# A variable is a secret when its name ends in _PASSWORD, _SECRET, _KEY,
# _SALT or _ACCOUNT, or its value is a URL carrying a password. ${VAR}
# references are resolved first, because kustomize does not expand them.
# Both outputs are gitignored: never commit them.
set -eu
src="${1:?usage: split-env.sh <env file> [output dir]}"
# "." searches PATH for a bare file name, so make the path explicit.
case "$src" in */*) ;; *) src="./$src" ;; esac
out="${2:-$(cd "$(dirname "$0")" && pwd)}"
[ -f "$src" ] || { echo "split-env: $src not found" >&2; exit 1; }

umask 077
: >"$out/config.env"
: >"$out/secrets.env"
# Resolve in a clean environment so nothing from this shell leaks in.
env -i sh -c 'set -eu; set -a; . "$1"; set +a
	grep -oE "^[A-Z][A-Z0-9_]*=" "$1" | tr -d = | sort -u | while read -r name; do
		eval "value=\${$name-}"
		case "$value" in *"
"*) echo "split-env: $name spans lines; put it on one line (\\n)" >&2; exit 1 ;; esac
		case "$name" in
		*_PASSWORD | *_SECRET | *_KEY | *_SALT | *_ACCOUNT) file=secrets.env ;;
		*) if printf "%s" "$value" | grep -qE "://[^/@[:space:]]*:[^/@[:space:]]*@"; then file=secrets.env; else file=config.env; fi ;;
		esac
		printf "%s=%s\n" "$name" "$value" >>"$2/$file"
	done' split-env "$src" "$out"
echo "split-env: $(wc -l <"$out/config.env") config, $(wc -l <"$out/secrets.env") secret variables"
