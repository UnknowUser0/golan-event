#!/bin/sh
# PostgreSQL backup (spec §13). Dumps each database to $BACKUP_DIR as
# <name>-<UTC time>.dump (pg_dump custom format) plus <same>.counts: the row
# count of every table, taken in the same snapshot as the dump, so
# restore-test.sh can prove a restore brings back exactly what was dumped.
#
# Env: DATABASE_URL (required), LOGTO_DB_URL (skipped when empty, e.g. Logto
# Cloud), BACKUP_DIR (required), BACKUP_KEEP (dumps kept per database, 14).
# Runs in postgres:18-alpine (busybox sh), as compose's `backup` service and
# the k3s CronJob.
# ponytail: dumps stay on the volume BACKUP_DIR is mounted from — use a
# volume that lives off the node (or add an S3 upload step) before relying on it.
set -eu

: "${DATABASE_URL:?DATABASE_URL is required}"
: "${BACKUP_DIR:?BACKUP_DIR is required}"
keep="${BACKUP_KEEP:-14}"
here="$(cd "$(dirname "$0")" && pwd)"
stamp="$(date -u +%Y%m%dT%H%M%SZ)"
mkdir -p "$BACKUP_DIR"

dump() { # name url
	name="$1"; url="$2"
	out="$BACKUP_DIR/$name-$stamp"
	tmp="$(mktemp -d)"
	trap 'rm -rf "$tmp"' EXIT
	mkfifo "$tmp/in" "$tmp/out"
	# A held-open REPEATABLE READ transaction exports its snapshot; pg_dump
	# and the counts both read that snapshot, so they agree even while the
	# platform keeps selling tickets.
	psql "$url" -qAtX -v ON_ERROR_STOP=1 <"$tmp/in" >"$tmp/out" &
	exec 3>"$tmp/in" 4<"$tmp/out"
	echo "BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY; SELECT pg_export_snapshot();" >&3
	read -r snap <&4
	pg_dump "$url" --snapshot="$snap" -Fc -f "$out.dump.part"
	cat "$here/counts.sql" >&3
	echo "SELECT '--end';" >&3
	: >"$out.counts.part"
	while read -r line <&4; do
		[ "$line" = "--end" ] && break
		echo "$line" >>"$out.counts.part"
	done
	echo "COMMIT;" >&3
	exec 3>&- 4<&-
	wait
	# Rename last: a half-written dump never looks like a finished one.
	mv "$out.dump.part" "$out.dump"
	mv "$out.counts.part" "$out.counts"
	echo "backup: $out.dump ($(wc -l <"$out.counts") tables)"
	# Retention: newest $keep dumps of this database.
	ls -1t "$BACKUP_DIR/$name"-*.dump | tail -n +"$((keep + 1))" | while read -r old; do
		rm -f "$old" "${old%.dump}.counts"
	done
	rm -rf "$tmp"
	trap - EXIT
}

dump golan "$DATABASE_URL"
if [ -n "${LOGTO_DB_URL:-}" ]; then dump logto "$LOGTO_DB_URL"; fi
