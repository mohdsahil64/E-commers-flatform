-- =====================================================================
-- ZOLIDO: prepare the PRIMARY Postgres for read replicas.
-- Run once as the postgres superuser on the primary:
--   sudo -u postgres psql -v repl_password="'CHANGE_ME_STRONG'" -f setup-primary.sql
-- =====================================================================

-- Dedicated login used only by replicas to stream WAL (no table access).
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zolido_replicator') THEN
    CREATE ROLE zolido_replicator WITH REPLICATION LOGIN;
  END IF;
END $$;
ALTER ROLE zolido_replicator WITH PASSWORD :repl_password;

-- Streaming replication settings (restart Postgres after this).
ALTER SYSTEM SET wal_level = 'replica';
ALTER SYSTEM SET max_wal_senders = 10;
ALTER SYSTEM SET max_replication_slots = 10;
ALTER SYSTEM SET wal_keep_size = '1GB';
-- Let replicas answer reads while they replay; avoids most query cancels.
ALTER SYSTEM SET hot_standby_feedback = 'on';

-- Next steps (manual):
-- 1. pg_hba.conf on the primary — allow ONLY the replica's IP, e.g.
--      host  replication  zolido_replicator  10.0.0.12/32  scram-sha-256
-- 2. sudo systemctl restart postgresql
-- 3. On the replica server run infrastructure/postgres/setup-replica.sh
