#!/bin/sh
# Restore test (spec §13): restores the newest dump of each database into a
# scratch database and checks every table's row count against the .counts
# file written with that dump. Fails loudly on any difference.
#
# Env: BACKUP_DIR (required), RESTORE_TEST_URL (required): a connection URL
# whose user may CREATE DATABASE, ideally on a server other than production.
# The scratch database is dropped afterwards, pass or fail.
set -eu

: "${BACKUP_DIR:?BACKUP_DIR is required}"
: "${RESTORE_TEST_URL:?RESTORE_TEST_URL is required (a server where a scratch database may be created)}"
here="$(cd "$(dirname "$0")" && pwd)"
# Same server and credentials, scratch database name in place of the path.
base="${RESTORE_TEST_URL%%\?*}"; query=""
case "$RESTORE_TEST_URL" in *\?*) query="?${RESTORE_TEST_URL#*\?}" ;; esac
server="${base%/*}"

check() { # name
	dumpfile="$(ls -1t "$BACKUP_DIR/$1"-*.dump 2>/dev/null | head -n 1)"
	if [ -z "$dumpfile" ]; then echo "restore-test: no $1 dump in $BACKUP_DIR" >&2; return 1; fi
	scratch="restore_check_$1_$$"
	url="$server/$scratch$query"
	psql "$RESTORE_TEST_URL" -qAtX -v ON_ERROR_STOP=1 -c "CREATE DATABASE $scratch"
	# --no-owner/--no-acl: the scratch server need not have production's roles.
	if pg_restore --no-owner --no-acl --exit-on-error -d "$url" "$dumpfile" &&
		psql "$url" -qAtX -v ON_ERROR_STOP=1 -f "$here/counts.sql" >"$dumpfile.restored" &&
		diff -u "${dumpfile%.dump}.counts" "$dumpfile.restored"; then
		ok=1
	else
		ok=0
	fi
	rm -f "$dumpfile.restored"
	psql "$RESTORE_TEST_URL" -qAtX -c "DROP DATABASE IF EXISTS $scratch WITH (FORCE)"
	if [ "$ok" = 1 ]; then
		echo "restore-test: $(basename "$dumpfile") OK ($(wc -l <"${dumpfile%.dump}.counts") tables match)"
	else
		echo "restore-test: $(basename "$dumpfile") FAILED" >&2
		return 1
	fi
}

check golan
# The logto dump exists only when LOGTO_DB_URL was set for backup.sh.
if ls "$BACKUP_DIR"/logto-*.dump >/dev/null 2>&1; then check logto; fi
