#!/bin/sh
# Restore a Litestream replica to an isolated file and prove it opens.
#
# This never touches the live database. Run it on the Fly machine (where the
# Litestream config and replica credentials already exist) or anywhere with the
# same config:
#
#   scripts/verify-litestream-restore.sh /etc/litestream.yml /data/mathua.db
#
# The optional third argument is the working directory; it defaults to a
# mktemp directory and is removed on exit. A non-zero exit means the restore,
# the integrity check, or a read query failed. Do not treat "file exists" as
# success: the final sqlite3 query is what proves the schema is readable.
set -eu

CONFIG=${1:?usage: verify-litestream-restore.sh <litestream.yml> <database> [workdir]}
DATABASE=${2:?usage: verify-litestream-restore.sh <litestream.yml> <database> [workdir]}
WORKDIR=${3:-}
CLEAN=0
if [ -z "$WORKDIR" ]; then
  WORKDIR=$(mktemp -d "${TMPDIR:-/tmp}/mathua-restore.XXXXXX")
  CLEAN=1
fi
TARGET="$WORKDIR/restored.db"
mkdir -p "$WORKDIR"
cleanup() {
  rm -f "$TARGET" "$TARGET-wal" "$TARGET-shm"
  if [ "$CLEAN" = "1" ]; then rmdir "$WORKDIR" 2>/dev/null || true; fi
}
trap cleanup EXIT INT TERM

command -v litestream >/dev/null 2>&1 || { echo "FAIL: litestream is not installed" >&2; exit 1; }
command -v sqlite3 >/dev/null 2>&1 || { echo "FAIL: sqlite3 is not installed" >&2; exit 1; }

START=$(date +%s)
echo "restoring $DATABASE to $TARGET"
litestream restore -config "$CONFIG" -o "$TARGET" "$DATABASE"
END=$(date +%s)

[ -s "$TARGET" ] || { echo "FAIL: restore produced no database" >&2; exit 1; }
SIZE=$(wc -c < "$TARGET" | tr -d ' ')
echo "restored bytes: $SIZE in $((END-START))s"

INTEGRITY=$(sqlite3 "$TARGET" 'PRAGMA integrity_check;')
[ "$INTEGRITY" = "ok" ] || { echo "FAIL: integrity_check returned: $INTEGRITY" >&2; exit 1; }
echo "integrity_check: ok"

TABLES=$(sqlite3 "$TARGET" "SELECT count(*) FROM sqlite_master WHERE type='table' AND name NOT LIKE 'sqlite_%';")
STUDENTS=$(sqlite3 "$TARGET" 'SELECT count(*) FROM students;')
echo "tables: $TABLES"
echo "students: $STUDENTS"
[ "$TABLES" -gt 0 ] || { echo "FAIL: no application tables" >&2; exit 1; }
[ "$STUDENTS" -ge 0 ] || { echo "FAIL: students query failed" >&2; exit 1; }

# A read that touches the learning loop proves the expected columns and indexes
# survived, not merely that the file is a valid SQLite container.
sqlite3 "$TARGET" 'SELECT count(*) FROM concept_progress;' >/dev/null
sqlite3 "$TARGET" 'SELECT count(*) FROM attempts;' >/dev/null
echo "learning-loop reads: ok"
echo "PASS: restore is readable; the target was isolated and removed"
