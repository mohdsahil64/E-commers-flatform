#!/usr/bin/env bash
# =====================================================================
# ZOLIDO: turn this server's Postgres into a READ REPLICA of the primary.
#
# Run on the replica server (same Postgres major version as the primary):
#   PRIMARY_HOST=10.0.0.11 REPL_PASSWORD='...' PGDATA=/var/lib/postgresql/16/main \
#     bash infrastructure/postgres/setup-replica.sh
#
# WARNING: this DELETES the existing data directory on THIS server (PGDATA)
# and replaces it with a copy of the primary. Never run it on the primary.
# =====================================================================
set -euo pipefail

: "${PRIMARY_HOST:?set PRIMARY_HOST (IP of the primary DB)}"
: "${REPL_PASSWORD:?set REPL_PASSWORD (zolido_replicator password)}"
: "${PGDATA:?set PGDATA (data dir of THIS replica, e.g. /var/lib/postgresql/16/main)}"
PRIMARY_PORT="${PRIMARY_PORT:-5432}"
SLOT="${SLOT:-zolido_replica_$(hostname -s | tr -c 'a-zA-Z0-9_\n' '_')}"
PG_SERVICE="${PG_SERVICE:-postgresql}"

echo "Primary : $PRIMARY_HOST:$PRIMARY_PORT"
echo "PGDATA  : $PGDATA   (will be WIPED)"
echo "Slot    : $SLOT"
read -r -p "Type 'replica' to continue: " ok
[ "$ok" = "replica" ] || { echo "aborted"; exit 1; }

systemctl stop "$PG_SERVICE"
backup="${PGDATA}.bak.$(date +%Y%m%d%H%M%S)"
if [ -d "$PGDATA" ]; then
  mv "$PGDATA" "$backup"
  echo "Old data moved to $backup"
fi

# Copy the primary and write standby.signal + primary_conninfo (-R).
# -C -S creates a replication slot so the primary keeps WAL until we read it.
PGPASSWORD="$REPL_PASSWORD" sudo -u postgres -E pg_basebackup \
  -h "$PRIMARY_HOST" -p "$PRIMARY_PORT" -U zolido_replicator \
  -D "$PGDATA" -Fp -Xs -P -R -C -S "$SLOT"

chown -R postgres:postgres "$PGDATA"
chmod 700 "$PGDATA"
systemctl start "$PG_SERVICE"

echo
echo "Check replication:"
echo "  on replica : sudo -u postgres psql -c 'SELECT pg_is_in_recovery();'   -> t"
echo "  on primary : sudo -u postgres psql -c 'SELECT client_addr, state, replay_lag FROM pg_stat_replication;'"
echo
echo "Then add the replica to the API env (comma-separate several):"
# Same app user/password as DATABASE_URL: roles and RLS policies are copied
# from the primary, and the replica itself refuses every write.
echo "  DATABASE_READ_URLS=postgres://<same user:password as DATABASE_URL>@<this-ip>:5432/<db>?sslmode=prefer"
echo "  (replica Postgres must listen on that IP and allow the API servers in pg_hba.conf)"
