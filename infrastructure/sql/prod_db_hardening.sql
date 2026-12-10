-- ============================================================================
-- ZOLIDO production database hardening + Row-Level Security
-- ============================================================================
-- Run ONCE, as the database OWNER/superuser (e.g. `carlitos` or `postgres`),
-- AFTER all backend migrations are applied:
--
--   psql "postgres://carlitos@127.0.0.1:5432/carlitos" \
--       -f infrastructure/sql/prod_db_hardening.sql
--
-- BEFORE running: replace the role password below with a strong random value
-- (openssl rand -base64 32) and put the SAME user/password in the server's
-- .env DATABASE_URL / POSTGRES_USER / POSTGRES_PASSWORD.
--
-- What this does:
--   1. Creates a dedicated least-privilege runtime role `zolido_app`
--      (DML only — no DDL, no superuser, cannot create roles/dbs).
--   2. Strips PUBLIC access to the database and schema.
--   3. Enables Row-Level Security on every business table with a policy
--      that ONLY `zolido_app` may read/write rows. Any other role
--      (including a leaked ad-hoc connection) sees ZERO rows.
--
-- The migration owner keeps bypassing RLS so future migrations still work.
-- ============================================================================

-- 1. Runtime role (REPLACE THE PASSWORD) -----------------------------------
DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'zolido_app') THEN
    CREATE ROLE zolido_app LOGIN PASSWORD 'CHANGE_ME_STRONG_RANDOM';
  END IF;
END $$;

-- 2. Least-privilege grants --------------------------------------------------
GRANT CONNECT ON DATABASE carlitos TO zolido_app;
GRANT USAGE ON SCHEMA public TO zolido_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO zolido_app;
GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO zolido_app;
-- Future tables created by migrations get the same grants automatically.
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO zolido_app;
ALTER DEFAULT PRIVILEGES IN SCHEMA public
  GRANT USAGE, SELECT ON SEQUENCES TO zolido_app;

-- 3. Kill PUBLIC access -------------------------------------------------------
REVOKE CREATE ON SCHEMA public FROM PUBLIC;
REVOKE ALL ON DATABASE carlitos FROM PUBLIC;

-- 4. Row-Level Security on every business table -------------------------------
DO $$
DECLARE t text;
BEGIN
  FOR t IN
    SELECT tablename FROM pg_tables
    WHERE schemaname = 'public'
      AND tablename <> 'schema_migrations'
  LOOP
    EXECUTE format('ALTER TABLE public.%I ENABLE ROW LEVEL SECURITY', t);
    EXECUTE format('DROP POLICY IF EXISTS app_full_access ON public.%I', t);
    EXECUTE format(
      'CREATE POLICY app_full_access ON public.%I FOR ALL TO zolido_app USING (true) WITH CHECK (true)', t);
  END LOOP;
END $$;

-- 5. Verification ------------------------------------------------------------
-- Should list every business table with rowsecurity = true:
--   SELECT relname, relrowsecurity FROM pg_class
--   JOIN pg_namespace n ON n.oid = relnamespace
--   WHERE n.nspname = 'public' AND relname <> 'schema_migrations';
-- Should fail (0 rows visible) when connected as any role other than zolido_app:
--   SELECT count(*) FROM orders;
-- ============================================================================
